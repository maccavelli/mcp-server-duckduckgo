package search

import (
	"context"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func TestNewsToolDesc(t *testing.T) {
	if !strings.Contains(newsToolDesc, "short keyword query") {
		t.Fatal("news tool description does not name a short keyword query")
	}
}

func TestNewsEndpoint(t *testing.T) {
	eng := &mockEngine{}
	tool := &Tool{Engine: eng, Type: "news", SearchFunc: eng.NewsSearch}
	_, response, err := tool.Handle(context.Background(), nil, Input{Query: "Federal Reserve", Format: models.FormatJSON})
	if err != nil || response.Endpoint != "DuckDuckGo" {
		t.Fatalf("response=%+v err=%v", response, err)
	}
}
