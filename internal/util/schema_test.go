package util

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSearchInputSchemaContract(t *testing.T) {
	type in struct {
		Query      string `json:"query" jsonschema:"q"`
		MaxResults int    `json:"max_results,omitempty" jsonschema:"m"`
		Format     string `json:"format,omitempty" jsonschema:"f"`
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

func TestJSONTextResult(t *testing.T) {
	out := map[string]string{"k": "v"}
	res, got, err := JSONTextResult(out)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("out value dropped")
	}
	if len(res.Content) != 1 {
		t.Fatalf("content %v", res.Content)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(tc.Text, `"k"`) {
		t.Fatal("text fallback missing payload")
	}
}

func TestJSONTextResultMarshalError(t *testing.T) {
	res, out, err := JSONTextResult(make(chan int))
	if err != nil {
		t.Fatal(err)
	}
	if out != nil || res == nil || !res.IsError {
		t.Fatalf("expected tool error, got res=%+v out=%v", res, out)
	}
}
