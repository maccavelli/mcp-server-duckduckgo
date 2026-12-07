package media

import (
	"context"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func TestImageEndpointBingSource(t *testing.T) {
	tool := &MediaTool{Type: "images", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		return []models.SearchResult{{Title: "Hubble", URL: "https://example.com/page", ImageURL: "https://example.com/image", Source: "Bing"}}, nil
	}}
	_, response, err := tool.Handle(context.Background(), nil, MediaInput{Query: "hubble", Format: models.FormatJSON})
	if err != nil || response.Results[0].Source != "Bing" || response.Endpoint != "DuckDuckGo" {
		t.Fatalf("response=%+v err=%v", response, err)
	}
}
