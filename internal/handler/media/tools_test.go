package media

import (
	"context"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

type mockMediaEngine struct{}

func (m *mockMediaEngine) ImageSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{{Title: "Image Result", URL: "https://example.com/page", ImageURL: "https://example.com/image"}}, nil
}
func (m *mockMediaEngine) VideoSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{{Title: "Video Result", URL: "https://example.com/watch"}}, nil
}

func TestMediaToolHandle(t *testing.T) {
	engine := &mockMediaEngine{}
	for _, format := range models.FormatValues() {
		t.Run(string(format), func(t *testing.T) {
			tool := &MediaTool{Engine: engine, Type: "images", SearchFunc: engine.ImageSearch, Desc: "Test description"}
			res, response, err := tool.Handle(context.Background(), nil, MediaInput{Query: "test image", MaxResults: 1, Format: format})
			if err != nil || response == nil || len(response.Results) != 1 {
				t.Fatalf("response=%+v err=%v", response, err)
			}
			if response.Results[0].URL != "https://example.com/page" || response.Results[0].MediaURL != "https://example.com/image" {
				t.Errorf("result=%+v", response.Results[0])
			}
			if format == models.FormatStructured && len(res.Content) != 0 {
				t.Errorf("structured content=%v", res.Content)
			}
			if format == models.FormatMarkdown && !strings.Contains(mediaResultText(t, res), "Image Result") {
				t.Errorf("markdown=%q", mediaResultText(t, res))
			}
		})
	}
	if (&MediaTool{Type: "images"}).Name() != "search_images" {
		t.Fatal("wrong tool name")
	}
}
