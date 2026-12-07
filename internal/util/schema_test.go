package util

import (
	"strings"
	"testing"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

func TestSearchInputSchemaContract(t *testing.T) {
	type in struct {
		Query      string        `json:"query" jsonschema:"q"`
		MaxResults int           `json:"max_results,omitempty" jsonschema:"m"`
		Format     models.Format `json:"format,omitempty" jsonschema:"f"`
	}
	s, err := SearchInputSchema[in]()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Resolve(nil); err != nil {
		t.Fatalf("schema does not resolve: %v", err)
	}
	f := s.Properties["format"]
	if len(f.Enum) != 3 {
		t.Fatalf("enum %v", f.Enum)
	}
	m := s.Properties["max_results"]
	if m.Minimum == nil || *m.Minimum != 1 || m.Maximum == nil || *m.Maximum != 50 {
		t.Fatalf("bounds %v %v", m.Minimum, m.Maximum)
	}
	if string(m.Default) != "5" {
		t.Fatalf("default %s", m.Default)
	}
	q := s.Properties["query"]
	if q.MinLength == nil || *q.MinLength != 1 {
		t.Fatalf("minLength %v", q.MinLength)
	}
	if f.Default != nil {
		t.Fatal("format must not carry a schema default; DDG_DEFAULT_FORMAT owns the omitted case")
	}
}

func TestValidateFetchURL(t *testing.T) {
	good := []string{"http://example.com", "https://example.com/a?b=c", " https://example.com "}
	for _, u := range good {
		if err := ValidateFetchURL(u); err != nil {
			t.Errorf("rejected %q: %v", u, err)
		}
	}
	bad := []string{"file:///etc/passwd", "ftp://example.com/x", "notaurl", "gopher://x", "https://", "", "javascript:alert(1)"}
	for _, u := range bad {
		if err := ValidateFetchURL(u); err == nil {
			t.Errorf("accepted %q", u)
		}
	}
}

func TestLibraryJSONResult(t *testing.T) {
	res, err := mcp.JSONResult(map[string]string{"k": "v"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Content) != 1 {
		t.Fatalf("content %v", res.Content)
	}
	text, err := res.Content[0].AsTextContent()
	if err != nil || !strings.Contains(text.Text, `"k"`) {
		t.Fatalf("text fallback=%v err=%v", text, err)
	}
	if _, ok := res.StructuredContent.Get(); !ok {
		t.Fatal("structured content missing")
	}
}

func TestLibraryJSONResultMarshalError(t *testing.T) {
	res, err := mcp.JSONResult(make(chan int))
	if err == nil || res != nil {
		t.Fatalf("res=%v err=%v", res, err)
	}
}
