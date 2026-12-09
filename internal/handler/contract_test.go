package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/handler/media"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/handler/search"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/mcpserver"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/registry"
)

var searchToolNames = []string{
	"search_web",
	"search_news",
	"search_books",
	"search_images",
	"search_videos",
}

type contractEngine struct{}

func (e *contractEngine) WebSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{
		{Title: "The Go Programming Language", URL: "https://go.dev/", Description: "Go is an open source programming language that makes it easy to build simple, reliable, and efficient software."},
		{Title: "Effective Go", URL: "https://go.dev/doc/effective_go", Description: "A document that gives tips for writing clear, idiomatic Go code."},
	}, nil
}

func (e *contractEngine) NewsSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{
		{Title: "Go 1.27 released", URL: "https://news.example/go-1-27", Description: "The Go team announced Go 1.27.", Source: "Gopher News", Date: "2026-12-01"},
		{Title: "Go modules update", URL: "https://news.example/go-modules", Description: "Module graph pruning notes.", Source: "Gopher News", Date: "2026-11-15"},
	}, nil
}

func (e *contractEngine) BookSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{
		{Title: "The Go Programming Language", URL: "https://openlibrary.org/works/OL1W", Description: "Kernighan and Donovan.", Author: "Alan A. A. Donovan"},
		{Title: "Go in Action", URL: "https://openlibrary.org/works/OL2W", Description: "Concurrency and tooling.", Author: "William Kennedy"},
	}, nil
}

func (e *contractEngine) ImageSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{
		{Title: "Gopher mascot", URL: "https://go.dev/blog/gopher", ImageURL: "https://go.dev/blog/gopher/header.jpg", Thumbnail: "https://go.dev/blog/gopher/thumb.jpg"},
		{Title: "Gopher plush", URL: "https://example.com/gopher-plush", ImageURL: "https://img.example/gopher.png", Thumbnail: "https://img.example/gopher-t.png"},
	}, nil
}

func (e *contractEngine) VideoSearch(context.Context, string, int) ([]models.SearchResult, error) {
	return []models.SearchResult{
		{Title: "Go tour", URL: "https://video.example/watch?v=tour", ImageURL: "https://video.example/tour.mp4", Thumbnail: "https://video.example/tour.jpg", Duration: "12:01", Publisher: "Go Team"},
		{Title: "Same URL clip", URL: "https://video.example/watch?v=same", ImageURL: "https://video.example/watch?v=same", Thumbnail: "https://video.example/same.jpg"},
	}, nil
}

func (e *contractEngine) FetchContent(_ context.Context, rawURL string) (*engine.FetchedContent, error) {
	return &engine.FetchedContent{URL: rawURL, Title: "unused", Content: "unused"}, nil
}

func registerContractTools() {
	eng := &contractEngine{}
	search.Register(eng)
	media.Register(eng)
}

func searchToolsFromGlobal(t *testing.T) []registry.Tool {
	t.Helper()
	wanted := make(map[string]bool, len(searchToolNames))
	for _, name := range searchToolNames {
		wanted[name] = true
	}
	var tools []registry.Tool
	for _, tool := range registry.Global.List() {
		if wanted[tool.Name()] {
			tools = append(tools, tool)
			delete(wanted, tool.Name())
		}
	}
	if len(wanted) != 0 {
		t.Fatalf("registry.Global missing search tools: %v", wanted)
	}
	slices.SortFunc(tools, func(a, b registry.Tool) int {
		return strings.Compare(a.Name(), b.Name())
	})
	return tools
}

