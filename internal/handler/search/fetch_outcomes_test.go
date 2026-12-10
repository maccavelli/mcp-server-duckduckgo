package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/engine"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/store"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/util"
)

const (
	placeholderText = "[No readable content extracted]"
	truncationNote  = "truncated at 15,000 characters"
)

func newHTTPEngine(t *testing.T, client *http.Client) *engine.SearchEngine {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	st.SeedUAPool()
	eng := engine.NewSearchEngine(st)
	eng.Client = client
	return eng
}

func htmlServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	return ts
}

func searchTool(eng Engine, results []models.SearchResult) *Tool {
	return &Tool{
		Engine: eng,
		Type:   searchTypeWeb,
		SearchFunc: func(context.Context, string, int) ([]models.SearchResult, error) {
			return results, nil
		},
	}
}

func marshalResult(t *testing.T, item models.SearchResult) (string, map[string]any) {
	t.Helper()
	body, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(body, &wire); err != nil {
		t.Fatal(err)
	}
	return string(body), wire
}

func TestFetchStatusOK(t *testing.T) {
	ts := htmlServer(t, `<html><head><title>Page</title></head><body><article><p>Readable text</p></article></body></html>`)
	eng := newHTTPEngine(t, ts.Client())
	tool := searchTool(eng, []models.SearchResult{{URL: ts.URL, Title: "Page"}})
	_, response, err := tool.Handle(context.Background(), nil, Input{Query: "golang", FetchContent: true, Format: models.FormatJSON})
	if err != nil || response == nil || len(response.Results) != 1 {
		t.Fatalf("response=%v err=%v", response, err)
	}
	item := response.Results[0]
	if !strings.Contains(item.Content, "Readable text") {
		t.Fatalf("content %q", item.Content)
	}
	if strings.Contains(item.Content, placeholderText) {
		t.Fatalf("placeholder in content %q", item.Content)
	}
	_, wire := marshalResult(t, item)
	if wire["fetch_status"] != "ok" {
		t.Fatalf("fetch_status=%v", wire["fetch_status"])
	}
	if _, ok := wire["fetch_error"]; ok {
		t.Fatalf("fetch_error present: %v", wire["fetch_error"])
	}
}

func TestFetchStatusEmpty(t *testing.T) {
	ts := htmlServer(t, `<html><head><title>MSN</title></head><body><div id="root"></div></body></html>`)
	eng := newHTTPEngine(t, ts.Client())
	fetched, err := eng.FetchContent(context.Background(), ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fetched.Content, placeholderText) || strings.TrimSpace(fetched.Content) != "" {
		t.Fatalf("engine content %q", fetched.Content)
	}
	tool := searchTool(eng, []models.SearchResult{{URL: ts.URL, Title: "MSN"}})
	_, response, err := tool.Handle(context.Background(), nil, Input{Query: "golang", FetchContent: true, Format: models.FormatJSON})
	if err != nil || len(response.Results) != 1 {
		t.Fatalf("response=%v err=%v", response, err)
	}
	item := response.Results[0]
	raw, wire := marshalResult(t, item)
	if item.Content != "" {
		t.Fatalf("content %q", item.Content)
	}
	if _, ok := wire["content"]; ok {
		t.Fatalf("content field present: %s", raw)
	}
	if wire["fetch_status"] != "empty" {
		t.Fatalf("fetch_status=%v body=%s", wire["fetch_status"], raw)
	}
}

