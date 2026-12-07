package media

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func newMediaWireClient(t *testing.T, tool *MediaTool) *mcp.ClientSession {
	t.Helper()
	server, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &protocol.Implementation{Name: "wire-test", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	tool.Register(server)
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

func mediaListEntry(t *testing.T, tool *MediaTool) *protocol.Tool {
	t.Helper()
	client := newMediaWireClient(t, tool)
	tools, err := client.ListTools(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range tools.Tools {
		if entry.Name == tool.Name() {
			return &entry
		}
	}
	t.Fatalf("tool %s not listed", tool.Name())
	return nil
}

func mediaSchemaProp(t *testing.T, tool *protocol.Tool, prop string) map[string]any {
	t.Helper()
	body, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(body, &schema); err != nil {
		t.Fatal(err)
	}
	props := schema["properties"].(map[string]any)
	property, ok := props[prop].(map[string]any)
	if !ok {
		t.Fatalf("no property %q: %s", prop, body)
	}
	return property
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
			want := map[string]bool{"json": true, "markdown": true, "structured": true}
			for _, value := range enum {
				if text, _ := value.(string); !want[text] {
					t.Fatalf("unexpected enum value %v", value)
				}
			}
			if strings.Contains(format["description"].(string), ",enum=") {
				t.Fatalf("inert tag suffix remains: %v", format["description"])
			}
			maxResults := mediaSchemaProp(t, entry, "max_results")
			if maxResults["minimum"] != float64(1) || maxResults["maximum"] != float64(50) || maxResults["default"] != float64(5) {
				t.Fatalf("max_results=%v", maxResults)
			}
			if mediaSchemaProp(t, entry, "query")["minLength"] != float64(1) {
				t.Fatal("query minLength missing")
			}
			if entry.Title == "" || entry.Annotations == nil || !entry.Annotations.ReadOnlyHint || entry.Annotations.OpenWorldHint == nil || !*entry.Annotations.OpenWorldHint {
				t.Fatal("title/annotations not set")
			}
		})
	}
}

func mediaCallOverWire(t *testing.T, tool *MediaTool, args map[string]any) *protocol.CallToolResult {
	t.Helper()
	client := newMediaWireClient(t, tool)
	res, err := client.CallTool(t.Context(), tool.Name(), args)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func mediaResultText(t *testing.T, res *protocol.CallToolResult) string {
	t.Helper()
	var parts []string
	for _, block := range res.Content {
		text, err := block.AsTextContent()
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, text.Text)
	}
	return strings.Join(parts, "\n")
}

func mediaIsError(res *protocol.CallToolResult) bool {
	value, _ := res.IsError.Get()
	return value
}

func TestMediaWireInvalidFormatRejected(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "format": "yaml"})
	if !mediaIsError(res) {
		t.Fatalf("format=yaml accepted: %q", mediaResultText(t, res))
	}
}

func TestMediaWireMaxResultsBounds(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "max_results": 51})
	if !mediaIsError(res) {
		t.Fatal("max_results=51 accepted")
	}
}

type countingMediaEngine struct {
	mockMediaEngine
	gotMax int
}

func (e *countingMediaEngine) ImageSearch(_ context.Context, _ string, maxResults int) ([]models.SearchResult, error) {
	e.gotMax = maxResults
	return []models.SearchResult{{Title: "I", ImageURL: "https://img.example/1"}}, nil
}

func TestMediaWireDefaultMaxResults(t *testing.T) {
	eng := &countingMediaEngine{}
	tool := &MediaTool{Engine: eng, Type: "images", SearchFunc: eng.ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat"})
	if mediaIsError(res) || eng.gotMax != 5 {
		t.Fatalf("default max results: got=%d error=%q", eng.gotMax, mediaResultText(t, res))
	}
}

func TestMediaWireJSONContentFallback(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res := mediaCallOverWire(t, tool, map[string]any{"query": "cat", "format": "json"})
	if mediaIsError(res) || mediaResultText(t, res) == "" {
		t.Fatalf("json fallback=%q", mediaResultText(t, res))
	}
	raw, ok := res.StructuredContent.Get()
	if !ok {
		t.Fatal("structuredContent absent")
	}
	var fromText, fromStructured any
	if err := json.Unmarshal([]byte(mediaResultText(t, res)), &fromText); err != nil {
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

func TestMediaHandleWhitespaceQueryRejected(t *testing.T) {
	tool := &MediaTool{Engine: &mockMediaEngine{}, Type: "images", SearchFunc: (&mockMediaEngine{}).ImageSearch}
	res, out, err := tool.Handle(context.Background(), nil, MediaInput{Query: "   "})
	if err == nil || res != nil || out != nil {
		t.Fatalf("res=%v out=%v err=%v", res, out, err)
	}
}