func contractClient(t *testing.T) *mcp.ClientSession {
	t.Helper()
	registerContractTools()
	server, err := mcpserver.New("contract-test", "1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range searchToolsFromGlobal(t) {
		tool.Register(server)
	}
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
	client, err := mcp.NewClient(&mcp.ClientOptions{Implementation: &protocol.Implementation{Name: "contract-client", Version: "1"}})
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

func resultIsError(res *protocol.CallToolResult) bool {
	value, _ := res.IsError.Get()
	return value
}

func structuredObject(t *testing.T, res *protocol.CallToolResult) map[string]any {
	t.Helper()
	raw, ok := res.StructuredContent.Get()
	if !ok {
		t.Fatal("structuredContent absent")
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	return object
}

func assertSharedShape(t *testing.T, object map[string]any) {
	t.Helper()
	for _, key := range []string{"summary", "query", "search_type", "total_count", "results"} {
		if _, ok := object[key]; !ok {
			t.Errorf("missing top-level %q: %s", key, object)
		}
	}
	for _, key := range []string{"data", "results_md", "version"} {
		if _, ok := object[key]; ok {
			t.Errorf("obsolete key %q remains: %s", key, object)
		}
	}
	results, ok := object["results"].([]any)
	if !ok || results == nil {
		t.Fatalf("results=%#v, want array", object["results"])
	}
	for i, item := range results {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("results[%d]=%#v", i, item)
		}
		if _, ok := row["url"]; !ok {
			t.Errorf("results[%d] missing url: %s", i, row)
		}
		if _, ok := row["page_url"]; ok {
			t.Errorf("results[%d] has page_url: %s", i, row)
		}
	}
}

func marshalResult(t *testing.T, res *protocol.CallToolResult) []byte {
	t.Helper()
	body, err := jsonv2.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func canonicalJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestEveryToolSameShapePerFormat(t *testing.T) {
	client := contractClient(t)
	for _, name := range searchToolNames {
		for _, format := range models.FormatValues() {
			t.Run(name+"/"+string(format), func(t *testing.T) {
				res, err := client.CallTool(t.Context(), name, map[string]any{"query": "golang", "max_results": 2, "format": string(format)})
				if err != nil || resultIsError(res) {
					t.Fatalf("err=%v result=%q", err, resultText(res))
				}
				object := structuredObject(t, res)
				assertSharedShape(t, object)
				if object["search_type"] != strings.TrimPrefix(name, "search_") {
					t.Fatalf("search_type=%v", object["search_type"])
				}
				switch format {
				case models.FormatJSON:
					if len(res.Content) != 1 {
						t.Fatalf("json content blocks=%d", len(res.Content))
					}
					if !bytes.Equal(canonicalJSON(t, []byte(resultText(res))), canonicalJSON(t, func() []byte {
						raw, _ := res.StructuredContent.Get()
						return raw
					}())) {
						t.Fatalf("json text not JSON-equal to structuredContent")
					}
				case models.FormatMarkdown:
					if len(res.Content) != 1 || !strings.Contains(resultText(res), "Search Results") {
						t.Fatalf("markdown=%q blocks=%d", resultText(res), len(res.Content))
					}
				case models.FormatStructured:
					if len(res.Content) != 0 {
						t.Fatalf("structured content=%q", resultText(res))
					}
				}
			})
		}
	}
}

func TestEveryToolRejectsInvalidInput(t *testing.T) {
	client := contractClient(t)
	cases := []struct {
		name    string
		args    map[string]any
		contain string
	}{
		{name: "query/empty", args: map[string]any{"query": ""}, contain: "minLength"},
		{name: "query/whitespace", args: map[string]any{"query": "   "}, contain: ""},
		{name: "format", args: map[string]any{"query": "golang", "format": "yaml"}, contain: "enum"},
		{name: "max_results/0", args: map[string]any{"query": "golang", "max_results": 0}, contain: "minimum"},
		{name: "max_results/-1", args: map[string]any{"query": "golang", "max_results": -1}, contain: "minimum"},
		{name: "max_results/51", args: map[string]any{"query": "golang", "max_results": 51}, contain: "maximum"},
		{name: "max_results/1000000000", args: map[string]any{"query": "golang", "max_results": 1000000000}, contain: "maximum"},
		{name: "fraction", args: map[string]any{"query": "golang", "max_results": 2.5}, contain: "type"},
		{name: "unknown_field", args: map[string]any{"query": "golang", "bypass_minification": true}, contain: "additionalProperties"},
	}
	for _, name := range searchToolNames {
		for _, tc := range cases {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				res, err := client.CallTool(t.Context(), name, tc.args)
				if err != nil {
					t.Fatalf("call error: %v", err)
				}
				text := resultText(res)
				if !resultIsError(res) {
					t.Fatalf("accepted %v: %q", tc.args, text)
				}
				if !strings.Contains(text, tc.contain) {
					t.Fatalf("error=%q, want %q", text, tc.contain)
				}
			})
		}
	}
}

