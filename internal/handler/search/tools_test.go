package search

import (
	"context"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

type mockEngine struct{}

func (m *mockEngine) WebSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{{URL: "https://example.com", Title: "Web Result"}}, nil
}
func (m *mockEngine) NewsSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{{Title: "News Result"}}, nil
}
func (m *mockEngine) BookSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{{Title: "Book Result"}}, nil
}
func (m *mockEngine) FetchContent(_ context.Context, rawURL string) (*engine.FetchedContent, error) {
	return &engine.FetchedContent{URL: rawURL, Title: "Mock Page", Content: "Mock content"}, nil
}

func TestToolHandle(t *testing.T) {
	eng := &mockEngine{}
	tool := &Tool{Engine: eng, Type: "web", SearchFunc: eng.WebSearch, Desc: "Test description"}
	res, response, err := tool.Handle(context.Background(), nil, Input{Query: "test query", MaxResults: 1})
	if err != nil || res == nil || response == nil {
		t.Fatalf("Handle: res=%v response=%v err=%v", res, response, err)
	}
	if response.Endpoint != "" || len(response.Results) != 1 {
		t.Errorf("response=%+v", response)
	}
	if tool.Name() != "search_web" {
		t.Errorf("name=%s", tool.Name())
	}
}

func TestFetchResultContents(t *testing.T) {
	enriched := fetchResultContents(context.Background(), &mockEngine{}, []models.SearchResult{{URL: "https://example.com/1"}, {URL: "https://example.com/2"}, {URL: ""}})
	if len(enriched) != 3 || enriched[0].Content != "Mock content" || enriched[0].Title != "Mock Page" {
		t.Fatalf("enriched=%+v", enriched)
	}
}

func TestToolHandleFetchContent(t *testing.T) {
	eng := &mockEngine{}
	tool := &Tool{Engine: eng, Type: searchTypeWeb, SearchFunc: eng.WebSearch}
	_, response, err := tool.Handle(context.Background(), nil, Input{Query: "test", FetchContent: true, Format: models.FormatJSON})
	if err != nil || len(response.Results) != 1 || response.Results[0].Content != "Mock content" {
		t.Fatalf("response=%+v err=%v", response, err)
	}
}

func TestFetchURLTool(t *testing.T) {
	tool := &FetchURLTool{Engine: &mockEngine{}}
	res, out, err := tool.Handle(context.Background(), nil, FetchURLInput{URL: "https://example.com"})
	if err != nil || out != nil || resultText(res) == "" {
		t.Fatalf("result=%q out=%v err=%v", resultText(res), out, err)
	}
}
