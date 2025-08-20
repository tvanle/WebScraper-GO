# Go Web Scraper

## Tổng quan

Simple Web Scraper là một ứng dụng Go để thu thập dữ liệu từ websites một cách hiệu quả với khả năng xử lý đồng thời và xuất dữ liệu ra nhiều định dạng.

## Tính năng chính

- 🚀 **Concurrent Scraping**: Xử lý nhiều URLs đồng thời với goroutines
- 📊 **Multiple Export Formats**: Hỗ trợ xuất JSON, CSV, XML
- 🎯 **Flexible Selectors**: CSS selectors và XPath 
- ⚡ **Rate Limiting**: Tránh bị block bởi websites
- 🔄 **Retry Logic**: Tự động retry khi gặp lỗi
- 📝 **Logging**: Chi tiết log để debug
- 🛡️ **Error Handling**: Xử lý lỗi robust

## Cấu trúc thư mục

```
web-scraper/
├── cmd/
│   └── scraper/
│       └── main.go           # Entry point
├── internal/
│   ├── scraper/
│   │   ├── scraper.go        # Core scraping logic
│   │   ├── parser.go         # HTML parsing
│   │   └── selector.go       # CSS/XPath selectors
│   ├── export/
│   │   ├── exporter.go       # Export interface
│   │   ├── json.go           # JSON exporter
│   │   ├── csv.go            # CSV exporter
│   │   └── xml.go            # XML exporter
│   ├── config/
│   │   └── config.go         # Configuration
│   └── models/
│       └── models.go         # Data structures
├── pkg/
│   ├── ratelimit/
│   │   └── limiter.go        # Rate limiting
│   └── retry/
│       └── retry.go          # Retry logic
├── configs/
│   └── config.yaml           # Config file
├── examples/
│   └── example.go            # Usage examples
├── go.mod
├── go.sum
└── README.md

```

## Cài đặt

```bash
# Clone repository
git clone https://github.com/yourusername/web-scraper.git
cd web-scraper

# Install dependencies
go mod download

# Build
go build -o bin/scraper cmd/scraper/main.go
```

## Sử dụng

### CLI Basic

```bash
# Scrape một URL
./scraper --url https://example.com --selector ".content" --output data.json

# Scrape nhiều URLs
./scraper --urls urls.txt --config config.yaml --output results.csv

# Với rate limiting
./scraper --url https://example.com --rate-limit 10 --delay 1s
```

### Sử dụng như library

```go
package main

import (
    "github.com/yourusername/web-scraper/internal/scraper"
    "github.com/yourusername/web-scraper/internal/export"
)

func main() {
    // Khởi tạo scraper
    s := scraper.New(scraper.Config{
        Concurrent: 5,
        Timeout:    30,
        RetryCount: 3,
    })
    
    // Định nghĩa selectors
    selectors := map[string]string{
        "title": "h1.title",
        "price": ".price",
        "description": ".description",
    }
    
    // Scrape
    results, err := s.Scrape("https://example.com", selectors)
    if err != nil {
        log.Fatal(err)
    }
    
    // Export to JSON
    exporter := export.NewJSONExporter()
    err = exporter.Export(results, "output.json")
}
```

## Configuration

File `config.yaml`:

```yaml
scraper:
  concurrent_workers: 10
  timeout: 30s
  retry:
    max_attempts: 3
    backoff: 2s
  rate_limit:
    requests_per_second: 10
  headers:
    User-Agent: "Mozilla/5.0 (compatible; GoScraper/1.0)"
    Accept: "text/html"

selectors:
  - name: "product_title"
    selector: "h1.product-title"
    type: "css"
  - name: "price"
    selector: "//span[@class='price']"
    type: "xpath"
  - name: "description"
    selector: ".product-description"
    attribute: "text"

export:
  format: "json"
  pretty: true
  output_dir: "./data"
```

## Dependencies

- **colly/colly**: Framework scraping chính
- **PuerkitoBio/goquery**: HTML parsing với jQuery-style
- **spf13/cobra**: CLI framework
- **spf13/viper**: Configuration management
- **sirupsen/logrus**: Structured logging

## Phát triển

### Run tests
```bash
go test ./...
```

### Run với Docker
```bash
docker build -t web-scraper .
docker run web-scraper --url https://example.com
```

## Roadmap

- [ ] Hỗ trợ JavaScript rendering (chromedp)
- [ ] Database storage (PostgreSQL/MongoDB)
- [ ] Webhook notifications
- [ ] Proxy rotation
- [ ] Scheduled scraping (cron)
- [ ] Web UI dashboard
- [ ] API endpoint

## License

MIT License