func TestFetchStatusTruncated(t *testing.T) {
	page := `<html><head><title>Long</title></head><body><article><p>` + strings.Repeat("abcd ", 4000) + `</p></article></body></html>`
	ts := htmlServer(t, page)
	eng := newHTTPEngine(t, ts.Client())
	tool := searchTool(eng, []models.SearchResult{{URL: ts.URL, Title: "Long"}})
	res, response, err := tool.Handle(context.Background(), nil, Input{Query: "golang", FetchContent: true, Format: models.FormatMarkdown})
	if err != nil || response == nil || len(response.Results) != 1 {
		t.Fatalf("response=%v err=%v", response, err)
	}
	item := response.Results[0]
	if n := len([]rune(item.Content)); n != 15000 {
		t.Fatalf("content runes=%d", n)
	}
	if strings.Contains(item.Content, "truncated") || strings.Contains(item.Content, "[Content truncated") {
		t.Fatalf("inline note in content %q", item.Content[len(item.Content)-80:])
	}
	raw, wire := marshalResult(t, item)
	if wire["fetch_status"] != "truncated" {
		t.Fatalf("fetch_status=%v body=%s", wire["fetch_status"], raw)
	}
	markdown := resultText(res)
	if !strings.Contains(markdown, truncationNote) {
		t.Fatalf("markdown missing note: %q", markdown[len(markdown)-120:])
	}
}

type statusEngine struct {
	mockEngine
	byURL map[string]statusReply
}

type statusReply struct {
	fetched *engine.FetchedContent
	err     error
}

func (e *statusEngine) FetchContent(_ context.Context, rawURL string) (*engine.FetchedContent, error) {
	reply, ok := e.byURL[rawURL]
	if !ok {
		return nil, errors.New("unexpected url " + rawURL)
	}
	return reply.fetched, reply.err
}

func TestFetchStatusError(t *testing.T) {
	long := strings.Repeat("e", 450)
	cases := []struct {
		name string
		err  error
		want string
	}{
		{name: "http", err: errors.New("fetch failed with status 503"), want: "fetch failed with status 503"},
		{name: "timeout", err: context.DeadlineExceeded, want: "deadline exceeded"},
		{name: "captcha", err: engine.ErrCAPTCHADetected, want: "CAPTCHA"},
		{name: "scheme", err: errors.New(`url scheme "file" is not supported; use http or https`), want: "not supported"},
		{name: "long", err: errors.New(long), want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const page = "https://example.com/x"
			eng := &statusEngine{byURL: map[string]statusReply{page: {err: tc.err}}}
			tool := searchTool(eng, []models.SearchResult{{URL: page, Title: "Keep"}})
			_, response, err := tool.Handle(context.Background(), nil, Input{Query: "golang", FetchContent: true, Format: models.FormatJSON})
			if err != nil || response == nil || len(response.Results) != 1 {
				t.Fatalf("response=%v err=%v", response, err)
			}
			item := response.Results[0]
			if item.Title != "Keep" {
				t.Fatalf("title %q", item.Title)
			}
			if item.Content != "" {
				t.Fatalf("content %q", item.Content)
			}
			raw, wire := marshalResult(t, item)
			if _, ok := wire["content"]; ok {
				t.Fatalf("content field present: %s", raw)
			}
			if wire["fetch_status"] != "error" {
				t.Fatalf("fetch_status=%v body=%s", wire["fetch_status"], raw)
			}
			msg, _ := wire["fetch_error"].(string)
			if tc.name == "long" {
				if len([]rune(msg)) != 300 {
					t.Fatalf("fetch_error runes=%d", len([]rune(msg)))
				}
			} else if !strings.Contains(msg, tc.want) {
				t.Fatalf("fetch_error %q", msg)
			}
			if tc.name == "timeout" {
				fetchURL := &FetchURLTool{Engine: eng}
				res, _, ferr := fetchURL.Handle(context.Background(), nil, FetchURLInput{URL: page})
				if ferr == nil || !strings.Contains(ferr.Error(), "deadline exceeded") || res != nil {
					t.Fatalf("fetch_url res=%v err=%v", res, ferr)
				}
			}
		})
	}
}

