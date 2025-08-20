package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourusername/web-scraper/internal/export"
	"github.com/yourusername/web-scraper/internal/models"
	"github.com/yourusername/web-scraper/internal/scraper"
	"github.com/yourusername/web-scraper/pkg/ratelimit"
	"github.com/yourusername/web-scraper/pkg/retry"
)

func main() {
	fmt.Println("Web Scraper Examples")
	fmt.Println("====================")
	
	basicExample()
	ecommerceExample()
	concurrentExample()
	customSelectorsExample()
}

func basicExample() {
	fmt.Println("\n1. Basic Scraping Example")
	fmt.Println("-------------------------")
	
	s := scraper.New()
	
	job := models.ScrapJob{
		ID:  "basic-1",
		URL: "https://example.com",
		Selectors: []models.Selector{
			{
				Name:      "title",
				Path:      "title",
				Type:      models.CSS,
				Attribute: "text",
			},
			{
				Name:      "h1",
				Path:      "h1",
				Type:      models.CSS,
				Attribute: "text",
			},
			{
				Name:      "links",
				Path:      "a",
				Type:      models.CSS,
				Attribute: "href",
				Multiple:  true,
			},
		},
		Timeout: 30 * time.Second,
	}
	
	ctx := context.Background()
	result, err := s.Scrape(ctx, job)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	
	fmt.Printf("URL: %s\n", result.URL)
	fmt.Printf("Title: %v\n", result.Data["title"])
	fmt.Printf("Status Code: %d\n", result.Metadata.StatusCode)
	fmt.Printf("Response Time: %v\n", result.Metadata.ResponseTime)
}

func ecommerceExample() {
	fmt.Println("\n2. E-commerce Scraping Example")
	fmt.Println("-------------------------------")
	
	config := scraper.Config{
		Workers:    5,
		Timeout:    20 * time.Second,
		RetryCount: 3,
		UserAgent:  "Mozilla/5.0 (compatible; GoScraper/1.0)",
	}
	
	s := scraper.NewWithConfig(config)
	
	limiter := ratelimit.NewTokenBucket(5, 10)
	s.SetRateLimiter(limiter)
	
	retryStrategy := retry.NewExponentialBackoff(retry.Config{
		MaxAttempts:  3,
		InitialDelay: time.Second,
		MaxDelay:     10 * time.Second,
		Multiplier:   2,
	})
	s.SetRetryStrategy(retryStrategy)
	
	selectors := []models.Selector{
		{
			Name:      "product_name",
			Path:      "h1.product-title",
			Type:      models.CSS,
			Attribute: "text",
		},
		{
			Name:      "price",
			Path:      ".price-now",
			Type:      models.CSS,
			Attribute: "text",
			Transform: func(v interface{}) interface{} {
				return v
			},
		},
		{
			Name:      "description",
			Path:      ".product-description",
			Type:      models.CSS,
			Attribute: "text",
		},
		{
			Name:      "images",
			Path:      ".product-images img",
			Type:      models.CSS,
			Attribute: "src",
			Multiple:  true,
		},
		{
			Name:      "in_stock",
			Path:      "//div[@class='availability']",
			Type:      models.XPath,
			Attribute: "text",
		},
	}
	
	productURLs := []string{
		"https://shop.example.com/product/1",
		"https://shop.example.com/product/2",
		"https://shop.example.com/product/3",
	}
	
	var jobs []models.ScrapJob
	for i, url := range productURLs {
		jobs = append(jobs, models.ScrapJob{
			ID:        fmt.Sprintf("product-%d", i),
			URL:       url,
			Selectors: selectors,
			Headers: map[string]string{
				"Accept-Language": "en-US",
			},
		})
	}
	
	ctx := context.Background()
	results, err := s.ScrapeMultiple(ctx, jobs)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	
	exporter := export.NewJSONExporter()
	exportOptions := models.ExportOptions{
		Format:     models.FormatJSON,
		OutputPath: "products.json",
		Pretty:     true,
	}
	
	if err := exporter.Export(results, exportOptions); err != nil {
		log.Printf("Export error: %v", err)
	}
	
	fmt.Printf("Scraped %d products and exported to products.json\n", len(results))
}

