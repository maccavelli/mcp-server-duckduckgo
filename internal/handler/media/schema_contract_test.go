package media

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func mediaListEntry(t *testing.T, tool *MediaTool) *mcp.Tool {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "schema-test", Version: "0"}, nil)
	tool.Register(srv)
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cli := mcp.NewClient(&mcp.Implementation{Name: "schema-client", Version: "0"}, nil)
	cs, err := cli.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	tl, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range tl.Tools {
		if entry.Name == tool.Name() {
			return entry
		}
	}
	t.Fatalf("tool %s not listed", tool.Name())
	return nil
}

func mediaSchemaProp(t *testing.T, tool *mcp.Tool, prop string) map[string]any {
	t.Helper()
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	props := schema["properties"].(map[string]any)
	p, ok := props[prop].(map[string]any)
	if !ok {
		t.Fatalf("no property %q: %s", prop, b)
	}
	return p
}

func TestMediaToolSchemaContract(t *testing.T) {
	eng := &mockMediaEngine{}
	for _, typ := range []string{"images", "videos"} {
		t.Run(typ, func(t *testing.T) {
			tool := &MediaTool{Engine: eng, Type: typ, SearchFunc: eng.ImageSearch, Desc: "probe " + typ}
			entry := mediaListEntry(t, tool)

			format := mediaSchemaProp(t, entry, "format")
			enum, ok := format["enum"].([]any)
			if !ok || len(enum) != 3 {
				t.Fatalf("format enum missing: %v", format["enum"])
			}
			if strings.Contains(format["description"].(string), ",enum=") {
				t.Fatalf("inert tag suffix still present: %v", format["description"])
			}
			mr := mediaSchemaProp(t, entry, "max_results")
			if mr["minimum"] != float64(1) || mr["maximum"] != float64(50) || mr["default"] != float64(5) {
				t.Fatalf("max_results contract: %v", mr)
			}
			q := mediaSchemaProp(t, entry, "query")
			if q["minLength"] != float64(1) {
				t.Fatalf("query minLength: %v", q["minLength"])
			}
			if entry.Title == "" || entry.Annotations == nil || !entry.Annotations.ReadOnlyHint {
				t.Fatal("Title/ReadOnlyHint not set")
			}
			if entry.Annotations.OpenWorldHint == nil || !*entry.Annotations.OpenWorldHint {
				t.Fatal("OpenWorldHint not set")
			}
		})
	}
}

func mediaCallOverWire(t *testing.T, tool *MediaTool, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "wire-test", Version: "0"}, nil)
	tool.Register(srv)
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cli := mcp.NewClient(&mcp.Implementation{Name: "wire-client", Version: "0"}, nil)
	cs, err := cli.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name(), Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestMediaWireInvalidFormatRejected(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "format": "yaml"})
	if !res.IsError {
		t.Fatal("format=yaml accepted")
	}
}

func TestMediaWireMaxResultsBounds(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "max_results": 51})
	if !res.IsError {
		t.Fatal("max_results=51 accepted")
	}
}

type countingMediaEngine struct {
	mockMediaEngine
	gotMax int
}

func (e *countingMediaEngine) ImageSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error) {
	e.gotMax = maxResults
	return []models.SearchResult{{Title: "I", ImageURL: "https://img.example/1"}}, nil
}

func TestMediaWireDefaultMaxResults(t *testing.T) {
	eng := &countingMediaEngine{}
	tool := &MediaTool{Engine: eng, Type: "images", SearchFunc: eng.ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat"})
	if res.IsError {
		t.Fatalf("omitted max_results errored: %+v", res.Content)
	}
	if eng.gotMax != 5 {
		t.Fatalf("engine got maxResults=%d, want 5", eng.gotMax)
	}
}

func TestMediaWireJSONContentFallback(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	for _, format := range []string{"json", "hybrid"} {
		t.Run(format, func(t *testing.T) {
			res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "format": format})
			if res.IsError {
				t.Fatalf("unexpected error: %+v", res.Content)
			}
			if len(res.Content) == 0 {
				t.Fatal("content empty")
			}
			tc, ok := res.Content[0].(*mcp.TextContent)
			if !ok || tc.Text == "" {
				t.Fatalf("content[0] not text: %+v", res.Content[0])
			}
			var fromText, fromStructured any
			if err := json.Unmarshal([]byte(tc.Text), &fromText); err != nil {
				t.Fatalf("text not JSON: %v", err)
			}
			b, _ := json.Marshal(res.StructuredContent)
			if err := json.Unmarshal(b, &fromStructured); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fromText, fromStructured) {
				t.Fatal("text fallback differs from structuredContent")
			}
		})
	}
}

func TestMediaHandleWhitespaceQueryRejected(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res, _, err := tool.Handle(context.Background(), nil, MediaInput{Query: "   "})
	if err != nil {
		t.Fatal(err)
	}
	if res == nil || !res.IsError {
		t.Fatal("whitespace query accepted")
	}
}
