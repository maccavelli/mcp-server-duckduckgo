package util

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

// SearchInputSchema derives the shared search schema and its typed format enum.
// The format default stays absent so DDG_DEFAULT_FORMAT keeps precedence.
func SearchInputSchema[In any]() (*jsonschema.Schema, error) {
	values := models.FormatValues()
	enum := make([]any, len(values))
	for i, value := range values {
		enum[i] = string(value)
	}
	s, err := jsonschema.For[In](&jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[models.Format](): {Type: "string", Enum: enum},
	}})
	if err != nil {
		return nil, fmt.Errorf("derive input schema: %w", err)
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

// MustSchema panics on a registration-time schema derivation error.
func MustSchema(s *jsonschema.Schema, err error) *jsonschema.Schema {
	if err != nil {
		panic(err)
	}
	return s
}

// OpenWorldAnnotations returns annotations for an external read-only query.
func OpenWorldAnnotations() *protocol.ToolAnnotations {
	openWorld := true
	return &protocol.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld}
}

// ValidateFetchURL rejects non-http(s) URLs and URLs without a host.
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