func concurrentExample() {
	fmt.Println("\n3. Concurrent Scraping Example")
	fmt.Println("-------------------------------")
	
	config := scraper.Config{
		Workers:    10,
		Timeout:    15 * time.Second,
		RetryCount: 2,
	}
	
	s := scraper.NewWithConfig(config)
	
	adaptiveLimiter := ratelimit.NewAdaptive(ratelimit.AdaptiveConfig{
		InitialRate: 10,
		MinRate:     1,
		MaxRate:     50,
		Increment:   1.5,
		Decrement:   0.5,
	})
	s.SetRateLimiter(adaptiveLimiter)
	
	urls := make([]string, 50)
	for i := 0; i < 50; i++ {
		urls[i] = fmt.Sprintf("https://example.com/page/%d", i+1)
	}
	
	selectors := []models.Selector{
		{
			Name:      "title",
			Path:      "h1",
			Type:      models.CSS,
			Attribute: "text",
		},
		{
			Name:      "content",
			Path:      ".content p",
			Type:      models.CSS,
			Attribute: "text",
			Multiple:  true,
		},
	}
	
	var jobs []models.ScrapJob
	for i, url := range urls {
		jobs = append(jobs, models.ScrapJob{
			ID:        fmt.Sprintf("page-%d", i),
			URL:       url,
			Selectors: selectors,
		})
	}
	
	startTime := time.Now()
	
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	
	results, err := s.ScrapeMultiple(ctx, jobs)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	
	successCount := 0
	for _, result := range results {
		if result.Error == nil {
			successCount++
		}
	}
	
	duration := time.Since(startTime)
	fmt.Printf("Scraped %d/%d pages successfully in %v\n", successCount, len(jobs), duration)
	fmt.Printf("Average time per page: %v\n", duration/time.Duration(len(jobs)))
}

func customSelectorsExample() {
	fmt.Println("\n4. Custom Selectors Example")
	fmt.Println("----------------------------")
	
	s := scraper.New()
	
	selectors := []models.Selector{
		{
			Name:      "emails",
			Path:      `a[href^="mailto:"]`,
			Type:      models.CSS,
			Attribute: "href",
			Multiple:  true,
			Transform: func(v interface{}) interface{} {
				return v
			},
		},
		{
			Name:      "phone_numbers",
			Path:      `a[href^="tel:"]`,
			Type:      models.CSS,
			Attribute: "href",
			Multiple:  true,
		},
		{
			Name:      "social_links",
			Path:      `//a[contains(@href, "facebook.com") or contains(@href, "twitter.com") or contains(@href, "linkedin.com")]`,
			Type:      models.XPath,
			Attribute: "href",
			Multiple:  true,
		},
		{
			Name:      "meta_keywords",
			Path:      `meta[name="keywords"]`,
			Type:      models.CSS,
			Attribute: "content",
		},
	}
	
	job := models.ScrapJob{
		ID:        "contact-info",
		URL:       "https://example.com/contact",
		Selectors: selectors,
	}
	
	ctx := context.Background()
	result, err := s.Scrape(ctx, job)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	
	csvExporter := export.NewCSVExporter()
	exportOptions := models.ExportOptions{
		Format:     models.FormatCSV,
		OutputPath: "contact_info.csv",
		Headers:    []string{"url", "emails", "phone_numbers", "social_links"},
	}
	
	if err := csvExporter.Export([]*models.Result{result}, exportOptions); err != nil {
		log.Printf("Export error: %v", err)
	}
	
	fmt.Println("Contact information scraped and exported to contact_info.csv")
}

func monitoringExample() {
	fmt.Println("\n5. Price Monitoring Example")
	fmt.Println("----------------------------")
	
	s := scraper.New()
	
	monitorURL := "https://shop.example.com/product/special"
	priceSelector := models.Selector{
		Name:      "current_price",
		Path:      ".price-tag",
		Type:      models.CSS,
		Attribute: "text",
		Transform: func(v interface{}) interface{} {
			return v
		},
	}
	
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	
	fmt.Println("Starting price monitoring (press Ctrl+C to stop)...")
	
	for {
		select {
		case <-ticker.C:
			job := models.ScrapJob{
				ID:        fmt.Sprintf("monitor-%d", time.Now().Unix()),
				URL:       monitorURL,
				Selectors: []models.Selector{priceSelector},
			}
			
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			result, err := s.Scrape(ctx, job)
			cancel()
			
			if err != nil {
				log.Printf("Monitoring error: %v", err)
				continue
			}
			
			price := result.Data["current_price"]
			fmt.Printf("[%s] Current price: %v\n", time.Now().Format("15:04:05"), price)
		}
	}
}