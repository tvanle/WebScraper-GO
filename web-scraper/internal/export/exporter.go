package export

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"

	"github.com/yourusername/web-scraper/internal/models"
)

type ExporterFactory struct {
	exporters map[string]Exporter
}

func NewFactory() *ExporterFactory {
	factory := &ExporterFactory{
		exporters: make(map[string]Exporter),
	}
	
	factory.Register("json", NewJSONExporter())
	factory.Register("csv", NewCSVExporter())
	factory.Register("xml", NewXMLExporter())
	
	return factory
}

func (f *ExporterFactory) Register(format string, exporter Exporter) {
	f.exporters[format] = exporter
}

func (f *ExporterFactory) GetExporter(format string) (Exporter, error) {
	exporter, exists := f.exporters[format]
	if !exists {
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
	return exporter, nil
}

type Exporter interface {
	Export(results []*models.Result, options models.ExportOptions) error
	ExportToWriter(results []*models.Result, w io.Writer) error
	SupportedFormats() []string
}

type JSONExporter struct{}

func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

func (e *JSONExporter) Export(results []*models.Result, options models.ExportOptions) error {
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if options.Pretty {
		encoder.SetIndent("", "  ")
	}

	data := e.prepareData(results)
	return encoder.Encode(data)
}

func (e *JSONExporter) ExportToWriter(results []*models.Result, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	data := e.prepareData(results)
	return encoder.Encode(data)
}

func (e *JSONExporter) prepareData(results []*models.Result) []map[string]interface{} {
	var data []map[string]interface{}
	for _, result := range results {
		if result.Error != nil {
			continue
		}
		item := map[string]interface{}{
			"url":      result.URL,
			"data":     result.Data,
			"metadata": result.Metadata,
		}
		data = append(data, item)
	}
	return data
}

func (e *JSONExporter) SupportedFormats() []string {
	return []string{"json"}
}

type CSVExporter struct{}

func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

func (e *CSVExporter) Export(results []*models.Result, options models.ExportOptions) error {
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if options.Delimiter != "" {
		writer.Comma = rune(options.Delimiter[0])
	}
	defer writer.Flush()

	if len(options.Headers) > 0 {
		if err := writer.Write(options.Headers); err != nil {
			return err
		}
	} else if len(results) > 0 && results[0].Data != nil {
		headers := e.extractHeaders(results[0].Data)
		if err := writer.Write(headers); err != nil {
			return err
		}
	}

	for _, result := range results {
		if result.Error != nil {
			continue
		}
		row := e.extractRow(result, options.Headers)
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func (e *CSVExporter) ExportToWriter(results []*models.Result, w io.Writer) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	if len(results) > 0 && results[0].Data != nil {
		headers := e.extractHeaders(results[0].Data)
		if err := writer.Write(headers); err != nil {
			return err
		}
	}

	for _, result := range results {
		if result.Error != nil {
			continue
		}
		row := e.extractRow(result, nil)
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func (e *CSVExporter) extractHeaders(data map[string]interface{}) []string {
	var headers []string
	headers = append(headers, "url")
	for key := range data {
		headers = append(headers, key)
	}
	return headers
}

func (e *CSVExporter) extractRow(result *models.Result, headers []string) []string {
	var row []string
	
	if headers == nil {
		row = append(row, result.URL)
		for _, value := range result.Data {
			row = append(row, fmt.Sprintf("%v", value))
		}
	} else {
		for _, header := range headers {
			if header == "url" {
				row = append(row, result.URL)
			} else if value, exists := result.Data[header]; exists {
				row = append(row, fmt.Sprintf("%v", value))
			} else {
				row = append(row, "")
			}
		}
	}
	
	return row
}

func (e *CSVExporter) SupportedFormats() []string {
	return []string{"csv"}
}

type XMLExporter struct{}

func NewXMLExporter() *XMLExporter {
	return &XMLExporter{}
}

type XMLRoot struct {
	XMLName xml.Name    `xml:"results"`
	Items   []XMLItem   `xml:"item"`
}

type XMLItem struct {
	URL      string                 `xml:"url"`
	Data     map[string]interface{} `xml:"data"`
	Metadata models.Metadata        `xml:"metadata"`
}

func (e *XMLExporter) Export(results []*models.Result, options models.ExportOptions) error {
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := xml.NewEncoder(file)
	if options.Pretty {
		encoder.Indent("", "  ")
	}
	defer encoder.Close()

	rootElement := options.RootElement
	if rootElement == "" {
		rootElement = "results"
	}

	file.WriteString(xml.Header)
	
	root := XMLRoot{}
	for _, result := range results {
		if result.Error != nil {
			continue
		}
		item := XMLItem{
			URL:      result.URL,
			Data:     result.Data,
			Metadata: result.Metadata,
		}
		root.Items = append(root.Items, item)
	}

	return encoder.Encode(root)
}

func (e *XMLExporter) ExportToWriter(results []*models.Result, w io.Writer) error {
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	defer encoder.Close()

	w.Write([]byte(xml.Header))

	root := XMLRoot{}
	for _, result := range results {
		if result.Error != nil {
			continue
		}
		item := XMLItem{
			URL:      result.URL,
			Data:     result.Data,
			Metadata: result.Metadata,
		}
		root.Items = append(root.Items, item)
	}

	return encoder.Encode(root)
}

func (e *XMLExporter) SupportedFormats() []string {
	return []string{"xml"}
}