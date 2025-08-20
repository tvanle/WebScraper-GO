package models

import (
	"time"
)

type SelectorType string

const (
	CSS   SelectorType = "css"
	XPath SelectorType = "xpath"
)

type Selector struct {
	Name      string
	Path      string
	Type      SelectorType
	Attribute string
	Multiple  bool
	Transform func(interface{}) interface{}
}

type ScrapJob struct {
	ID        string
	URL       string
	Selectors []Selector
	Headers   map[string]string
	Timeout   time.Duration
	CreatedAt time.Time
}

type Result struct {
	JobID     string
	URL       string
	Data      map[string]interface{}
	Metadata  Metadata
	Error     error
	Timestamp time.Time
}

type Metadata struct {
	StatusCode   int
	ResponseTime time.Duration
	ContentType  string
	RetryCount   int
	Size         int64
}

type ExportFormat string

const (
	FormatJSON ExportFormat = "json"
	FormatCSV  ExportFormat = "csv"
	FormatXML  ExportFormat = "xml"
)

type ExportOptions struct {
	Format      ExportFormat
	OutputPath  string
	Pretty      bool
	Headers     []string
	Delimiter   string
	RootElement string
	ItemElement string
}

type ErrorType int

const (
	NetworkError ErrorType = iota
	ParseError
	SelectorError
	TimeoutError
	RateLimitError
)

type ScraperError struct {
	Type    ErrorType
	Message string
	URL     string
	Cause   error
}

func (e *ScraperError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *ScraperError) Unwrap() error {
	return e.Cause
}