package parser

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/antchfx/htmlquery"
	"github.com/yourusername/web-scraper/internal/models"
	"golang.org/x/net/html"
)

type Parser interface {
	Parse(html string, selectors []models.Selector) (map[string]interface{}, error)
	ParseOne(html string, selector models.Selector) (interface{}, error)
	ValidateSelector(selector models.Selector) error
}

type HTMLParser struct {
	cssEngine   *CSSEngine
	xpathEngine *XPathEngine
}

func New() Parser {
	return &HTMLParser{
		cssEngine:   NewCSSEngine(),
		xpathEngine: NewXPathEngine(),
	}
}

func (p *HTMLParser) Parse(htmlContent string, selectors []models.Selector) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	for _, selector := range selectors {
		value, err := p.ParseOne(htmlContent, selector)
		if err != nil {
			continue
		}
		
		if selector.Transform != nil {
			value = selector.Transform(value)
		}
		
		result[selector.Name] = value
	}

	return result, nil
}

func (p *HTMLParser) ParseOne(htmlContent string, selector models.Selector) (interface{}, error) {
	switch selector.Type {
	case models.CSS:
		return p.cssEngine.Extract(htmlContent, selector)
	case models.XPath:
		return p.xpathEngine.Extract(htmlContent, selector)
	default:
		return nil, fmt.Errorf("unsupported selector type: %s", selector.Type)
	}
}

func (p *HTMLParser) ValidateSelector(selector models.Selector) error {
	if selector.Name == "" {
		return fmt.Errorf("selector name is required")
	}
	if selector.Path == "" {
		return fmt.Errorf("selector path is required")
	}
	if selector.Type != models.CSS && selector.Type != models.XPath {
		return fmt.Errorf("invalid selector type: %s", selector.Type)
	}
	return nil
}

type CSSEngine struct{}

func NewCSSEngine() *CSSEngine {
	return &CSSEngine{}
}

func (e *CSSEngine) Extract(htmlContent string, selector models.Selector) (interface{}, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	selection := doc.Find(selector.Path)
	
	if selection.Length() == 0 {
		return nil, fmt.Errorf("no elements found for selector: %s", selector.Path)
	}

	if selector.Multiple {
		var results []interface{}
		selection.Each(func(i int, s *goquery.Selection) {
			value := e.extractValue(s, selector.Attribute)
			if value != "" {
				results = append(results, value)
			}
		})
		return results, nil
	}

	return e.extractValue(selection.First(), selector.Attribute), nil
}

func (e *CSSEngine) extractValue(s *goquery.Selection, attribute string) string {
	switch attribute {
	case "", "text":
		return strings.TrimSpace(s.Text())
	case "html":
		html, _ := s.Html()
		return html
	default:
		val, _ := s.Attr(attribute)
		return val
	}
}

type XPathEngine struct{}

func NewXPathEngine() *XPathEngine {
	return &XPathEngine{}
}

func (e *XPathEngine) Extract(htmlContent string, selector models.Selector) (interface{}, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	nodes, err := htmlquery.QueryAll(doc, selector.Path)
	if err != nil {
		return nil, err
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("no elements found for xpath: %s", selector.Path)
	}

	if selector.Multiple {
		var results []interface{}
		for _, node := range nodes {
			value := e.extractValue(node, selector.Attribute)
			if value != "" {
				results = append(results, value)
			}
		}
		return results, nil
	}

	return e.extractValue(nodes[0], selector.Attribute), nil
}

func (e *XPathEngine) extractValue(node *html.Node, attribute string) string {
	switch attribute {
	case "", "text":
		return strings.TrimSpace(htmlquery.InnerText(node))
	case "html":
		return htmlquery.OutputHTML(node, false)
	default:
		return htmlquery.SelectAttr(node, attribute)
	}
}