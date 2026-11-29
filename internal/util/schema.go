package util

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SearchInputSchema derives the input schema for a search-tool input type
// and applies the contract the handlers enforce: format is one of hybrid,
// json, or markdown; max_results is 1..50 with a default of 5; query is
// non-empty. The jsonschema struct tag is description-only in
// jsonschema-go, so the constraints are set here, not in tags.
//
// No format default is set: the handler resolves an omitted format from
// DDG_DEFAULT_FORMAT before falling back to json, and a schema default
// would pre-empt that environment variable.
func SearchInputSchema[In any]() (*jsonschema.Schema, error) {
	s, err := jsonschema.For[In](nil)
	if err != nil {
		return nil, fmt.Errorf("derive input schema: %w", err)
	}
	if p := s.Properties["format"]; p != nil {
		p.Enum = []any{"hybrid", "json", "markdown"}
	}
	if p := s.Properties["max_results"]; p != nil {
		one, fifty := 1.0, 50.0
		p.Minimum, p.Maximum = &one, &fifty
		p.Default = json.RawMessage(`5`)
	}
	if p := s.Properties["query"]; p != nil {
		n := 1
		p.MinLength = &n
	}
	return s, nil
}

// FetchURLSchema derives the fetch_url input schema with a non-empty url.
func FetchURLSchema[In any]() (*jsonschema.Schema, error) {
	s, err := jsonschema.For[In](nil)
	if err != nil {
		return nil, fmt.Errorf("derive input schema: %w", err)
	}
	if p := s.Properties["url"]; p != nil {
		n := 1
		p.MinLength = &n
	}
	return s, nil
}

// MustSchema panics on a schema derivation error. Registration-time only:
// a schema that cannot be derived is a programming error, and the SDK's
// AddTool panics on invalid schemas anyway.
func MustSchema(s *jsonschema.Schema, err error) *jsonschema.Schema {
	if err != nil {
		panic(err)
	}
	return s
}

// OpenWorldAnnotations returns the annotations for a read-only tool that
// queries the open internet: it does not modify its environment, and its
// results come from external entities.
func OpenWorldAnnotations() *mcp.ToolAnnotations {
	openWorld := true
	return &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld}
}

// ValidateFetchURL rejects any URL that is not an absolute http or https
// URL with a host, before a request is built.
func ValidateFetchURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("url scheme %q is not supported; use http or https", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("url has no host")
	}
	return nil
}

// JSONTextResult builds a tool result that carries the structured payload
// in both structuredContent (via the returned out value) and a text
// fallback. mcplib's nil-safety layer sets Content to an empty non-nil
// slice before the SDK's own text fallback can fire, so handlers that
// return structured output must set the fallback themselves for
// text-only clients.
func JSONTextResult(out any) (*mcp.CallToolResult, any, error) {
	b, err := json.Marshal(out)
	if err != nil {
		res := &mcp.CallToolResult{}
		res.SetError(fmt.Errorf("failed to serialize response: %w", err))
		return res, nil, nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, out, nil
}
