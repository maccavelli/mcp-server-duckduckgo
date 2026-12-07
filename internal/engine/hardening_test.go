package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
)

const anomalyBody = `<html><body><div class="anomaly-modal">Please try again</div></body></html>`

// countingCloser counts Close calls so a test can assert every response
// body is closed on every retry attempt. Close is idempotent, as
// http.Response.Body implementations are.
type countingCloser struct {
	io.Reader
	closes *atomic.Int32
	closed atomic.Bool
}

func (c *countingCloser) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		c.closes.Add(1)
	}
	return nil
}

// A 202 with an anomaly-modal body from the HTML endpoint is the block
// DuckDuckGo serves to non-browser clients (live probe 2026-11-29). It
// must classify as a challenge and take the Playwright path, not a
// generic status error.
func TestDDGWebSearch202Challenge(t *testing.T) {
	var pwCalls atomic.Int32
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusAccepted,
			Header:     http.Header{"Content-Type": []string{"text/html"}},
			Body:       io.NopCloser(strings.NewReader(anomalyBody)),
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	e.playwrightFetch = func(ctx context.Context, targetURL string) ([]byte, error) {
		pwCalls.Add(1)
		return []byte(`<div class="web-result"><a class="result__a" href="https://example.com">T</a><div class="result__title">T</div></div>`), nil
	}
	results, err := e.ddgWebSearch(context.Background(), "test", 5)
	if err != nil {
		t.Fatalf("202 challenge not handled: %v", err)
	}
	if pwCalls.Load() == 0 {
		t.Fatal("playwright path not taken for 202 challenge")
	}
	if len(results) != 1 {
		t.Fatalf("results %d", len(results))
	}
	if h := e.store.GetHealth("DuckDuckGo"); h.CaptchaCount == 0 {
		t.Fatal("CAPTCHA not recorded for the 202 challenge")
	}
}

// getVQD must still accept a 202 homepage body that carries a vqd token.
func TestGetVQD202WithToken(t *testing.T) {
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusAccepted,
			Body:       io.NopCloser(strings.NewReader(`vqd='4-123'` + anomalyBody)),
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	vqd, err := e.getVQD(context.Background(), "test")
	if err != nil || vqd != "4-123" {
		t.Fatalf("vqd=%q err=%v; a 202 body with a token is usable", vqd, err)
	}
}

// Every retry attempt must close its response body, including the last.
// Use the test's lifetime, not a two-second deadline shorter than the
// cumulative retry delays (0015 R27).
func TestFetchRetryClosesEveryBody(t *testing.T) {
	var closes atomic.Int32
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Body:       &countingCloser{Reader: strings.NewReader(""), closes: &closes},
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	ctx := t.Context()
	_, err := e.FetchContent(ctx, "https://example.com/x")
	if err == nil {
		t.Fatal("expected an error after exhausted retries")
	}
	if got := closes.Load(); got != 3 {
		t.Fatalf("bodies closed=%d, want 3 (one per attempt)", got)
	}
}

// TestVQDRetryClosesEveryBody uses the test lifetime for the same reason as
// TestFetchRetryClosesEveryBody (0015 R27).
func TestVQDRetryClosesEveryBody(t *testing.T) {
	var closes atomic.Int32
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Body:       &countingCloser{Reader: strings.NewReader(""), closes: &closes},
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	ctx := t.Context()
	_, err := e.getVQD(ctx, "test")
	if err == nil {
		t.Fatal("expected an error after exhausted retries")
	}
	if got := closes.Load(); got != 3 {
		t.Fatalf("bodies closed=%d, want 3 (one per attempt)", got)
	}
}

// Retry-After, when present, is honoured (capped at the context deadline).
func TestFetchHonoursRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		if attempts.Add(1) == 1 {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{"1"}},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader("ok")),
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	start := time.Now()
	res, err := e.FetchContent(context.Background(), "https://example.com/x")
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "ok" {
		t.Fatalf("content %q", res.Content)
	}
	if elapsed := time.Since(start); elapsed < 1*time.Second {
		t.Fatalf("Retry-After: 1 ignored; elapsed %v", elapsed)
	}
}

