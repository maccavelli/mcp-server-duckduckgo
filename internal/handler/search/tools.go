package search

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/registry"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/util"
)

const searchTypeWeb = "web"

const newsToolDesc = "[DIRECTIVE: Live Events and Journalism] News search across DuckDuckGo News and Google News concurrently. Pass a short keyword query; max_results is 1-50 (default 5). The phrases today, right now, this week, and this month set freshness and are removed from the query sent to the news endpoint. Keywords: news, press, breaking, events, articles, temporal, journalism, headlines"

// Engine defines the interface for engine searches.
type Engine interface {
	WebSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error)
	NewsSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error)
	BookSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error)
	FetchContent(ctx context.Context, rawURL string) (*engine.FetchedContent, error)
}

// Tool is one search_* MCP tool.
type Tool struct {
	Engine     Engine
	Type       string
	SearchFunc func(context.Context, string, int) ([]models.SearchResult, error)
	Desc       string
}

// Name returns the MCP tool name.
func (t *Tool) Name() string {
	return fmt.Sprintf("search_%s", t.Type)
}

// Input is the argument object for a search tool.
type Input struct {
	util.UniversalBaseInput
	Query        string        `json:"query" jsonschema:"The primary search query string to execute"`
	MaxResults   int           `json:"max_results,omitempty" jsonschema:"The maximum number of search results to return. Default is 5."`
	Format       models.Format `json:"format,omitempty" jsonschema:"Output format: 'json', 'markdown', or 'structured'."`
	FetchContent bool          `json:"fetch_content,omitempty" jsonschema:"When true, fetches the full page content for each result URL using the hardened HTTP client. Default is false."`
}

// Register adds the tool to the MCP server.
func (t *Tool) Register(s *mcp.Server) {
	if err := mcp.AddTool(s, &mcp.ToolRegistration{
		Name:        t.Name(),
		Title:       "Search " + t.Type,
		Description: t.Desc,
		InputSchema: util.MustSchema(util.SearchInputSchema[Input]()),
		Annotations: util.OpenWorldAnnotations(),
	}, t.Handle); err != nil {
		panic(err)
	}
}

// Handle runs the search and returns the tool result.
func (t *Tool) Handle(ctx context.Context, request *mcp.ToolRequest, input Input) (*protocol.CallToolResult, *models.SearchResponse, error) {
	slog.Info("[BACKPLANE] [SearchTool] executing search action", "type", t.Type, "query", input.Query, "format", input.Format, "session_id", input.Session())
	input.Query = strings.TrimSpace(input.Query)
	if input.Query == "" {
		return nil, nil, fmt.Errorf("query must not be empty")
	}
	if input.MaxResults <= 0 {
		input.MaxResults = 5
	}
	if input.Format == "" {
		input.Format = models.Format(os.Getenv("DDG_DEFAULT_FORMAT"))
		if input.Format == "" {
			input.Format = models.FormatJSON
		}
	}
	if _, err := models.ParseFormat(string(input.Format)); err != nil {
		return nil, nil, err
	}

	results, err := t.SearchFunc(ctx, input.Query, input.MaxResults)
	if err != nil {
		return nil, nil, err
	}

	// When fetch_content is enabled, fetch each result's page content concurrently.
	if input.FetchContent && len(results) > 0 {
		results = fetchResultContents(ctx, t.Engine, results)
	}

	if results == nil {
		results = []models.SearchResult{}
	}
	summary := fmt.Sprintf("Found %d %s results for '%s'", len(results), t.Type, input.Query)
	if input.FetchContent {
		summary += fmt.Sprintf("; content fetched for %d of %d", fetchedCount(results), len(results))
	}
	response := &models.SearchResponse{
		Summary:    summary,
		Query:      input.Query,
		SearchType: t.Type,
		TotalCount: len(results),
		Results:    results,
	}
	if session := input.Session(); session != "" {
		response.SessionID = session
	}
	if t.Type == "news" {
		response.Endpoint = "DuckDuckGo"
	}

	switch input.Format {
	case models.FormatMarkdown:
		return mcp.TextResult(response.ToMarkdown()), response, nil
	case models.FormatStructured:
		return &protocol.CallToolResult{ResultType: "complete", Content: []protocol.ContentBlock{}}, response, nil
	case models.FormatJSON:
		res, err := mcp.JSONResult(response)
		return res, response, err
	default:
		return nil, nil, fmt.Errorf("unhandled format %q", input.Format)
	}
}

