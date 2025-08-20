# Web Scraper - Thiết kế chi tiết

## 1. Kiến trúc tổng quan

### 1.1 Architecture Pattern
- **Hexagonal Architecture**: Core business logic độc lập với external dependencies
- **Repository Pattern**: Abstract data access layer
- **Factory Pattern**: Tạo các exporter types
- **Strategy Pattern**: Các scraping strategies khác nhau

### 1.2 Component Diagram

```
┌─────────────────────────────────────────────────────────┐
│                      CLI/API Layer                       │
├─────────────────────────────────────────────────────────┤
│                    Application Layer                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │   Scraper    │  │   Parser     │  │   Exporter   │ │
│  │   Service    │  │   Service    │  │   Service    │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
├─────────────────────────────────────────────────────────┤
│                      Domain Layer                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │   ScrapJob   │  │   Selector   │  │   Result     │ │
│  │    Entity    │  │    Entity    │  │    Entity    │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
├─────────────────────────────────────────────────────────┤
│                 Infrastructure Layer                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │ HTTP Client  │  │ File System  │  │   Database   │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────┘
```

## 2. Core Components

### 2.1 Scraper Engine

```go
type Scraper interface {
    Scrape(ctx context.Context, job ScrapJob) (*Result, error)
    ScrapeMultiple(ctx context.Context, jobs []ScrapJob) ([]*Result, error)
}

type ScraperEngine struct {
    client      HTTPClient
    parser      Parser
    rateLimiter RateLimiter
    retry       RetryStrategy
    workers     int
    timeout     time.Duration
}
```

**Responsibilities:**
- Quản lý worker pool với goroutines
- Rate limiting để tránh bị block
- Retry logic với exponential backoff
- Timeout handling
- Error aggregation

### 2.2 Parser

```go
type Parser interface {
    Parse(html string, selectors []Selector) (map[string]interface{}, error)
}

type HTMLParser struct {
    cssEngine   CSSEngine
    xpathEngine XPathEngine
}

type Selector struct {
    Name      string
    Path      string
    Type      SelectorType // CSS, XPath
    Attribute string       // text, href, src, etc.
    Multiple  bool         // Select all matches
}
```

**Features:**
- CSS selector với goquery
- XPath support
- Attribute extraction
- Multiple elements selection
- Data transformation

### 2.3 Exporter System

```go
type Exporter interface {
    Export(data []*Result, options ExportOptions) error
}

type ExporterFactory struct {
    exporters map[string]Exporter
}

func (f *ExporterFactory) GetExporter(format string) Exporter {
    switch format {
    case "json":
        return &JSONExporter{}
    case "csv":
        return &CSVExporter{}
    case "xml":
        return &XMLExporter{}
    default:
        return &JSONExporter{}
    }
}
```

### 2.4 Rate Limiter

```go
type RateLimiter interface {
    Wait(ctx context.Context) error
    Allow() bool
}

type TokenBucketLimiter struct {
    rate     int
    capacity int
    tokens   chan struct{}
    ticker   *time.Ticker
}
```

## 3. Data Flow

### 3.1 Single URL Scraping Flow

```
1. CLI/API Request
    ↓
2. Validate Input & Config
    ↓
3. Create ScrapJob
    ↓
4. Rate Limiter Check
    ↓
5. HTTP Request (with retry)
    ↓
6. Parse HTML
    ↓
7. Extract Data (selectors)
    ↓
8. Transform Data
    ↓
9. Export to Format
    ↓
10. Return Result/Error
```

### 3.2 Concurrent Scraping Flow

```
1. Input: Multiple URLs
    ↓
2. Create Job Queue
    ↓
3. Spawn N Workers (goroutines)
    ↓
4. Each Worker:
    ├── Take job from queue
    ├── Apply rate limiting
    ├── Scrape URL
    ├── Send result to channel
    └── Repeat until queue empty
    ↓
5. Collect Results
    ↓
6. Aggregate & Export
```

## 4. Data Models

### 4.1 Core Entities

```go
// ScrapJob represents a scraping task
type ScrapJob struct {
    ID        string
    URL       string
    Selectors []Selector
    Headers   map[string]string
    Timeout   time.Duration
    CreatedAt time.Time
}

// Result represents scraped data
type Result struct {
    JobID     string
    URL       string
    Data      map[string]interface{}
    Metadata  Metadata
    Error     error
    Timestamp time.Time
}

// Metadata contains scraping metadata
type Metadata struct {
    StatusCode   int
    ResponseTime time.Duration
    ContentType  string
    RetryCount   int
}
```

### 4.2 Configuration Model

