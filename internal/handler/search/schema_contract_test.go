package search

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// listToolEntry registers one tool on a real server and returns the
// tools/list entry a client sees.
func listToolEntry(t *testing.T, register func(*mcp.Server), name string) *mcp.Tool {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "schema-test", Version: "0"}, nil)
	register(srv)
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
	for _, tool := range tl.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %s not listed", name)
	return nil
}

func schemaProp(t *testing.T, tool *mcp.Tool, prop string) map[string]any {
	t.Helper()
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("no properties in schema: %s", b)
	}
	p, ok := props[prop].(map[string]any)
	if !ok {
		t.Fatalf("no property %q in schema: %s", prop, b)
	}
	return p
}

func TestSearchToolSchemaContract(t *testing.T) {
	eng := &mockEngine{}
	for _, typ := range []string{"web", "news", "books"} {
		t.Run(typ, func(t *testing.T) {
			tool := &Tool{Engine: eng, Type: typ, SearchFunc: eng.WebSearch, Desc: "probe " + typ}
			entry := listToolEntry(t, tool.Register, "search_"+typ)

			format := schemaProp(t, entry, "format")
			enum, ok := format["enum"].([]any)
			if !ok || len(enum) != 3 {
				t.Fatalf("format enum missing or wrong: %v", format["enum"])
			}
			want := map[string]bool{"hybrid": true, "json": true, "markdown": true}
			for _, v := range enum {
				s, _ := v.(string)
				if !want[s] {
					t.Fatalf("unexpected enum value %v", v)
				}
			}
			if strings.Contains(format["description"].(string), ",enum=") {
				t.Fatalf("description still carries the inert tag suffix: %v", format["description"])
			}

			mr := schemaProp(t, entry, "max_results")
			if mr["minimum"] != float64(1) || mr["maximum"] != float64(50) {
				t.Fatalf("max_results bounds: min=%v max=%v", mr["minimum"], mr["maximum"])
			}
			if mr["default"] != float64(5) {
				t.Fatalf("max_results default: %v", mr["default"])
			}

			q := schemaProp(t, entry, "query")
			if q["minLength"] != float64(1) {
				t.Fatalf("query minLength: %v", q["minLength"])
			}

			if entry.Title == "" {
				t.Fatal("Title not set")
			}
			if entry.Annotations == nil || !entry.Annotations.ReadOnlyHint {
				t.Fatal("ReadOnlyHint not set true")
			}
			if entry.Annotations.OpenWorldHint == nil || !*entry.Annotations.OpenWorldHint {
				t.Fatal("OpenWorldHint not set true")
			}
		})
	}
}

func TestFetchURLToolSchemaContract(t *testing.T) {
	tool := &FetchURLTool{Engine: &mockEngine{}}
	entry := listToolEntry(t, tool.Register, "fetch_url")
	u := schemaProp(t, entry, "url")
	if u["minLength"] != float64(1) {
		t.Fatalf("url minLength: %v", u["minLength"])
	}
	if entry.Title == "" || entry.Annotations == nil || !entry.Annotations.ReadOnlyHint {
		t.Fatal("fetch_url Title/ReadOnlyHint not set")
	}
}

// callOverWire runs one tool call through a real client/server pair.
func callOverWire(t *testing.T, register func(*mcp.Server), name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "wire-test", Version: "0"}, nil)
	register(srv)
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
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call error: %v", err)
	}
	return res
}

func TestWireInvalidFormatRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "format": "yaml"})
	if !res.IsError {
		t.Fatal("format=yaml accepted; expected a tool error")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(tc.Text, "enum") {
		t.Fatalf("error does not name the enum: %+v", res.Content)
	}
}

func TestWireMaxResultsBounds(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "max_results": 51})
	if !res.IsError {
		t.Fatal("max_results=51 accepted; expected a tool error")
	}
	res = callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "max_results": 0})
	if !res.IsError {
		t.Fatal("max_results=0 accepted; expected a tool error (minimum 1)")
	}
}

// countingSearchEngine records the maxResults the handler passes down.
type countingSearchEngine struct {
	mockEngine
	gotMax int
}

func (e *countingSearchEngine) WebSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error) {
	e.gotMax = maxResults
	return []models.SearchResult{{Title: "T", URL: "https://example.com"}}, nil
}

func TestWireDefaultMaxResults(t *testing.T) {
	eng := &countingSearchEngine{}
	tool := &Tool{Engine: eng, Type: "web", SearchFunc: eng.WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang"})
	if res.IsError {
		t.Fatalf("omitted max_results errored: %+v", res.Content)
	}
	if eng.gotMax != 5 {
		t.Fatalf("engine received maxResults=%d, want 5 (schema default)", eng.gotMax)
	}
}

func TestWireJSONContentFallback(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	for _, format := range []string{"json", "hybrid"} {
		t.Run(format, func(t *testing.T) {
			res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "format": format})
			if res.IsError {
				t.Fatalf("unexpected error: %+v", res.Content)
			}
			if len(res.Content) == 0 {
				t.Fatal("content empty; text-only clients see nothing")
			}
			tc, ok := res.Content[0].(*mcp.TextContent)
			if !ok || tc.Text == "" {
				t.Fatalf("content[0] not text: %+v", res.Content[0])
			}
			var fromText, fromStructured any
			if err := json.Unmarshal([]byte(tc.Text), &fromText); err != nil {
				t.Fatalf("content text is not JSON: %v", err)
			}
			b, err := json.Marshal(res.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &fromStructured); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fromText, fromStructured) {
				t.Fatalf("text fallback differs from structuredContent:\n%s\nvs\n%s", tc.Text, b)
			}
		})
	}
}

func TestWireEmptyQueryRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": ""})
	if !res.IsError {
		t.Fatal("empty query accepted; expected a tool error")
	}
}

func TestHandleWhitespaceQueryRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, _, err := tool.Handle(context.Background(), nil, Input{Query: "   "})
	if err != nil {
		t.Fatal(err)
	}
	if res == nil || !res.IsError {
		t.Fatal("whitespace-only query accepted; expected a tool error")
	}
}

func TestHandleFormatEnvPrecedence(t *testing.T) {
	t.Setenv("DDG_DEFAULT_FORMAT", "markdown")
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "golang"})
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		t.Fatal("markdown format should return text only, no structured output")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(tc.Text, "Search Results") {
		t.Fatalf("env default not honoured: %+v", res.Content)
	}
}

func TestFetchURLSchemeRejected(t *testing.T) {
	tool := &FetchURLTool{Engine: &failIfCalledEngine{}}
	for _, u := range []string{"file:///etc/passwd", "ftp://example.com/x", "notaurl", "gopher://example.com"} {
		t.Run(u, func(t *testing.T) {
			res, _, err := tool.Handle(context.Background(), nil, FetchURLInput{URL: u})
			if err != nil {
				t.Fatal(err)
			}
			if res == nil || !res.IsError {
				t.Fatalf("scheme accepted for %q", u)
			}
		})
	}
}

// failIfCalledEngine fails the test if the engine is reached at all.
type failIfCalledEngine struct{ mockEngine }

func (e *failIfCalledEngine) FetchContent(ctx context.Context, rawURL string) (*engine.FetchedContent, error) {
	return nil, errors.New("engine reached; scheme validation should have rejected the URL first")
}