// Register adds the search tools to the registry.
func Register(searchEngine Engine) {
	registry.Global.Register(&Tool{
		Engine:     searchEngine,
		Type:       searchTypeWeb,
		SearchFunc: searchEngine.WebSearch,
		Desc:       "[DIRECTIVE: General Internet Discovery] Web search across DuckDuckGo and Google concurrently, with Bing as the fallback when both fail. Returns titles, URLs, and snippets; max_results is 1-50 (default 5). Keywords: web, internet, websites, online, general-search, urls, text, browse",
	})
	registry.Global.Register(&Tool{
		Engine:     searchEngine,
		Type:       "news",
		SearchFunc: searchEngine.NewsSearch,
		Desc:       newsToolDesc,
	})
	registry.Global.Register(&Tool{
		Engine:     searchEngine,
		Type:       "books",
		SearchFunc: searchEngine.BookSearch,
		Desc:       "[DIRECTIVE: Book Catalog Lookup] Open Library work search for title, author, and publication year. max_results is 1-50 (default 5); the catalog caps a page at 50. fetch_content reads the Open Library work pages. Keywords: books, works, authors, reading, open-library",
	})
	registry.Global.Register(&FetchURLTool{Engine: searchEngine})
}

// fetchResultContents concurrently fetches page content for each search result.
func fetchResultContents(ctx context.Context, eng Engine, results []models.SearchResult) []models.SearchResult {
	var wg sync.WaitGroup
	enriched := make([]models.SearchResult, len(results))
	copy(enriched, results)

	for i := range enriched {
		if enriched[i].URL == "" {
			continue
		}
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			fetched, err := eng.FetchContent(ctx, enriched[idx].URL)
			if err != nil {
				slog.Debug("fetch_content failed for result", "url", enriched[idx].URL, "error", err)
			}
			applyFetched(&enriched[idx], fetched, err)
		}(i)
	}
	wg.Wait()
	return enriched
}

// FetchURLTool is a standalone tool for fetching content from any URL.
type FetchURLTool struct {
	Engine Engine
}

// FetchURLInput is the argument object for fetch_url.
type FetchURLInput struct {
	util.UniversalBaseInput
	URL string `json:"url" jsonschema:"The URL to fetch content from"`
}

// Name returns the MCP tool name.
func (t *FetchURLTool) Name() string { return "fetch_url" }

// Register adds fetch_url to the MCP server.
func (t *FetchURLTool) Register(s *mcp.Server) {
	if err := mcp.AddTool(s, &mcp.ToolRegistration{
		Name:        t.Name(),
		Title:       "Fetch URL",
		Description: "[DIRECTIVE: Deep Content Retrieval] Fetches and extracts clean, readable text from an http or https URL using the hardened HTTP client with cookie persistence, UA rotation, and CAPTCHA detection. Use after search to read full page content. Other URL schemes are rejected. Keywords: fetch, read, extract, scrape, content, page, article, url",
		InputSchema: util.MustSchema(util.FetchURLSchema[FetchURLInput]()),
		Annotations: util.OpenWorldAnnotations(),
	}, t.Handle); err != nil {
		panic(err)
	}
}

// Handle fetches the URL and returns the tool result.
func (t *FetchURLTool) Handle(ctx context.Context, request *mcp.ToolRequest, input FetchURLInput) (*protocol.CallToolResult, any, error) {
	slog.Info("[BACKPLANE] [FetchURL] fetching content", "url", input.URL, "session_id", input.Session())

	if err := util.ValidateFetchURL(input.URL); err != nil {
		return nil, nil, err
	}

	fetched, err := t.Engine.FetchContent(ctx, input.URL)
	if err != nil {
		return nil, nil, err
	}
	if fetched == nil || fetched.Outcome == engine.FetchEmpty || strings.TrimSpace(fetched.Content) == "" {
		return nil, nil, fmt.Errorf("no readable content at %s", input.URL)
	}

	return mcp.TextResult(fmt.Sprintf("# %s\n\nSource: %s\n\n%s", fetched.Title, fetched.URL, fetched.Content)), nil, nil
}

const fetchErrorCap = 300

func applyFetched(item *models.SearchResult, fetched *engine.FetchedContent, err error) {
	if err != nil {
		item.Content = ""
		item.FetchStatus = models.FetchStatusError
		item.FetchError = capRunes(err.Error(), fetchErrorCap)
		return
	}
	if fetched == nil {
		item.Content = ""
		item.FetchStatus = models.FetchStatusError
		item.FetchError = "fetch returned no content"
		return
	}
	status := string(fetched.Outcome)
	if status == "" {
		if strings.TrimSpace(fetched.Content) == "" {
			status = models.FetchStatusEmpty
		} else {
			status = models.FetchStatusOK
		}
	}
	item.FetchStatus = status
	if status == models.FetchStatusEmpty || status == models.FetchStatusError {
		item.Content = ""
	} else {
		item.Content = fetched.Content
	}
	if fetched.Title != "" && item.Title == "" {
		item.Title = fetched.Title
	}
}

func fetchedCount(results []models.SearchResult) int {
	n := 0
	for _, item := range results {
		if item.FetchStatus == models.FetchStatusOK || item.FetchStatus == models.FetchStatusTruncated {
			n++
		}
	}
	return n
}

func capRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
