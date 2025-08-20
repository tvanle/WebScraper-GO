package scraper

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/yourusername/web-scraper/internal/models"
	"github.com/yourusername/web-scraper/internal/parser"
)

type Config struct {
	Workers     int
	Timeout     time.Duration
	RetryCount  int
	RetryDelay  time.Duration
	UserAgent   string
	MaxBodySize int64
}

type ScraperEngine struct {
	config        Config
	client        *http.Client
	parser        parser.Parser
	rateLimiter   RateLimiter
	retryStrategy RetryStrategy
	headers       map[string]string
	logger        *logrus.Logger
}

func New() *ScraperEngine {
	return NewWithConfig(DefaultConfig())
}

func NewWithConfig(config Config) *ScraperEngine {
	return &ScraperEngine{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		parser:  parser.New(),
		headers: make(map[string]string),
		logger:  logrus.New(),
	}
}

func DefaultConfig() Config {
	return Config{
		Workers:     5,
		Timeout:     30 * time.Second,
		RetryCount:  3,
		RetryDelay:  time.Second,
		UserAgent:   "GoScraper/1.0",
		MaxBodySize: 10 * 1024 * 1024, // 10MB
	}
}

func (s *ScraperEngine) Scrape(ctx context.Context, job models.ScrapJob) (*models.Result, error) {
	result := &models.Result{
		JobID:     job.ID,
		URL:       job.URL,
		Timestamp: time.Now(),
		Data:      make(map[string]interface{}),
	}

	startTime := time.Now()

	if s.rateLimiter != nil {
		if err := s.rateLimiter.Wait(ctx); err != nil {
			result.Error = &models.ScraperError{
				Type:    models.RateLimitError,
				Message: "rate limit exceeded",
				URL:     job.URL,
				Cause:   err,
			}
			return result, err
		}
	}

	var body []byte
	var statusCode int
	var err error
	retryCount := 0

	for attempt := 0; attempt <= s.config.RetryCount; attempt++ {
		if attempt > 0 {
			retryCount = attempt
			delay := s.config.RetryDelay
			if s.retryStrategy != nil {
				delay = s.retryStrategy.NextDelay(attempt)
			}
			
			s.logger.WithFields(logrus.Fields{
				"url":     job.URL,
				"attempt": attempt,
				"delay":   delay,
			}).Info("Retrying request")
			
			time.Sleep(delay)
		}

		body, statusCode, err = s.fetch(ctx, job)
		if err == nil {
			break
		}

		if s.retryStrategy != nil && !s.retryStrategy.ShouldRetry(err, attempt) {
			break
		}
	}

	if err != nil {
		result.Error = &models.ScraperError{
			Type:    models.NetworkError,
			Message: "failed to fetch URL",
			URL:     job.URL,
			Cause:   err,
		}
		return result, err
	}

	result.Metadata = models.Metadata{
		StatusCode:   statusCode,
		ResponseTime: time.Since(startTime),
		RetryCount:   retryCount,
		Size:         int64(len(body)),
	}

	data, err := s.parser.Parse(string(body), job.Selectors)
	if err != nil {
		result.Error = &models.ScraperError{
			Type:    models.ParseError,
			Message: "failed to parse HTML",
			URL:     job.URL,
			Cause:   err,
		}
		return result, err
	}

	result.Data = data
	return result, nil
}

func (s *ScraperEngine) ScrapeMultiple(ctx context.Context, jobs []models.ScrapJob) ([]*models.Result, error) {
	jobChan := make(chan models.ScrapJob, len(jobs))
	resultChan := make(chan *models.Result, len(jobs))

	var wg sync.WaitGroup
	workers := s.config.Workers
	if workers > len(jobs) {
		workers = len(jobs)
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go s.worker(ctx, jobChan, resultChan, &wg)
	}

	for _, job := range jobs {
		select {
		case jobChan <- job:
		case <-ctx.Done():
			close(jobChan)
			return nil, ctx.Err()
		}
	}
	close(jobChan)

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var results []*models.Result
	for result := range resultChan {
		results = append(results, result)
	}

	return results, nil
}

func (s *ScraperEngine) worker(ctx context.Context, jobs <-chan models.ScrapJob, results chan<- *models.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		select {
		case <-ctx.Done():
			return
		default:
			result, _ := s.Scrape(ctx, job)
			results <- result
		}
	}
}

func (s *ScraperEngine) fetch(ctx context.Context, job models.ScrapJob) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", job.URL, nil)
	if err != nil {
		return nil, 0, err
	}

	if s.config.UserAgent != "" {
		req.Header.Set("User-Agent", s.config.UserAgent)
	}

	for key, value := range s.headers {
		req.Header.Set(key, value)
	}

	for key, value := range job.Headers {
		req.Header.Set(key, value)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, s.config.MaxBodySize))
	if err != nil {
		return nil, resp.StatusCode, err
	}

	return body, resp.StatusCode, nil
}

func (s *ScraperEngine) SetHeaders(headers map[string]string) {
	s.headers = headers
}

func (s *ScraperEngine) SetRateLimiter(limiter RateLimiter) {
	s.rateLimiter = limiter
}

func (s *ScraperEngine) SetRetryStrategy(retry RetryStrategy) {
	s.retryStrategy = retry
}