```go
type Config struct {
    Scraper ScraperConfig `yaml:"scraper"`
    Export  ExportConfig  `yaml:"export"`
    Logging LogConfig     `yaml:"logging"`
}

type ScraperConfig struct {
    ConcurrentWorkers int           `yaml:"concurrent_workers"`
    Timeout          time.Duration `yaml:"timeout"`
    RetryConfig      RetryConfig   `yaml:"retry"`
    RateLimit        RateLimitConfig `yaml:"rate_limit"`
    DefaultHeaders   map[string]string `yaml:"headers"`
}
```

## 5. Concurrency Design

### 5.1 Worker Pool Pattern

```go
func (s *ScraperEngine) ScrapeMultiple(ctx context.Context, jobs []ScrapJob) []*Result {
    jobChan := make(chan ScrapJob, len(jobs))
    resultChan := make(chan *Result, len(jobs))
    
    // Start workers
    var wg sync.WaitGroup
    for i := 0; i < s.workers; i++ {
        wg.Add(1)
        go s.worker(ctx, jobChan, resultChan, &wg)
    }
    
    // Send jobs
    for _, job := range jobs {
        jobChan <- job
    }
    close(jobChan)
    
    // Wait and collect
    go func() {
        wg.Wait()
        close(resultChan)
    }()
    
    var results []*Result
    for result := range resultChan {
        results = append(results, result)
    }
    
    return results
}
```

### 5.2 Context & Cancellation

- Context for timeout control
- Graceful shutdown on interrupt
- Cancellation propagation to all workers

## 6. Error Handling

### 6.1 Error Types

```go
type ScraperError struct {
    Type    ErrorType
    Message string
    URL     string
    Cause   error
}

type ErrorType int

const (
    NetworkError ErrorType = iota
    ParseError
    SelectorError
    TimeoutError
    RateLimitError
)
```

### 6.2 Retry Strategy

```go
type RetryStrategy interface {
    ShouldRetry(err error, attempt int) bool
    NextDelay(attempt int) time.Duration
}

type ExponentialBackoff struct {
    MaxAttempts int
    BaseDelay   time.Duration
    MaxDelay    time.Duration
}
```

## 7. Performance Optimizations

### 7.1 Connection Pooling
- Reuse HTTP connections
- Configure max idle connections
- Set connection timeout

### 7.2 Memory Management
- Stream large responses
- Clear parsed DOM after extraction
- Use sync.Pool for reusable objects

### 7.3 Caching
- Cache DNS lookups
- Cache parsed selectors
- Optional response caching

## 8. Security Considerations

### 8.1 Input Validation
- URL validation
- Selector sanitization
- Config validation

### 8.2 Output Sanitization
- HTML escaping
- Path traversal prevention
- Size limits

### 8.3 Rate Limiting
- Per-domain limits
- Global rate limiting
- Adaptive throttling

## 9. Testing Strategy

### 9.1 Unit Tests
- Parser logic
- Selector matching
- Export formats
- Rate limiter

### 9.2 Integration Tests
- HTTP client with mock server
- End-to-end scraping
- Concurrent operations
- Error scenarios

### 9.3 Benchmarks
- Parser performance
- Concurrent scraping
- Memory usage
- Export performance

## 10. Extensibility Points

### 10.1 Plugin System
- Custom exporters
- Custom parsers
- Middleware hooks
- Transform functions

### 10.2 Event System
```go
type Event interface {
    Type() EventType
    Timestamp() time.Time
}

type EventHandler func(event Event)

type EventBus interface {
    Subscribe(eventType EventType, handler EventHandler)
    Publish(event Event)
}
```

### 10.3 Custom Selectors
- Register custom selector engines
- JavaScript execution support
- Regular expression selectors

## 11. Monitoring & Logging

### 11.1 Metrics
- Scraping success/failure rate
- Response times
- Rate limit hits
- Worker utilization

### 11.2 Structured Logging
```go
logger.WithFields(logrus.Fields{
    "url":      job.URL,
    "duration": duration,
    "status":   response.StatusCode,
    "retry":    retryCount,
}).Info("Scraping completed")
```

## 12. Future Enhancements

### Phase 1 (v1.0)
- ✅ Basic scraping with CSS selectors
- ✅ JSON/CSV export
- ✅ Rate limiting
- ✅ Retry logic

### Phase 2 (v1.5)
- JavaScript rendering (chromedp)
- Database storage
- Proxy support
- Authentication handling

### Phase 3 (v2.0)
- Distributed scraping
- Job scheduling
- Web UI
- REST API
- Webhook notifications