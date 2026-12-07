package media

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func mediaResponseObject(t *testing.T, value any) map[string]any {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatal(err)
	}
	return object
}

func TestMediaOutputSchemaDeclared(t *testing.T) {
	engine := &mockMediaEngine{}
	tool := &MediaTool{Engine: engine, Type: "images", SearchFunc: engine.ImageSearch}
	if entry := mediaListEntry(t, tool); entry.OutputSchema == nil {
		t.Fatal("no outputSchema declared")
	}
}

func TestMediaHandleFormatEnvPrecedence(t *testing.T) {
	t.Setenv("DDG_DEFAULT_FORMAT", "markdown")
	engine := &mockMediaEngine{}
	tool := &MediaTool{Engine: engine, Type: "images", SearchFunc: engine.ImageSearch}
	res, out, err := tool.Handle(context.Background(), nil, MediaInput{Query: "go"})
	if err != nil || out == nil || !strings.Contains(mediaResultText(t, res), "Image Result") {
		t.Fatalf("res=%q out=%v err=%v", mediaResultText(t, res), out, err)
	}
}

func TestMediaSharedShape(t *testing.T) {
	engine := &mockMediaEngine{}
	for _, typ := range []string{"images", "videos"} {
		t.Run(typ, func(t *testing.T) {
			tool := &MediaTool{Engine: engine, Type: typ, SearchFunc: engine.ImageSearch}
			_, out, err := tool.Handle(context.Background(), nil, MediaInput{Query: "go", Format: models.FormatStructured})
			if err != nil {
				t.Fatal(err)
			}
			object := mediaResponseObject(t, out)
			if _, ok := object["data"]; ok {
				t.Fatalf("nested data remains: %v", object)
			}
			if object["search_type"] != typ {
				t.Fatalf("search_type=%v", object["search_type"])
			}
			results, ok := object["results"].([]any)
			if !ok || len(results) != 1 {
				t.Fatalf("top-level results=%v", object["results"])
			}
		})
	}
}

func TestVideoMediaURLNotDuplicated(t *testing.T) {
	const watch = "https://example.com/watch"
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "videos", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		return []models.SearchResult{{Title: "v", URL: watch}}, nil
	}}
	_, out, err := tool.Handle(context.Background(), nil, MediaInput{Query: "go", Format: models.FormatStructured})
	if err != nil {
		t.Fatal(err)
	}
	object := mediaResponseObject(t, out)
	results, ok := object["results"].([]any)
	if !ok || len(results) != 1 {
		t.Fatalf("top-level results=%#v, want one item", object["results"])
	}
	item, ok := results[0].(map[string]any)
	if !ok {
		t.Fatalf("result=%#v, want object", results[0])
	}
	if item["url"] != watch {
		t.Fatalf("url=%v", item["url"])
	}
	if _, ok := item["media_url"]; ok {
		t.Fatalf("duplicate media_url=%v", item["media_url"])
	}
	if _, ok := item["page_url"]; ok {
		t.Fatalf("obsolete page_url=%v", item["page_url"])
	}
}
