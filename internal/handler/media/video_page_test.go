package media

import (
	"context"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func TestVideoPageURL(t *testing.T) {
	const watch = "https://www.youtube.com/watch?v=abc"
	tool := &MediaTool{Type: "videos", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		return []models.SearchResult{{Title: "Video", URL: watch, Duration: "3:56", Publisher: "YouTube"}}, nil
	}}
	_, response, err := tool.Handle(context.Background(), nil, MediaInput{Query: "origami", Format: models.FormatJSON})
	if err != nil || len(response.Results) != 1 {
		t.Fatalf("response=%+v err=%v", response, err)
	}
	if response.Results[0].URL != watch || response.Results[0].MediaURL != "" {
		t.Fatalf("result=%+v", response.Results[0])
	}
}
