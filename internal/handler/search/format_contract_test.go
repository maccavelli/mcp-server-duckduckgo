package search

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-magictools/fleet/orchestrator"
)

func responseObject(t *testing.T, value any) map[string]any {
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

func TestFormatJSONShape(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: models.FormatJSON})
	if err != nil || out == nil {
		t.Fatalf("out=%v err=%v", out, err)
	}
	assertFlatResponse(t, out)
	var fromText any
	if err := json.Unmarshal([]byte(resultText(res)), &fromText); err != nil {
		t.Fatal(err)
	}
	if responseObject(t, fromText)["query"] != "go" {
		t.Fatalf("json text=%q", resultText(res))
	}
}

func TestFormatMarkdownShape(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: models.FormatMarkdown})
	if err != nil || out == nil {
		t.Fatalf("out=%v err=%v", out, err)
	}
	assertFlatResponse(t, out)
	if !strings.Contains(resultText(res), "Search Results") {
		t.Fatalf("markdown=%q", resultText(res))
	}
}

func TestFormatStructuredOnly(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: models.FormatStructured})
	if err != nil || out == nil || len(res.Content) != 0 {
		t.Fatalf("res=%v out=%v err=%v", res, out, err)
	}
	assertFlatResponse(t, out)
}

func assertFlatResponse(t *testing.T, out *models.SearchResponse) {
	t.Helper()
	object := responseObject(t, out)
	for _, key := range []string{"summary", "query", "search_type", "total_count", "results"} {
		if _, ok := object[key]; !ok {
			t.Errorf("missing top-level %q: %s", key, object)
		}
	}
	for _, key := range []string{"data", "results_md"} {
		if _, ok := object[key]; ok {
			t.Errorf("obsolete key %q remains: %s", key, object)
		}
	}
}

func TestSearchOutputSchemaDeclared(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	entry := listToolEntry(t, tool.Register, "search_web")
	if entry.OutputSchema == nil {
		t.Fatal("no outputSchema declared")
	}
}

func TestErrorResultHasNoStructuredContent(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		return nil, context.DeadlineExceeded
	}}
	res, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: models.FormatJSON})
	if err == nil || res != nil || out != nil {
		t.Fatalf("direct: res=%v out=%v err=%v", res, out, err)
	}
	wire := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "go", "format": "json"})
	if !resultIsError(wire) {
		t.Fatalf("wire result=%q", resultText(wire))
	}
	if raw, ok := wire.StructuredContent.Get(); ok {
		t.Fatalf("error has structuredContent=%s", raw)
	}
}

func TestZeroResultsEmptyArray(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		return nil, nil
	}}
	_, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: models.FormatStructured})
	if err != nil {
		t.Fatal(err)
	}
	object := responseObject(t, out)
	results, ok := object["results"].([]any)
	if !ok || results == nil || len(results) != 0 {
		t.Fatalf("results=%#v, want non-nil empty array", object["results"])
	}
}

func TestWireRemovedFormatRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "go", "format": "hybrid"})
	if !resultIsError(res) || !strings.Contains(resultText(res), "enum") {
		t.Fatalf("hybrid error=%q", resultText(res))
	}
}

func TestMalformedFormatRejected(t *testing.T) {
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	for name, value := range map[string]any{"empty": "", "null": nil, "space": " ", "wrong-type": 1} {
		t.Run(name, func(t *testing.T) {
			res := callOverWire(t, tool.Register, "search_web", map[string]any{"query": "go", "format": value})
			if !resultIsError(res) {
				t.Fatalf("format=%v accepted: %q", value, resultText(res))
			}
		})
	}
}

func TestStructuredEmptyWhenOrchestrated(t *testing.T) {
	t.Setenv("MCP_ORCHESTRATOR_OWNED", "true")
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
	client := newWireClientWithOrchestrator(t, tool.Register)
	res, err := client.CallTool(t.Context(), "search_web", map[string]any{"query": "go", "format": "structured"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Content) != 0 {
		t.Fatalf("orchestrated structured content=%q", resultText(res))
	}
	if raw, ok := res.StructuredContent.Get(); !ok || !strings.Contains(string(raw), `"search_type":"web"`) {
		t.Fatalf("structuredContent=%s present=%v", raw, ok)
	}
	meta, ok := res.Meta.Get()
	if !ok {
		t.Fatal("orchestrator metadata absent")
	}
	if _, ok := meta.Additional[orchestrator.MetaKey]; !ok {
		t.Fatalf("orchestrator signal absent from metadata: %+v", meta.Additional)
	}
}

func TestEveryFormatHandled(t *testing.T) {
	for _, format := range models.FormatValues() {
		t.Run(string(format), func(t *testing.T) {
			tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
			res, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: format})
			if err != nil || res == nil || out == nil {
				t.Fatalf("format=%q res=%v out=%v err=%v", format, res, out, err)
			}
		})
	}
}

func TestNoRenderingInStructuredContent(t *testing.T) {
	for _, format := range models.FormatValues() {
		t.Run(string(format), func(t *testing.T) {
			tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: (&mockEngine{}).WebSearch}
			_, out, err := tool.Handle(context.Background(), nil, Input{Query: "go", Format: format})
			if err != nil {
				t.Fatal(err)
			}
			assertFlatResponse(t, out)
		})
	}
}

func TestRecoveredPanicHasNoStructuredContent(t *testing.T) {
	calls := 0
	tool := &Tool{Engine: &mockEngine{}, Type: "web", SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
		calls++
		if calls == 1 {
			panic("secret panic payload")
		}
		return []models.SearchResult{}, nil
	}}
	client := newWireClient(t, tool.Register)
	res, err := client.CallTool(t.Context(), "search_web", map[string]any{"query": "go", "format": "structured"})
	if err != nil {
		t.Fatal(err)
	}
	if !resultIsError(res) || strings.Contains(resultText(res), "secret panic payload") {
		t.Fatalf("panic result=%q isError=%v", resultText(res), resultIsError(res))
	}
	if raw, ok := res.StructuredContent.Get(); ok {
		t.Fatalf("panic has structuredContent=%s", raw)
	}
	res, err = client.CallTool(t.Context(), "search_web", map[string]any{"query": "go", "format": "structured"})
	if err != nil || resultIsError(res) || calls != 2 {
		t.Fatalf("subsequent call: err=%v isError=%v calls=%d", err, resultIsError(res), calls)
	}
}