// fetch_url's engine entry point rejects non-http(s) schemes before any
// request is built.
func TestFetchContentRejectsScheme(t *testing.T) {
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		t.Errorf("request built for invalid scheme: %s", req.URL)
		return nil, errors.New("unreachable")
	})
	e := newTestEngine(t)
	e.Client = client
	for _, u := range []string{"file:///etc/passwd", "ftp://example.com/x", "notaurl"} {
		if _, err := e.FetchContent(context.Background(), u); err == nil {
			t.Fatalf("accepted %q", u)
		}
	}
}

// After a redirect the reported URL is the final one.
func TestFetchContentReportsFinalURL(t *testing.T) {
	var final string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><head><title>T</title></head><body><article><p>text</p></article></body></html>`))
	}))
	defer ts.Close()
	final = ts.URL + "/final"

	e := setupMockEngine(t, ts.Client())
	res, err := e.FetchContent(context.Background(), ts.URL+"/start")
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != final {
		t.Fatalf("URL=%q, want final %q", res.URL, final)
	}
}

// y.js ad hrefs are dropped from DDG web results (ddgs post-extract).
func TestDDGWebSearchFiltersAdLinks(t *testing.T) {
	html := `<div class="web-result"><a class="result__a" href="https://duckduckgo.com/y.js?ad=1">Ad</a><div class="result__title">Ad</div></div>` +
		`<div class="web-result"><a class="result__a" href="https://example.com/real">Real</a><div class="result__title">Real</div></div>`
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(html))}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	results, err := e.ddgWebSearch(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].URL != "https://example.com/real" {
		t.Fatalf("ad link not filtered: %+v", results)
	}
}

// A successful Playwright fetch replaces the body; the stale
// Content-Length of the blocked response must not survive it. The
// observable contract is that the full browser body is extracted.
func TestFetchPlaywrightFullBodyExtracted(t *testing.T) {
	long := strings.Repeat("browser text ", 40)
	client := newMockClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Header: http.Header{
				"Content-Type":   []string{"text/html"},
				"Content-Length": []string{"12"},
			},
			Body: io.NopCloser(strings.NewReader("blocked page")),
		}, nil
	})
	e := newTestEngine(t)
	e.Client = client
	e.playwrightFetch = func(ctx context.Context, targetURL string) ([]byte, error) {
		return []byte(`<html><head><title>T</title></head><body><article><p>` + long + `</p></article></body></html>`), nil
	}
	res, err := e.FetchContent(context.Background(), "https://example.com/x")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Content, "browser text") {
		t.Fatalf("content %q", res.Content)
	}
	if len(res.Content) < len(long)-10 {
		t.Fatalf("body truncated to %d chars, want about %d", len(res.Content), len(long))
	}
}

// The cookie-sync mapping keeps SameSite=None and converts expiry seconds.
func TestPlaywrightCookieMapping(t *testing.T) {
	expiry := float64(time.Now().Add(2 * time.Hour).Unix())
	in := playwrightCookie{
		Name:     "cf_clearance",
		Value:    "v",
		Domain:   ".example.com",
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: "None",
		Expires:  expiry,
	}
	got := mapPlaywrightCookie(in)
	if got.SameSite != http.SameSiteNoneMode {
		t.Fatalf("SameSite=%v, want None", got.SameSite)
	}
	if got.Expires.IsZero() || got.Expires.Unix() != int64(expiry) {
		t.Fatalf("Expires=%v, want unix %v", got.Expires, int64(expiry))
	}

	session := mapPlaywrightCookie(playwrightCookie{Name: "s", Value: "v", SameSite: "Lax", Expires: -1})
	if !session.Expires.IsZero() {
		t.Fatalf("session cookie got expiry %v", session.Expires)
	}
	if session.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite=%v, want Lax", session.SameSite)
	}
	strict := mapPlaywrightCookie(playwrightCookie{Name: "s", Value: "v", SameSite: "Strict"})
	if strict.SameSite != http.SameSiteStrictMode {
		t.Fatalf("SameSite=%v, want Strict", strict.SameSite)
	}
}

// Zero-value responses render without nil-dependent metadata.
func TestToMarkdownNilMetadata(t *testing.T) {
	for _, r := range []models.SearchResponse{
		{Results: []models.SearchResult{{Title: "T", URL: "https://example.com"}}},
		{Results: []models.SearchResult{{Title: "M", URL: "https://example.com", MediaURL: "https://example.com/m"}}},
	} {
		if markdown := r.ToMarkdown(); !strings.Contains(markdown, r.Results[0].Title) {
			t.Fatalf("markdown %q", markdown)
		}
	}
}
