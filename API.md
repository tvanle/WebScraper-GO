# Web Scraper API Documentation

## Table of Contents
1. [Package Overview](#package-overview)
2. [Core Interfaces](#core-interfaces)
3. [Public APIs](#public-apis)
4. [Configuration](#configuration)
5. [Examples](#examples)
6. [Error Handling](#error-handling)

## Package Overview

### Installation

```bash
go get github.com/yourusername/web-scraper
```

### Import

```go
import (
    "github.com/yourusername/web-scraper/pkg/scraper"
    "github.com/yourusername/web-scraper/pkg/export"
    "github.com/yourusername/web-scraper/pkg/selector"
)
```

## Core Interfaces

### Scraper Interface

```go
package scraper

type Scraper interface {
    // Scrape a single URL with given selectors
    Scrape(ctx context.Context, job ScrapJob) (*Result, error)
    
    // Scrape multiple URLs concurrently
    ScrapeMultiple(ctx context.Context, jobs []ScrapJob) ([]*Result, error)
    
    // Set custom headers for all requests
    SetHeaders(headers map[string]string)
    
    // Set custom rate limiter
    SetRateLimiter(limiter RateLimiter)
}
```

### Parser Interface

```go
package parser

type Parser interface {
    // Parse HTML with selectors
    Parse(html string, selectors []Selector) (map[string]interface{}, error)
    
    // Parse single selector
    ParseOne(html string, selector Selector) (interface{}, error)
    
    // Validate selector syntax
    ValidateSelector(selector Selector) error
}
```

### Exporter Interface

```go
package export

type Exporter interface {
    // Export results to specified format
    Export(results []*Result, options ExportOptions) error
    
    // Export to writer
    ExportToWriter(results []*Result, w io.Writer) error
    
    // Get supported formats
    SupportedFormats() []string
}
```

## Public APIs

### Creating a Scraper

#### Basic Scraper

```go
// Create with default configuration
scraper := scraper.New()

// Create with custom configuration
config := scraper.Config{
    Workers:     10,
    Timeout:     30 * time.Second,
    RetryCount:  3,
    UserAgent:   "MyBot/1.0",
}
scraper := scraper.NewWithConfig(config)
```

#### Advanced Configuration

```go
type Config struct {
    // Number of concurrent workers
    Workers int `default:"5"`
    
    // Request timeout
    Timeout time.Duration `default:"30s"`
    
    // Number of retry attempts
    RetryCount int `default:"3"`
    
    // Delay between retries
    RetryDelay time.Duration `default:"1s"`
    
    // User agent string
    UserAgent string `default:"GoScraper/1.0"`
    
    // Rate limiting
    RateLimit RateLimitConfig
    
    // Proxy configuration
    Proxy ProxyConfig
    
    // Cache configuration
    Cache CacheConfig
}

type RateLimitConfig struct {
    // Requests per second
    RequestsPerSecond int `default:"10"`
    
    // Burst size
    Burst int `default:"20"`
    
    // Per-domain limiting
    PerDomain bool `default:"true"`
}
```

### Defining Selectors

```go
// CSS Selector
titleSelector := selector.CSS("h1.title")

// XPath Selector  
priceSelector := selector.XPath("//span[@class='price']")

// With attributes
linkSelector := selector.CSS("a.link").Attr("href")

// Multiple elements
itemsSelector := selector.CSS(".item").Multiple()

// Custom selector
customSelector := selector.Selector{
    Name:      "product_name",
    Path:      "div.product > h2",
    Type:      selector.TypeCSS,
    Attribute: "text",
    Multiple:  false,
    Transform: func(v interface{}) interface{} {
        return strings.TrimSpace(v.(string))
    },
}
```

### Scraping Operations

#### Single URL Scraping

```go
ctx := context.Background()

job := scraper.ScrapJob{
    URL: "https://example.com/products",
    Selectors: []selector.Selector{
        selector.CSS("h1.title"),
        selector.CSS(".price"),
        selector.CSS(".description"),
    },
    Headers: map[string]string{
        "Accept-Language": "en-US",
    },
}

result, err := scraper.Scrape(ctx, job)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Title: %v\n", result.Data["title"])
fmt.Printf("Price: %v\n", result.Data["price"])
```

#### Multiple URLs Scraping

```go
jobs := []scraper.ScrapJob{
    {URL: "https://example.com/page1", Selectors: selectors},
    {URL: "https://example.com/page2", Selectors: selectors},
    {URL: "https://example.com/page3", Selectors: selectors},
}

results, err := scraper.ScrapeMultiple(ctx, jobs)
if err != nil {
    log.Fatal(err)
}

for _, result := range results {
    if result.Error != nil {
        log.Printf("Failed to scrape %s: %v", result.URL, result.Error)
        continue
    }
    fmt.Printf("URL: %s, Data: %v\n", result.URL, result.Data)
}
```

#### With Progress Callback

```go
scraper.ScrapeWithProgress(ctx, jobs, func(completed, total int) {
    fmt.Printf("Progress: %d/%d\n", completed, total)
})
```

### Exporting Results

#### JSON Export

```go
exporter := export.NewJSONExporter()

options := export.JSONOptions{
    Pretty:  true,
    Indent:  "  ",
    Compact: false,
}

err := exporter.Export(results, "output.json", options)
```

#### CSV Export

```go
exporter := export.NewCSVExporter()

options := export.CSVOptions{
    Headers:   []string{"url", "title", "price", "description"},
    Delimiter: ',',
    Quote:     '"',
}

err := exporter.Export(results, "output.csv", options)
```

#### XML Export

```go
exporter := export.NewXMLExporter()

options := export.XMLOptions{
    RootElement: "products",
    ItemElement: "product",
    Pretty:      true,
}

err := exporter.Export(results, "output.xml", options)
```

#### Custom Export

```go
// Implement custom exporter
type CustomExporter struct{}

func (e *CustomExporter) Export(results []*Result, path string) error {
    // Custom export logic
    return nil
}

// Register and use
export.Register("custom", &CustomExporter{})
exporter := export.Get("custom")
```

### Rate Limiting

```go
// Token bucket rate limiter
limiter := ratelimit.NewTokenBucket(10, 20) // 10 req/s, burst 20

// Per-domain rate limiting
limiter := ratelimit.NewPerDomain(map[string]int{
    "example.com": 5,
    "test.com":    10,
    "*":           3, // default
})

// Adaptive rate limiter
limiter := ratelimit.NewAdaptive(
    ratelimit.AdaptiveConfig{
        InitialRate: 10,
        MinRate:     1,
        MaxRate:     100,
        Increment:   2,
        Decrement:   0.5,
    },
)

scraper.SetRateLimiter(limiter)
```

### Retry Strategies

```go
// Exponential backoff
retry := retry.NewExponentialBackoff(
    retry.Config{
        MaxAttempts: 5,
        InitialDelay: 1 * time.Second,
        MaxDelay:     30 * time.Second,
        Multiplier:   2,
    },
)

// Linear backoff
retry := retry.NewLinearBackoff(3, 2*time.Second)

// Custom retry
retry := retry.Custom(func(attempt int, err error) (bool, time.Duration) {
    if errors.Is(err, ErrRateLimit) {
        return true, time.Minute
    }
    return attempt < 3, time.Duration(attempt) * time.Second
})

scraper.SetRetryStrategy(retry)
```

## Configuration

### From File

```go
// Load from YAML
config, err := config.LoadFromFile("config.yaml")

// Load from JSON
config, err := config.LoadFromJSON("config.json")

// Apply to scraper
scraper := scraper.NewWithConfig(config)
```

### Environment Variables

```go
// Automatically load from env
// SCRAPER_WORKERS=10
// SCRAPER_TIMEOUT=60s
// SCRAPER_RATE_LIMIT=100

config := config.LoadFromEnv()
```

## Examples

### E-commerce Product Scraping

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/yourusername/web-scraper/pkg/scraper"
    "github.com/yourusername/web-scraper/pkg/selector"
    "github.com/yourusername/web-scraper/pkg/export"
)

func main() {
    // Initialize scraper
    s := scraper.New()
    
    // Define product selectors
    selectors := []selector.Selector{
        selector.CSS("h1.product-title").As("title"),
        selector.CSS(".price-now").As("price").Transform(parsePrice),
        selector.CSS(".product-description").As("description"),
        selector.CSS("img.product-image").Attr("src").As("image"),
        selector.CSS(".rating").As("rating").Transform(parseRating),
        selector.CSS(".availability").As("in_stock").Transform(checkStock),
    }
    
    // Scrape products
    urls := []string{
        "https://shop.example.com/product/1",
        "https://shop.example.com/product/2",
        "https://shop.example.com/product/3",
    }
    
    var jobs []scraper.ScrapJob
    for _, url := range urls {
        jobs = append(jobs, scraper.ScrapJob{
            URL:       url,
            Selectors: selectors,
        })
    }
    
    results, err := s.ScrapeMultiple(context.Background(), jobs)
    if err != nil {
        log.Fatal(err)
    }
    
    // Export to JSON
    exporter := export.NewJSONExporter()
    err = exporter.Export(results, "products.json", export.JSONOptions{
        Pretty: true,
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Scraping completed!")
}

func parsePrice(v interface{}) interface{} {
    // Convert "$19.99" to 19.99
    price := v.(string)
    // parsing logic
    return 19.99
}

func parseRating(v interface{}) interface{} {
    // Convert "4.5 stars" to 4.5
    return 4.5
}

func checkStock(v interface{}) interface{} {
    // Check if in stock
    return true
}
```

### News Article Scraping

```go
func scrapeNews() {
    s := scraper.NewWithConfig(scraper.Config{
        Workers: 10,
        Timeout: 20 * time.Second,
    })
    
    selectors := []selector.Selector{
        selector.CSS("h1.headline").As("title"),
        selector.CSS(".author-name").As("author"),
        selector.CSS(".publish-date").As("date").Transform(parseDate),
        selector.CSS(".article-content p").Multiple().As("paragraphs"),
        selector.CSS(".tags .tag").Multiple().As("tags"),
    }
    
    // Scrape with pagination
    for page := 1; page <= 10; page++ {
        url := fmt.Sprintf("https://news.example.com/page/%d", page)
        
        result, err := s.Scrape(context.Background(), scraper.ScrapJob{
            URL:       url,
            Selectors: selectors,
        })
        
        if err != nil {
            log.Printf("Failed page %d: %v", page, err)
            continue
        }
        
        processArticles(result.Data)
    }
}
```

### Real-time Price Monitoring

```go
func monitorPrices(urls []string, interval time.Duration) {
    s := scraper.New()
    
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    
    priceSelector := selector.CSS(".current-price").Transform(parsePrice)
    
    for {
        select {
        case <-ticker.C:
            for _, url := range urls {
                go func(u string) {
                    result, err := s.Scrape(context.Background(), scraper.ScrapJob{
                        URL:       u,
                        Selectors: []selector.Selector{priceSelector},
                    })
                    
                    if err != nil {
                        log.Printf("Error monitoring %s: %v", u, err)
                        return
                    }
                    
                    price := result.Data["current-price"].(float64)
                    notifyPriceChange(u, price)
                }(url)
            }
        }
    }
}
```

## Error Handling

### Error Types

```go
// Network errors
var (
    ErrTimeout     = errors.New("request timeout")
    ErrNoResponse  = errors.New("no response")
    ErrBadStatus   = errors.New("bad status code")
)

// Parser errors
var (
    ErrInvalidHTML     = errors.New("invalid HTML")
    ErrSelectorNotFound = errors.New("selector not found")
    ErrInvalidSelector  = errors.New("invalid selector syntax")
)

// Rate limit errors
var (
    ErrRateLimited = errors.New("rate limited")
    ErrQuotaExceeded = errors.New("quota exceeded")
)
```

### Error Handling Examples

```go
result, err := scraper.Scrape(ctx, job)
if err != nil {
    switch {
    case errors.Is(err, scraper.ErrTimeout):
        // Handle timeout
        log.Println("Request timed out, retrying...")
        
    case errors.Is(err, scraper.ErrRateLimited):
        // Handle rate limiting
        time.Sleep(time.Minute)
        
    case errors.Is(err, scraper.ErrSelectorNotFound):
        // Handle missing selector
        log.Printf("Selector not found: %v", err)
        
    default:
        // Handle other errors
        return fmt.Errorf("scraping failed: %w", err)
    }
}
```

### Custom Error Handler

```go
scraper.SetErrorHandler(func(err error, job ScrapJob) {
    log.Printf("[ERROR] URL: %s, Error: %v", job.URL, err)
    
    // Send to monitoring
    metrics.RecordError(err, job.URL)
    
    // Retry logic
    if shouldRetry(err) {
        retryQueue.Add(job)
    }
})
```

## Advanced Features

### Middleware

```go
// Request middleware
scraper.Use(func(next scraper.Handler) scraper.Handler {
    return func(ctx context.Context, job ScrapJob) (*Result, error) {
        // Before request
        log.Printf("Scraping: %s", job.URL)
        
        // Execute
        result, err := next(ctx, job)
        
        // After request
        log.Printf("Completed: %s", job.URL)
        
        return result, err
    }
})
```

### Hooks

```go
// Before scrape hook
scraper.BeforeScrape(func(job *ScrapJob) {
    job.Headers["X-Request-ID"] = uuid.New().String()
})

// After scrape hook
scraper.AfterScrape(func(result *Result) {
    result.Metadata["scraped_at"] = time.Now()
})

// On error hook
scraper.OnError(func(err error, job ScrapJob) {
    alerting.SendAlert(fmt.Sprintf("Scraping failed: %s", job.URL))
})
```

### Custom HTTP Client

```go
// With proxy
client := &http.Client{
    Transport: &http.Transport{
        Proxy: http.ProxyURL(proxyURL),
    },
}

scraper.SetHTTPClient(client)

// With custom transport
transport := &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}

scraper.SetTransport(transport)
```

## Performance Tips

1. **Use appropriate worker count**: Generally 5-10 workers per CPU core
2. **Enable connection pooling**: Reuse HTTP connections
3. **Set reasonable timeouts**: Prevent hanging requests
4. **Use caching**: Cache selectors and parsed data when possible
5. **Batch operations**: Scrape multiple URLs in one call
6. **Stream large responses**: Use streaming for large HTML pages

## Best Practices

1. **Respect robots.txt**: Check and follow robots.txt rules
2. **Set User-Agent**: Identify your scraper properly
3. **Implement rate limiting**: Don't overwhelm target servers
4. **Handle errors gracefully**: Implement proper retry logic
5. **Monitor performance**: Track success rates and response times
6. **Clean up resources**: Close connections and clear memory
7. **Use context**: Support cancellation and timeouts
8. **Log appropriately**: Balance between debugging and noise