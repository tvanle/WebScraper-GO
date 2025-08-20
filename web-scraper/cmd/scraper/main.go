package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/yourusername/web-scraper/internal/export"
	"github.com/yourusername/web-scraper/internal/models"
	"github.com/yourusername/web-scraper/internal/scraper"
	"github.com/yourusername/web-scraper/pkg/ratelimit"
	"github.com/yourusername/web-scraper/pkg/retry"
)

var (
	cfgFile     string
	url         string
	urls        string
	selector    string
	output      string
	format      string
	workers     int
	timeout     int
	rateLimit   int
	retryCount  int
	userAgent   string
)

var rootCmd = &cobra.Command{
	Use:   "scraper",
	Short: "A powerful web scraper built with Go",
	Long: `Web Scraper is a concurrent web scraping tool that supports 
CSS and XPath selectors with multiple export formats.`,
	Run: runScraper,
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config.yaml)")
	rootCmd.Flags().StringVarP(&url, "url", "u", "", "URL to scrape")
	rootCmd.Flags().StringVar(&urls, "urls", "", "File containing URLs to scrape")
	rootCmd.Flags().StringVarP(&selector, "selector", "s", "", "CSS selector to extract")
	rootCmd.Flags().StringVarP(&output, "output", "o", "output.json", "Output file path")
	rootCmd.Flags().StringVarP(&format, "format", "f", "json", "Output format (json, csv, xml)")
	rootCmd.Flags().IntVarP(&workers, "workers", "w", 5, "Number of concurrent workers")
	rootCmd.Flags().IntVarP(&timeout, "timeout", "t", 30, "Request timeout in seconds")
	rootCmd.Flags().IntVar(&rateLimit, "rate-limit", 10, "Requests per second")
	rootCmd.Flags().IntVar(&retryCount, "retry", 3, "Number of retry attempts")
	rootCmd.Flags().StringVar(&userAgent, "user-agent", "GoScraper/1.0", "User-Agent header")

	rootCmd.MarkFlagRequired("url")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.AddConfigPath("./configs")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}

func runScraper(cmd *cobra.Command, args []string) {
	config := scraper.Config{
		Workers:    workers,
		Timeout:    time.Duration(timeout) * time.Second,
		RetryCount: retryCount,
		RetryDelay: time.Second,
		UserAgent:  userAgent,
	}

	engine := scraper.NewWithConfig(config)

	limiter := ratelimit.NewTokenBucket(rateLimit, rateLimit*2)
	engine.SetRateLimiter(limiter)

	retryStrategy := retry.NewExponentialBackoff(retry.Config{
		MaxAttempts:  retryCount,
		InitialDelay: time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2,
	})
	engine.SetRetryStrategy(retryStrategy)

	var urlsToScrape []string
	
	if url != "" {
		urlsToScrape = append(urlsToScrape, url)
	}
	
	if urls != "" {
		content, err := os.ReadFile(urls)
		if err != nil {
			log.Fatal("Failed to read URLs file:", err)
		}
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				urlsToScrape = append(urlsToScrape, line)
			}
		}
	}

	if len(urlsToScrape) == 0 {
		log.Fatal("No URLs to scrape")
	}

	selectors := parseSelectors(selector)
	
	var jobs []models.ScrapJob
	for _, u := range urlsToScrape {
		job := models.ScrapJob{
			ID:        fmt.Sprintf("job-%d", len(jobs)),
			URL:       u,
			Selectors: selectors,
			Timeout:   time.Duration(timeout) * time.Second,
			CreatedAt: time.Now(),
		}
		jobs = append(jobs, job)
	}

	fmt.Printf("Starting scraper with %d workers for %d URLs...\n", workers, len(jobs))
	
	ctx := context.Background()
	results, err := engine.ScrapeMultiple(ctx, jobs)
	if err != nil {
		log.Fatal("Scraping failed:", err)
	}

	successCount := 0
	for _, result := range results {
		if result.Error == nil {
			successCount++
		} else {
			fmt.Printf("Failed to scrape %s: %v\n", result.URL, result.Error)
		}
	}

	fmt.Printf("Successfully scraped %d/%d URLs\n", successCount, len(results))

	exportFactory := export.NewFactory()
	exporter, err := exportFactory.GetExporter(format)
	if err != nil {
		log.Fatal("Invalid export format:", err)
	}

	exportOptions := models.ExportOptions{
		Format:     models.ExportFormat(format),
		OutputPath: output,
		Pretty:     true,
	}

	if err := exporter.Export(results, exportOptions); err != nil {
		log.Fatal("Export failed:", err)
	}

	fmt.Printf("Results exported to %s\n", output)
}

func parseSelectors(selectorStr string) []models.Selector {
	var selectors []models.Selector
	
	if selectorStr == "" {
		selectors = append(selectors, models.Selector{
			Name:      "title",
			Path:      "title",
			Type:      models.CSS,
			Attribute: "text",
		})
		selectors = append(selectors, models.Selector{
			Name:      "h1",
			Path:      "h1",
			Type:      models.CSS,
			Attribute: "text",
			Multiple:  true,
		})
		selectors = append(selectors, models.Selector{
			Name:      "links",
			Path:      "a",
			Type:      models.CSS,
			Attribute: "href",
			Multiple:  true,
		})
		return selectors
	}

	parts := strings.Split(selectorStr, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		selectors = append(selectors, models.Selector{
			Name:      fmt.Sprintf("selector_%d", i),
			Path:      part,
			Type:      models.CSS,
			Attribute: "text",
		})
	}
	
	return selectors
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}