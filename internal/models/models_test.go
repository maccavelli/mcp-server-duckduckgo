package models

import (
	"strings"
	"testing"
)

func TestToMarkdownSharedShape(t *testing.T) {
	for _, response := range []SearchResponse{
		{SearchType: "web", Query: "test", Results: []SearchResult{{Title: "Test", URL: "https://example.com", Description: "desc"}}},
		{SearchType: "images", Query: "test", Results: []SearchResult{{Title: "Image", URL: "https://example.com/page", MediaURL: "https://example.com/image"}}},
	} {
		markdown := response.ToMarkdown()
		if !strings.Contains(markdown, response.Results[0].Title) || !strings.Contains(markdown, response.Query) {
			t.Errorf("markdown %q does not render the shared fields", markdown)
		}
	}
	var zero SearchResponse
	if zero.ToMarkdown() == "" {
		t.Fatal("zero-value response did not render")
	}
}

func TestParseFormatValues(t *testing.T) {
	for _, format := range FormatValues() {
		got, err := ParseFormat(string(format))
		if err != nil || got != format {
			t.Errorf("ParseFormat(%q) = %q, %v", format, got, err)
		}
	}
	for _, invalid := range []string{"", "hybrid", " ", "JSON"} {
		if _, err := ParseFormat(invalid); err == nil || !strings.Contains(err.Error(), "json, markdown, structured") {
			t.Errorf("ParseFormat(%q) error=%v", invalid, err)
		}
	}
}
