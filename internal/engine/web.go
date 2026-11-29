package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/config"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// WebSearch performs a high-concurrency web search by querying DDG and Google.
// It uses the shared runProviders runner and falls back to Bing only if primaries fail.
func (e *SearchEngine) WebSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error) {
	providers := []SearchProvider{
		&simpleProvider{name: "DuckDuckGo", searchFunc: e.ddgWebSearch},
		&simpleProvider{name: "Google", searchFunc: func(c context.Context, q string, m int) ([]models.SearchResult, error) {
			return e.GoogleSearch(c, q, "", m)
		}},
	}

	// We deduplicate based on the URL
	dedupeKey := func(r models.SearchResult) string {
		return r.URL
	}

	results, err := e.runProviders(ctx, query, maxResults, dedupeKey, providers...)
	if err == nil {
		return results, nil
	}

	// Absolute fallback if primary providers fail
	return e.BingWebSearch(ctx, query, maxResults)
}

func (e *SearchEngine) ddgWebSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error) {
	formData := url.Values{}
	formData.Set("q", query)
	formData.Set("b", "")

	req, err := e.newRequest(ctx, http.MethodPost, "https://html.duckduckgo.com/html", strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", "https://html.duckduckgo.com/")

	resp, err := e.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer closeResponseBody(resp.Body)

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, config.MaxBodyBytes))
	if err != nil {
		return nil, err
	}

	// HTTP 202 with a challenge body is the block DuckDuckGo serves to
	// non-browser clients (live probe 2026-11-29, MADR 0013). It takes the
	// same challenge path as a 200 challenge page, not a status error.
	challenge := detectDDGChallenge(bodyBytes)
	if resp.StatusCode == http.StatusAccepted && challenge != "" {
		e.recordCAPTCHA("DuckDuckGo", "html.duckduckgo.com")
		pwBytes, pwErr := e.browserFetch(ctx, "https://html.duckduckgo.com/html?q="+url.QueryEscape(query))
		if pwErr != nil {
			return nil, ErrCAPTCHADetected
		}
		bodyBytes = pwBytes
	} else if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ddg web search failed with status %d", resp.StatusCode)
	} else if challenge != "" {
		e.recordCAPTCHA("DuckDuckGo", "html.duckduckgo.com")

		// Workaround 2: Fallback to Playwright
		pwBytes, pwErr := e.browserFetch(ctx, "https://html.duckduckgo.com/html?q="+url.QueryEscape(query))
		if pwErr == nil {
			bodyBytes = pwBytes
		} else {
			return nil, ErrCAPTCHADetected
		}
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	results := make([]models.SearchResult, 0, maxResults)
	doc.Find(".web-result").Each(func(i int, s *goquery.Selection) {
		if len(results) >= maxResults {
			return
		}
		title := strings.TrimSpace(s.Find(".result__title").Text())
		link, exists := s.Find(".result__a").Attr("href")
		snippet := strings.TrimSpace(s.Find(".result__snippet").Text())

		if title != "" && exists && link != "" && !strings.HasPrefix(link, "https://duckduckgo.com/y.js?") {
			results = append(results, models.SearchResult{
				Title:       title,
				URL:         link,
				Description: truncate(snippet, config.MaxSnippetLength),
				Source:      "DuckDuckGo",
			})
		}
	})
	return results, nil
}
