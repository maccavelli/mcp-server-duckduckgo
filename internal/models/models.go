package models

import (
	"fmt"
	"strings"
)

// Format selects the text representation of a search response.
type Format string

const (
	FormatJSON       Format = "json"
	FormatMarkdown   Format = "markdown"
	FormatStructured Format = "structured"
)

// FormatValues returns every supported format in contract order.
func FormatValues() []Format {
	return []Format{FormatJSON, FormatMarkdown, FormatStructured}
}

// ParseFormat validates an explicitly selected format.
func ParseFormat(value string) (Format, error) {
	format := Format(value)
	for _, allowed := range FormatValues() {
		if format == allowed {
			return format, nil
		}
	}
	return "", fmt.Errorf("format %q must be one of json, markdown, structured", value)
}

const (
	// FetchStatusOK means the page text was extracted in full.
	FetchStatusOK = "ok"
	// FetchStatusEmpty means the page had no readable text.
	FetchStatusEmpty = "empty"
	// FetchStatusTruncated means the text was cut at 15,000 characters.
	FetchStatusTruncated = "truncated"
	// FetchStatusError means the fetch failed.
	FetchStatusError = "error"
)

// TruncationNote is the markdown line for a cut page. It is not part of Content.
const TruncationNote = "truncated at 15,000 characters"

// SearchResult represents one result from any search tool.
type SearchResult struct {
	Title        string `json:"title"`
	URL          string `json:"url"`
	Description  string `json:"description,omitempty"`
	Content      string `json:"content,omitempty"`
	FetchStatus  string `json:"fetch_status,omitempty"`
	FetchError   string `json:"fetch_error,omitempty"`
	Source       string `json:"source,omitempty"`
	Date         string `json:"date,omitempty"`
	MediaURL     string `json:"media_url,omitempty"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ImageURL and Thumbnail are engine inputs to the shared media mapping;
	// neither legacy field is part of the result schema.
	ImageURL  string `json:"-"`
	Thumbnail string `json:"-"`
	Duration  string `json:"duration,omitempty"`
	Publisher string `json:"publisher,omitempty"`
	Author    string `json:"author,omitempty"`
	Info      string `json:"info,omitempty"`
}

// SearchResponse is the shared structured result for every search tool.
type SearchResponse struct {
	Summary    string         `json:"summary"`
	Query      string         `json:"query"`
	SearchType string         `json:"search_type"`
	Endpoint   string         `json:"endpoint,omitempty"`
	TotalCount int            `json:"total_count"`
	Results    []SearchResult `json:"results"`
	// SessionID echoes a non-empty caller session_id. Empty stays omitted.
	SessionID string `json:"session_id,omitempty"`
}

// ToMarkdown renders every search result through the shared result fields.
func (r SearchResponse) ToMarkdown() string {
	var res strings.Builder
	fmt.Fprintf(&res, "# %s Search Results for '%s'\n\n", r.SearchType, r.Query)
	for i, item := range r.Results {
		fmt.Fprintf(&res, "### %d. %s\n", i+1, item.Title)
		if item.MediaURL != "" {
			fmt.Fprintf(&res, "![%s](%s)\n", item.Title, item.MediaURL)
			fmt.Fprintf(&res, "[View Page](%s)\n\n", item.URL)
		} else {
			fmt.Fprintf(&res, "[%s](%s)\n", item.Title, item.URL)
			if item.Description != "" {
				fmt.Fprintf(&res, "> %s\n\n", item.Description)
			} else {
				res.WriteString("\n")
			}
		}
		if item.Content != "" {
			note := ""
			if item.FetchStatus == FetchStatusTruncated {
				note = "\n\n" + TruncationNote
			}
			fmt.Fprintf(&res, "<details>\n<summary>Page Content</summary>\n\n%s%s\n\n</details>\n\n", item.Content, note)
		}
	}
	return res.String()
}
