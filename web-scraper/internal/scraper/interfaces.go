package scraper

import (
	"context"
	"io"
	"time"

	"github.com/yourusername/web-scraper/internal/models"
)

type Scraper interface {
	Scrape(ctx context.Context, job models.ScrapJob) (*models.Result, error)
	ScrapeMultiple(ctx context.Context, jobs []models.ScrapJob) ([]*models.Result, error)
	SetHeaders(headers map[string]string)
	SetRateLimiter(limiter RateLimiter)
	SetRetryStrategy(retry RetryStrategy)
}

type Parser interface {
	Parse(html string, selectors []models.Selector) (map[string]interface{}, error)
	ParseOne(html string, selector models.Selector) (interface{}, error)
	ValidateSelector(selector models.Selector) error
}

type Exporter interface {
	Export(results []*models.Result, options models.ExportOptions) error
	ExportToWriter(results []*models.Result, w io.Writer) error
	SupportedFormats() []string
}

type RateLimiter interface {
	Wait(ctx context.Context) error
	Allow() bool
	SetRate(requestsPerSecond int)
}

type RetryStrategy interface {
	ShouldRetry(err error, attempt int) bool
	NextDelay(attempt int) time.Duration
	MaxAttempts() int
}

type HTTPClient interface {
	Get(ctx context.Context, url string, headers map[string]string) ([]byte, int, error)
	GetWithTimeout(ctx context.Context, url string, headers map[string]string, timeout time.Duration) ([]byte, int, error)
}