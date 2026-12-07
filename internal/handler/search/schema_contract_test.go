package search

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/mcpserver"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func newWireClient(t *testing.T, register func(*mcp.Server)) *mcp.ClientSession {
	return newWireClientWithOrchestrator(t, register)
}

func newWireClientWithOrchestrator(t *testing.T, register func(*mcp.Server)) *mcp.ClientSession {
	t.Helper()
	server, err := mcpserver.New("wire-test", "1")
	if err != nil {
		t.Fatal(err)
	}
	register(server)
	serverEnd, clientEnd := transport.InMemory()
	type connected struct {
		session *mcp.ServerSession
		err     error
	}
	ready := make(chan connected, 1)
	go func() {
		session, err := server.Connect(context.Background(), serverEnd)
		ready <- connected{session, err}
	}()
	client, err := mcp.NewClient(&mcp.ClientOptions{Implementation: &protocol.Implementation{Name: "wire-client", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	clientSession, err := client.Connect(t.Context(), clientEnd)
	if err != nil {
		t.Fatal(err)
	}
	connectedServer := <-ready
	if connectedServer.err != nil {
		t.Fatal(connectedServer.err)
	}
	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = connectedServer.session.Close()
	})
	return clientSession
}

func listToolEntry(t *testing.T, register func(*mcp.Server), name string) *protocol.Tool {
	t.Helper()
	client := newWireClient(t, register)
	tools, err := client.ListTools(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == name {
			return &tool
		}
	}
	t.Fatalf("tool %s not listed", name)
	return nil
}

func schemaProp(t *testing.T, tool *protocol.Tool, prop string) map[string]any {
	t.Helper()
	body, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(body, &schema); err != nil {
		t.Fatal(err)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("no properties in schema: %s", body)
	}
	property, ok := props[prop].(map[string]any)
	if !ok {
		t.Fatalf("no property %q in schema: %s", prop, body)
	}
	return property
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
			want := map[string]bool{"json": true, "markdown": true, "structured": true}
			for _, value := range enum {
				if text, _ := value.(string); !want[text] {
					t.Fatalf("unexpected enum value %v", value)
				}
			}
			if strings.Contains(format["description"].(string), ",enum=") {
				t.Fatalf("description carries an inert suffix: %v", format["description"])
			}
			maxResults := schemaProp(t, entry, "max_results")
			if maxResults["minimum"] != float64(1) || maxResults["maximum"] != float64(50) || maxResults["default"] != float64(5) {
				t.Fatalf("max_results=%v", maxResults)
			}
			if schemaProp(t, entry, "query")["minLength"] != float64(1) {
				t.Fatal("query minLength missing")
			}
			if entry.Title == "" || entry.Annotations == nil || !entry.Annotations.ReadOnlyHint || entry.Annotations.OpenWorldHint == nil || !*entry.Annotations.OpenWorldHint {
				t.Fatal("title or annotations not set")
			}
		})
	}
}

func TestFetchURLToolSchemaContract(t *testing.T) {
	entry := listToolEntry(t, (&FetchURLTool{Engine: &mockEngine{}}).Register, "fetch_url")
	if schemaProp(t, entry, "url")["minLength"] != float64(1) {
		t.Fatal("url minLength missing")
	}
	if entry.Title == "" || entry.Annotations == nil || !entry.Annotations.ReadOnlyHint {
		t.Fatal("fetch_url title/annotations not set")
	}
}

func callOverWire(t *testing.T, register func(*mcp.Server), name string, args map[string]any) *protocol.CallToolResult {
	t.Helper()
	client := newWireClient(t, register)
	res, err := client.CallTool(t.Context(), name, args)
	if err != nil {
		t.Fatalf("call error: %v", err)
	}
	return res
}

func resultIsError(res *protocol.CallToolResult) bool {
	value, _ := res.IsError.Get()
	return value
}

func resultText(res *protocol.CallToolResult) string {
	if res == nil {
		return ""
	}
	var parts []string
	for _, block := range res.Content {
		if text, err := block.AsTextContent(); err == nil {
			parts = append(parts, text.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func TestWireInvalidFormatRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "format": "yaml"})
	if !resultIsError(res) || !strings.Contains(resultText(res), "enum") {
		t.Fatalf("format error=%q", resultText(res))
	}
}

func TestWireMaxResultsBounds(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	for _, bound := range []int{0, 51} {
		res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "max_results": bound})
		if !resultIsError(res) {
			t.Fatalf("max_results=%d accepted", bound)
		}
	}
}

type countingSearchEngine struct {
	mockEngine
	gotMax int
}

func (e *countingSearchEngine) WebSearch(_ context.Context, _ string, maxResults int) ([]models.SearchResult, error) {
	e.gotMax = maxResults
	return []models.SearchResult{{Title: "T", URL: "https://example.com"}}, nil
}

func TestWireDefaultMaxResults(t *testing.T) {
	eng := &countingSearchEngine{}
	tool := &Tool{Engine: eng, Type: "web", SearchFunc: eng.WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang"})
	if resultIsError(res) || eng.gotMax != 5 {
		t.Fatalf("default max results: got=%d error=%q", eng.gotMax, resultText(res))
	}
}

func TestWireJSONContentFallback(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "golang", "format": "json"})
	if resultIsError(res) || resultText(res) == "" {
		t.Fatalf("json fallback=%q", resultText(res))
	}
	raw, ok := res.StructuredContent.Get()
	if !ok {
		t.Fatal("structuredContent absent")
	}
	var fromText, fromStructured any
	if err := json.Unmarshal([]byte(resultText(res)), &fromText); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fromStructured); err != nil {
		t.Fatal(err)
	}
	left, _ := json.Marshal(fromText)
	right, _ := json.Marshal(fromStructured)
	if string(left) != string(right) {
		t.Fatalf("text=%s structured=%s", left, right)
	}
}

func TestHandleWhitespaceQueryRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "   "})
	if err == nil || res != nil || out != nil {
		t.Fatalf("res=%v out=%v err=%v", res, out, err)
	}
}

func TestHandleFormatEnvPrecedence(t *testing.T) {
	t.Setenv("DDG_DEFAULT_FORMAT", "markdown")
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "golang"})
	if err != nil || out == nil || !strings.Contains(resultText(res), "Search Results") {
		t.Fatalf("res=%q out=%v err=%v", resultText(res), out, err)
	}
}

func TestFetchURLSchemeRejected(t *testing.T) {
	tool := &FetchURLTool{Engine: &failIfCalledEngine{}}
	for _, rawURL := range []string{"file:///etc/passwd", "ftp://example.com/x", "notaurl", "gopher://example.com"} {
		res, _, err := tool.Handle(context.Background(), nil, FetchURLInput{URL: rawURL})
		if err == nil || res != nil {
			t.Fatalf("scheme %q: res=%v err=%v", rawURL, res, err)
		}
	}
}

type failIfCalledEngine struct{ mockEngine }

func (e *failIfCalledEngine) FetchContent(context.Context, string) (*engine.FetchedContent, error) {
	return nil, errors.New("engine reached; scheme validation should have rejected the URL first")
}