func TestOutputSchemaSharedAcrossTools(t *testing.T) {
	client := contractClient(t)
	listed, err := client.ListTools(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	schemas := map[string][]byte{}
	for _, tool := range listed.Tools {
		if !slices.Contains(searchToolNames, tool.Name) {
			continue
		}
		if tool.OutputSchema == nil {
			t.Fatalf("%s declared no outputSchema", tool.Name)
		}
		body, err := json.Marshal(tool.OutputSchema)
		if err != nil {
			t.Fatal(err)
		}
		schemas[tool.Name] = body
	}
	if len(schemas) != len(searchToolNames) {
		t.Fatalf("listed search tools=%d want %d", len(schemas), len(searchToolNames))
	}
	var first []byte
	var firstName string
	for _, name := range searchToolNames {
		body := schemas[name]
		if first == nil {
			first, firstName = body, name
			continue
		}
		if !bytes.Equal(first, body) {
			t.Fatalf("outputSchema for %s differs from %s:\n%s\n%s", name, firstName, first, body)
		}
	}
}

func TestFormatWireBytes(t *testing.T) {
	client := contractClient(t)
	sizes := map[models.Format]int{}
	var jsonText, jsonStructured []byte
	for _, format := range models.FormatValues() {
		res, err := client.CallTool(t.Context(), "search_web", map[string]any{"query": "golang", "max_results": 2, "format": string(format)})
		if err != nil || resultIsError(res) {
			t.Fatalf("format=%s err=%v result=%q", format, err, resultText(res))
		}
		body := marshalResult(t, res)
		sizes[format] = len(body)
		t.Logf("R11 %s bytes=%d", format, len(body))
		if format == models.FormatJSON {
			jsonText = []byte(resultText(res))
			raw, ok := res.StructuredContent.Get()
			if !ok {
				t.Fatal("json structuredContent absent")
			}
			jsonStructured = raw
		}
	}
	jsonTotal := sizes[models.FormatJSON]
	markdownTotal := sizes[models.FormatMarkdown]
	structuredTotal := sizes[models.FormatStructured]
	if markdownTotal > jsonTotal {
		t.Fatalf("markdown %d > json %d", markdownTotal, jsonTotal)
	}
	if structuredTotal > jsonTotal/2+64 {
		t.Fatalf("structured %d > json/2+64 (%d)", structuredTotal, jsonTotal/2+64)
	}
	if !bytes.Equal(canonicalJSON(t, jsonText), canonicalJSON(t, jsonStructured)) {
		t.Fatalf("json text not JSON-equal to structuredContent")
	}
}

func TestResultShapeGolden(t *testing.T) {
	client := contractClient(t)
	fixtures := map[string]any{}
	for _, name := range searchToolNames {
		res, err := client.CallTool(t.Context(), name, map[string]any{"query": "golang", "max_results": 2, "format": "structured"})
		if err != nil || resultIsError(res) {
			t.Fatalf("%s err=%v result=%q", name, err, resultText(res))
		}
		object := structuredObject(t, res)
		assertSharedShape(t, object)
		fixtures[name] = object
	}
	body, err := json.MarshalIndent(fixtures, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	body = append(body, '\n')
	goldenPath := filepath.Join("testdata", "result_shape.golden")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, body, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(body, want) {
		t.Fatalf("golden mismatch\n got=%s\nwant=%s", body, want)
	}
}