func TestFetchStatusAbsentWithoutFetch(t *testing.T) {
	eng := &mockEngine{}
	tool := searchTool(eng, []models.SearchResult{{URL: "https://example.com", Title: "Web"}})
	for _, fetch := range []bool{false} {
		_, response, err := tool.Handle(context.Background(), nil, Input{Query: "golang", FetchContent: fetch, Format: models.FormatJSON})
		if err != nil || len(response.Results) != 1 {
			t.Fatalf("fetch=%v response=%v err=%v", fetch, response, err)
		}
		raw, _ := marshalResult(t, response.Results[0])
		if strings.Contains(raw, "fetch_status") || strings.Contains(raw, "fetch_error") {
			t.Fatalf("fetch=%v body=%s", fetch, raw)
		}
	}
	omitted := Input{Query: "golang", Format: models.FormatJSON}
	_, response, err := tool.Handle(context.Background(), nil, omitted)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := marshalResult(t, response.Results[0])
	if strings.Contains(raw, "fetch_status") || strings.Contains(raw, "fetch_error") {
		t.Fatalf("omitted body=%s", raw)
	}
}

func TestSummaryReportsFetchCount(t *testing.T) {
	const okURL = "https://example.com/ok"
	const badURL = "https://example.com/bad"
	eng := &statusEngine{byURL: map[string]statusReply{
		okURL:  {fetched: &engine.FetchedContent{Content: "body text"}},
		badURL: {err: errors.New("fetch failed with status 503")},
	}}
	tool := searchTool(eng, []models.SearchResult{{URL: okURL, Title: "Ok"}, {URL: badURL, Title: "Bad"}})
	_, response, err := tool.Handle(context.Background(), nil, Input{Query: "x", FetchContent: true, Format: models.FormatJSON})
	if err != nil {
		t.Fatal(err)
	}
	const want = "Found 2 web results for 'x'; content fetched for 1 of 2"
	if response.Summary != want {
		t.Fatalf("summary %q", response.Summary)
	}
}

func TestFetchURLEmptyIsError(t *testing.T) {
	ts := htmlServer(t, `<html><head><title>MSN</title></head><body><div id="root"></div></body></html>`)
	tool := &FetchURLTool{Engine: newHTTPEngine(t, ts.Client())}
	res, _, err := tool.Handle(context.Background(), nil, FetchURLInput{URL: ts.URL})
	if err == nil || res != nil || !strings.Contains(err.Error(), "no readable content at "+ts.URL) {
		t.Fatalf("res=%q err=%v", resultText(res), err)
	}
	if strings.Contains(err.Error(), placeholderText) {
		t.Fatalf("placeholder returned as the error: %v", err)
	}
}

func TestSessionIDEchoed(t *testing.T) {
	id := "corr-14"
	tool := searchTool(&mockEngine{}, []models.SearchResult{{URL: "https://example.com", Title: "Web"}})
	_, response, err := tool.Handle(context.Background(), nil, Input{
		UniversalBaseInput: util.UniversalBaseInput{SessionID: &id},
		Query:              "golang",
		Format:             models.FormatJSON,
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"session_id":"corr-14"`) {
		t.Fatalf("body %s", body)
	}
}

func TestSessionIDLogged(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	id := "corr-14"
	tool := searchTool(&mockEngine{}, []models.SearchResult{{URL: "https://example.com", Title: "Web"}})
	_, _, err := tool.Handle(context.Background(), nil, Input{
		UniversalBaseInput: util.UniversalBaseInput{SessionID: &id},
		Query:              "golang",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "corr-14") {
		t.Fatalf("log %q", buf.String())
	}
}

func TestSessionIDAbsent(t *testing.T) {
	tool := searchTool(&mockEngine{}, []models.SearchResult{{URL: "https://example.com", Title: "Web"}})
	empty := ""
	for _, tc := range []struct {
		name  string
		input Input
	}{
		{name: "omitted", input: Input{Query: "golang", Format: models.FormatJSON}},
		{name: "empty", input: Input{UniversalBaseInput: util.UniversalBaseInput{SessionID: &empty}, Query: "golang", Format: models.FormatJSON}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, response, err := tool.Handle(context.Background(), nil, tc.input)
			if err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(body), "session_id") {
				t.Fatalf("body %s", body)
			}
		})
	}
}
