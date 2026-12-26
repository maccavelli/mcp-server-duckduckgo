---
date: 2026-12-26
kind: report
grounded-at: "551cba8"
---

# Self-contained provider engine: drop the browser, honest access, rate limits as data

This report records what was observed. It decides nothing. Every recommendation in it needs a MADR and PLAN before any
code changes, and the proposed records are listed in [Proposed record breakdown](#proposed-record-breakdown).

## Scope and method

The owner asked for this server to be self-contained: no host-installed browser, no driver download, nothing a user must
install for search to work. The owner chose "A: drop the browser". The scope boundary, as accepted by the owner, is:

- In scope: removing the browser path; a schema-driven provider engine; rate limits as data; honest challenge
  handling; providers that allow automated access; one honest User-Agent; standard-library performance.
- Out of scope, and not researched: CAPTCHA solving, challenge bypass, "click the box" automation, browser or TLS
  fingerprint spoofing, and header or User-Agent rotation meant to look like many sources or to pass bot filters. Where
  today's code does any of that, this report lists it as code to remove.
- The design rule for a provider that serves a challenge: detect it, back off, report a clear error, and optionally fail
  over to another provider.

Method:

- Repository claims cite `file:line` at `551cba8` (branch `main`, clean tree).
- External claims cite a URL. Every web source was read on **2026-12-26** unless a different date is given.
- Each section separates **Facts** (read in code or a cited page), **Assumptions** (inferred, not read), and
  **Recommendations** (proposals for a later record).
- No live request was sent to any search provider. Public terms pages, documentation pages and `robots.txt` files were
  read. Local measurements used `go mod graph`, `go list`, `go build` into a scratch directory, and `go tool nm`; none
  wrote this tree.

## 1. Drop the browser

### What leaves (facts)

Production code:

| Item | Where | What it does |
| :--- | :--- | :--- |
| `internal/engine/playwright.go` (whole file, 233 lines) | `:16-25` `ensurePlaywright` calls `playwright.Install()` once per process | downloads the driver and browsers on first challenge |
| | `:112-233` `fetchWithPlaywright` | launches headless Chromium (`:121-127`), sets a rotated UA (`:142`), injects `stealth.JS` from go-rod (`:156-164`), sleeps 5 s to "Wait for any dynamically injected Turnstile/Cloudflare challenges to resolve" (`:192-197`) |
| | `:204-230` | copies the browser's cookies, including clearance cookies, into the BuntDB jar "to bypass the challenge" for later plain-HTTP requests |
| | `:63-106` `playwrightCookie`, `mapPlaywrightCookie` | cookie mapping for that sync |
| `SearchEngine.playwrightFetch` seam | `internal/engine/client.go:35-37` | test seam for the browser |
| `browserFetch` | `internal/engine/client.go:47-53` | dispatches to the seam or the browser |
| Web fallback | `internal/engine/web.go:66-89` | on a DuckDuckGo challenge (HTTP 202 or 200), re-fetches the query in the browser |
| Fetch fallback | `internal/engine/fetch.go:131-150` | on **any** 403, or a body matching `detectDDGChallenge`, re-fetches the page in the browser and rewrites status to 200 |
| UA rotation | `internal/store/useragent.go:14-200` (whole file) | a pool of 22 browser UA strings (`:36-70`), rotated per host every hour (`:27-28`, `:102-159`), with a blacklist of UAs that were served a challenge (`:161-175`) |
| UA use per request | `internal/engine/client.go:97-108` | every request through `newRequest` takes a rotated browser UA per host |
| UA blacklisting on challenge | `internal/engine/client.go:40-45`, `internal/store/health.go:48-62` | `recordCAPTCHA` blacklists the UA "so the next request rotates away from that fingerprint" |
| Pool seeding | `cmd/mcp-server-duckduckgo/serve.go:116` | `SeedUAPool()` at start-up |
| Store package doc | `internal/store/store.go:1-3`, `:27-28` | names "User-Agent rotation" as a store purpose |

Tests that pin the removed behaviour:

| Test | Where | Pins |
| :--- | :--- | :--- |
| `TestDDGWebSearch202Challenge` | `internal/engine/hardening_test.go:39-68` | the browser path is taken on a 202 challenge (`:59-61`) |
| `TestFetchPlaywrightFullBodyExtracted` | `internal/engine/hardening_test.go:223` | a browser body replaces the 403 body |
| `TestPlaywrightCookieMapping` | `internal/engine/hardening_test.go:253` | maps a `cf_clearance` cookie (`:256`) |
| `TestPlaywrightNilChecks` | `internal/engine/playwright_test.go:7` | helper nil checks |
| `TestUserAgentRotation` | `internal/store/useragent_test.go:7` | rotation and blacklist |
| `TestRecordCAPTCHABlacklistsChallengedUA`, `TestRecordCAPTCHAEmptyUA` | `internal/store/health_captcha_test.go:10`, `:37` | UA blacklist on challenge |
| `TestNewRequest` | `internal/engine/client_test.go:36-49` | asserts the UA is non-empty and **not** a Go identifier (`:46-48`), i.e. that it looks like a browser |
| Callers of `SeedUAPool` | `internal/engine/client_test.go:22`, `internal/engine/fetch_test.go:56`, `internal/handler/search/fetch_outcomes_test.go:32` | set-up only |

Docs that describe the removed behaviour:

- `docs/architecture.md:35` (store holds "user-agent rotation") and `:74-75` ("A 403 or a challenge page tries Playwright").
- `docs/guides/configuration.md:23` (same store description) and `:38-44` (the Page fetch section on `playwright.Install`).
- `docs/guides/developing.md:14` ("the Playwright fallback").
- `docs/guides/mcp-tools.md:175` and the `fetch_url` description at `internal/handler/search/tools.go:197` ("cookie persistence, UA rotation, and
  CAPTCHA detection").
- `docs/README.md:13-14` and `:64` index `0004-MADR-move-playwright-to-maintained-module.md`. That record is history and stays; a later record supersedes it.

### Dependencies that leave (facts)

`go.mod` direct requirements `github.com/go-rod/stealth v0.4.9` (`go.mod:7`) and `github.com/mxschmitt/playwright-go v0.6401.0` (`go.mod:13`).

Method: a scratch Python script built the package import graph with `go list -deps -test -json ./...` and compared the modules reachable from
this module's packages with and without the two browser module trees. Result: 50 modules are compiled today (tests included); **39 after
removal**. The 11 that leave the build:

| Module | Pulled in by | `go.mod` line |
| :--- | :--- | :--- |
| `github.com/mxschmitt/playwright-go` | direct | `:13` |
| `github.com/go-rod/stealth` | direct | `:7` |
| `github.com/go-rod/rod` | go-rod/stealth | `:27` |
| `github.com/ysmood/fetchup`, `goob`, `got`, `gson`, `leakless` | go-rod/rod | `:51-55` |
| `github.com/deckarep/golang-set/v2` | playwright-go | `:25` |
| `github.com/go-stack/stack` | playwright-go | `:28` |
| `go.mongodb.org/mongo-driver` | playwright-go | `:56` |

`go mod graph` also shows five graph-only nodes reachable only through the browser modules (`coder/websocket`, `h2non/filetype`,
`orisano/pixelmatch`, and the two roots). 31 of 147 `go.sum` lines name these modules. `go mod tidy` in the removal change drops them.

Binary: a `-trimpath` build of `./cmd/mcp-server-duckduckgo` at `551cba8` is 24,904,162 bytes. `go tool nm -size` attributes about
593 KB of symbols to these modules (mongo-driver 235 KB, playwright-go 176 KB, go-rod 154 KB, the rest under 20 KB each). That is an
estimate by symbol prefix, not a measured rebuild; the PLAN should measure the rebuilt binary.

### Runtime downloads that leave (facts)

- `playwright.Install()` is called with no options (`internal/engine/playwright.go:21`). In playwright-go v0.6401.0, `RunOptions.Browsers`
  is documented "if not set and SkipInstallBrowsers is false, will download all browsers (chromium, firefox, webkit)" (module source,
  `run.go:379-381`; `Install` at `run.go:395`). Only Chromium is ever launched (`playwright.go:121`).
- On the owner's macOS host the caches measured 1.1 GB in `~/Library/Caches/ms-playwright` (Chromium, Chromium headless shell, Firefox,
  WebKit, ffmpeg) and 380 MB in `~/Library/Caches/ms-playwright-go` (three driver versions accumulated across upgrades).
- The download happens on the **first challenge**, inside a user's tool call, not at install time (`docs/guides/configuration.md:42-44`).

### What a user sees afterwards (recommendation)

- `search_web` with DuckDuckGo challenged: the engine records the challenge, sets a backoff for DuckDuckGo, and goes on to the next provider
  in the chain. If no provider answers, the tool returns an `isError` result that names each provider and why it did not answer, with the
  time DuckDuckGo may be tried again (shape in [section 4](#4-honest-challenge-handling)). No browser starts and nothing is downloaded.
- `fetch_url` on a 403 or a challenge page: an `isError` result such as `fetch_url: https://example.org/a returned HTTP 403 (the site
  refused automated access); no content`. Today the same outcome, an error naming status 403, already results when the browser fails
  (`fetch.go:148`, then `fetch failed with status 403` at `:164-166`); only the wording changes.
- Behaviour that is lost: pages that only a JavaScript browser could render, and pages behind a bot challenge. That loss is the owner's
  chosen trade.

### Findings outside the removal itself (facts)

- `detectDDGChallenge` (`internal/engine/captcha.go:35-44`) is applied to **every** page `fetch_url` reads (`fetch.go:137`). Its marker
  `"Please try again"` (`captcha.go:37`) is ordinary English text, so any page containing it is misclassified as a DuckDuckGo challenge and
  today triggers the browser.
- Every 403 from any site also triggers the browser (`fetch.go:139`), though a 403 is often a plain refusal, not a challenge.
- `getVQD` retries after a **403** with backoff (`internal/engine/client.go:145-156`). A 403 is a refusal; retrying it is not honest backoff.

## 2. A schema-driven provider engine built on the existing generator

### The generator today (facts)

- This repository has no `//go:generate` directive and no generator; tool schemas are reflected with `github.com/google/jsonschema-go`
  and patched by hand (`internal/util/schema.go:17-52`). `git grep` for `go:generate` and `schemagen` in code and the Makefile finds nothing.
- The accepted `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` decides that every tool's input schema
  will be generated by the fleet's shared, standard-library-only generator, go-schemagen, decided in go-schemagen's
  `0001-MADR-shared-go-stdlib-schema-generator.md` (rows G1, O1, X5 of 0020). 0020 has no PLAN yet, and news still calls Google
  (`internal/engine/news.go:35-40`).
- go-schemagen's own README says it "holds the module itself, its gates and CI, and no engine code yet"; its log ends at phase P1
  (`5f91c74`) and it has **no tags**. Its generator is JSON Schema draft 2020-12 in, Go types plus `Validate` out, through `go generate`.
- go-schemagen's default tool profile refuses `minimum`, `maximum`, `default`, `pattern` and `x-*` (0020, "Schema-driven tool inputs").
  A provider schema needs numeric bounds (rates, TTLs) and regular expressions (VQD extraction), so it needs a **wider named profile** in
  go-schemagen, or those bounds must be checked in hand-written code.

### Proposed shape (recommendation)

Two layers, both driven by files:

1. `internal/provider/schema/provider.schema.json`: a draft 2020-12 schema of the *provider description format*. go-schemagen generates
   `ProviderSpec` Go types and `Validate()` from it.
2. `internal/provider/specs/<provider>.json`: one data file per provider, embedded with `//go:embed`, decoded into `ProviderSpec` and
   validated at start-up and in a test. A generator step (go-schemagen, or a small stdlib `go generate` main if go-schemagen will not
   emit data tables) may also emit a per-provider conformance test ([Creative ideas](#creative-ideas-within-scope)).

One generic engine executes a spec: build the request from `endpoints[].params`, obtain tokens per `tokens`, send through the shared client
with the honest headers, check `challenge`, parse with `response`, map to `models.SearchResult`, and account the call against `limits`.

The provider description format holds:

| Block | Fields | Notes |
| :--- | :--- | :--- |
| `id`, `display_name`, `kind` | `kind`: `api`, `html`, `json`, `rss` | `display_name` feeds `SearchResult.Source` and health keys |
| `terms` | `url`, `read_on`, `automated_access`: `allowed`, `keyed`, `unclear`, `not_permitted`; `robots_paths`; `result_storage`: `transient`, `ttl`, `indefinite`, `unknown` | data the engine and the docs both read |
| `auth` | `type`: `none`, `header`, `query`; `name`; `env` | the env name follows the org rule `<SERVICE>_<PURPOSE>_{SECRET\|TOKEN\|PASSWORD\|KEY}`, e.g. `BRAVE_SEARCH_KEY`; never logged |
| `endpoints[]` | `id`, `tool` (`web`, `news`, `images`, `videos`, `books`), `method`, `url`, `params[]` (`name`, `from`: `query`, `const`, `token`, `max_results`, `freshness`), `accept`, `token` | |
| `tokens` | `vqd`: `source` request, `extract[]` regular expressions, `scope`: `per_query`, `ttl`, `invalidate_on[]` | the normal token flow only |
| `cookies` | `jar`: `none` or `provider`; `expected[]` names | only cookies set by normal responses |
| `response` | `format`; `expect_content_type`; JSON paths or CSS selectors per output field; `drop_if[]` | |
| `challenge` | `json_endpoint_serving_html`: bool; `markers[]`; `statuses[]` | detection only |
| `limits` | `published`: `{rate, per, burst, per_day, source_url, read_on}` or `"not_published"`; `default`: `{rate, per, burst, max_concurrency}`; `honour[]`: `retry_after`, `ratelimit`, `x_ratelimit` | see section 3 |
| `cache` | `result_ttl` (bounded by `terms.result_storage`) | |

### Example: DuckDuckGo mapped to today's code (recommendation)

The values below are today's code, transcribed; they are not new behaviour. `Referer` is deliberately absent (see section 6).

```json
{
  "id": "duckduckgo",
  "display_name": "DuckDuckGo",
  "kind": "html",
  "terms": {
    "url": "https://duckduckgo.com/terms",
    "read_on": "2026-12-26",
    "automated_access": "unclear",
    "robots_paths": {"html.duckduckgo.com": "allow /", "duckduckgo.com": "disallow /*? except /?*"},
    "result_storage": "unknown"
  },
  "auth": {"type": "none"},
  "tokens": {
    "vqd": {
      "source": {"method": "GET", "url": "https://duckduckgo.com/", "params": [{"name": "q", "from": "query"}]},
      "extract": ["vqd='([^']+)'", "vqd=\"([^\"]+)\"", "vqd=([^&]+)", "vqd_[a-zA-Z0-9]+=[\"']?([^\"'&\\s]+)", "nrj\\('/d\\.js\\?[^']*vqd=([^&']+)"],
      "scope": "per_query",
      "ttl": "5m",
      "invalidate_on": ["json_endpoint_serving_html", "status_403"]
    }
  },
  "cookies": {"jar": "none", "expected": []},
  "challenge": {
    "json_endpoint_serving_html": true,
    "markers": ["anomaly-modal", "cf-turnstile", "challenges.cloudflare.com"],
    "statuses": [202, 403, 429]
  },
  "limits": {
    "published": "not_published",
    "default": {"rate": 1, "per": "2s", "burst": 1, "max_concurrency": 1},
    "honour": ["retry_after", "ratelimit"]
  },
  "cache": {"result_ttl": "10m"},
  "endpoints": [
    {
      "id": "web",
      "tool": "web",
      "method": "POST",
      "url": "https://html.duckduckgo.com/html",
      "params": [{"name": "q", "from": "query"}, {"name": "b", "from": "const", "value": ""}],
      "accept": "text/html",
      "response": {
        "format": "html",
        "item": ".web-result",
        "fields": {"title": ".result__title", "url": ".result__a@href", "description": ".result__snippet"},
        "drop_if": [{"field": "url", "prefix": "https://duckduckgo.com/y.js?"}]
      }
    },
    {
      "id": "images",
      "tool": "images",
      "method": "GET",
      "url": "https://duckduckgo.com/i.js",
      "token": "vqd",
      "params": [{"name": "q", "from": "query"}, {"name": "vqd", "from": "token"}, {"name": "o", "from": "const", "value": "json"},
                 {"name": "l", "from": "const", "value": "us-en"}, {"name": "p", "from": "const", "value": "1"}],
      "accept": "application/json",
      "response": {"format": "json", "items": "results",
                   "fields": {"title": "title", "url": "url", "image_url": "image", "thumbnail": "thumbnail", "source": "source"}}
    },
    {
      "id": "news",
      "tool": "news",
      "method": "GET",
      "url": "https://duckduckgo.com/news.js",
      "token": "vqd",
      "params": [{"name": "q", "from": "query"}, {"name": "vqd", "from": "token"}, {"name": "l", "from": "const", "value": "us-en"},
                 {"name": "o", "from": "const", "value": "json"}, {"name": "p", "from": "const", "value": "-1"},
                 {"name": "noamp", "from": "const", "value": "1"}, {"name": "df", "from": "freshness", "optional": true}],
      "accept": "application/json",
      "response": {"format": "json", "items": "results",
                   "fields": {"title": "title", "url": "url", "description": "excerpt|strip_html", "source": "source",
                              "date": "date|unix_or_string", "image_url": "image"}}
    }
  ]
}
```

Mapping to today's code:

| Spec value | Today |
| :--- | :--- |
| web request, form `q` and `b` | `internal/engine/web.go:43-52` |
| web selectors and ad filter | `internal/engine/web.go:97-112` |
| VQD source and patterns | `internal/engine/client.go:22-28`, `:133-141`, `:184-192` |
| VQD TTL 5 minutes, per-query key | `internal/store/vqd.go:16`, `:21-23` |
| images parameters and fields | `internal/engine/image.go:38`, `:60-86` |
| news parameters and fields, freshness `df` | `internal/engine/news.go:64-74`, `:96-136`, `:139-195` |
| JSON endpoint serving HTML is a challenge | `internal/engine/captcha.go:29-32`; used at `image.go:51`, `news.go:87`, `video.go:51` |
| challenge markers | `internal/engine/captcha.go:37`, `:40` (the `"Please try again"` marker is left out; see section 1) |
| `limits.default` | none today; the only spacing is the 500 ms stagger (`internal/engine/runner.go:13-17`) |
| `cache.result_ttl` | none today (0020, "What news search does now") |

Assumptions: the `p`, `l` and `noamp` parameters and the VQD patterns are what today's code sends and reads; they are not documented by
DuckDuckGo. The 10-minute `result_ttl` and the 1-request-per-2-seconds default are conservative placeholders for the owner to rule on, not
DuckDuckGo figures.

## 3. Rate limits as data, honoured at runtime

### Published limits and terms (facts)

| Provider | Published limit | Source |
| :--- | :--- | :--- |
| DuckDuckGo search (html, i.js, news.js, v.js) | **not published** | none found; the terms (updated 2025-01-07) and acceptable-use pages state no limit: <https://duckduckgo.com/terms>, <https://duckduckgo.com/acceptable-use> |
| DuckDuckGo Instant Answer API | **not published** | the API page renders no text to a fetch; SearXNG's engine notes the API "is no longer documented": <https://docs.searxng.org/_modules/searx/engines/duckduckgo_definitions.html> |
| Bing web and image HTML | **not published**; the official Bing Search APIs were retired 2025-08-11 | <https://learn.microsoft.com/en-us/lifecycle/announcements/bing-search-api-retirement> |
| Bing News RSS (0020) | **not published** | 0020 "What Bing News RSS is" |
| Google web HTML | **not published** | <https://policies.google.com/terms> |
| Open Library | 1 request/s unidentified; 3 requests/s with a `User-Agent` and contact email | <https://openlibrary.org/developers/api> |
| Brave Search API | Search plan 50 requests/s; Answers 2/s | <https://api-dashboard.search.brave.com/documentation/pricing> |
| Mojeek Web Search API | Startup 5 queries/s and 100,000/day; Business 10/s and 400,000/day | <https://www.mojeek.com/services/search/web-search-api/> |
| Google Custom Search JSON API | 100 free queries/day; then $5 per 1,000 up to 10,000/day; closed to new customers; ends 2027-01-01 | <https://developers.google.com/custom-search/v1/overview> |
| Kagi Search API | **not published** for standard accounts ("For a higher limit please reach out to support") | <https://kagi.com/api/pricing> |
| Tavily | 100 requests/min free; 1,000/min paid; 1,500/min Growth and Scale | <https://docs.tavily.com/documentation/rate-limits> |
| Exa | `/search` 10 QPS free, 25 Developer, 50 Growth, per team | <https://exa.ai/docs/reference/rate-limits> |
| Marginalia | **not published**; the shared `public` key "often hits a rate limit"; the old API returned 503 at the limit | <https://about.marginalia-search.com/article/api> (updated 2025-12-08) |
| SearXNG (self-hosted) | set by the instance operator; the limiter is off unless `server.limiter: true` | <https://docs.searxng.org/admin/searx.limiter.html> |

`robots.txt`, read 2026-12-26 (facts):

- `https://duckduckgo.com/robots.txt`, group `*`: `Disallow: /lite`, `Disallow: /html`, `Disallow: /*?`, `Allow: /?*`. Under RFC 9309
  longest-match (§2.2.2, equal length favours allow), `/?q=…` is allowed, and **`/i.js?…`, `/news.js?…` and `/v.js?…` are disallowed** by
  `Disallow: /*?`, since `Allow: /?*` matches only the root path.
- `https://html.duckduckgo.com/robots.txt`: `User-agent: *` with `Allow: /` and a comment that all paths are crawlable so their noindex
  tags are respected.
- `https://www.google.com/robots.txt`: `Disallow: /search` (only `tbm=map` is re-allowed). Google's terms forbid "using automated means to
  access content from any of our services in violation of the machine-readable instructions" (effective 2026-07-30).
- `https://www.bing.com/robots.txt`: `Disallow: /search` and `Disallow: /images/search?`; `/news/search` is not disallowed.

Assumption: `robots.txt` addresses crawlers. Whether an on-demand MCP search tool acting for one user is a crawler is not settled by any
page read here. The report records the rules as data; the owner rules on how the engine treats them.

### Response signals (facts)

- **429**: RFC 6585 §4 defines it and says the response "MAY include a Retry-After header"; a 429 "MUST NOT be stored by a cache"
  (<https://datatracker.ietf.org/doc/html/rfc6585>).
- **Retry-After**: RFC 9110 §10.2.3, `Retry-After = HTTP-date / delay-seconds`; with 503 it says how long the service is expected to be
  unavailable (<https://www.rfc-editor.org/rfc/rfc9110.html#name-retry-after>). §15.6.4: a 503 server "MAY send a Retry-After header field".
- **RateLimit fields**: draft-ietf-httpapi-ratelimit-headers-12, published 2026-11-20, expires 2027-05-24, intended Standards Track, still an
  Internet-Draft (<https://www.ietf.org/ietf-ftp/internet-drafts/draft-ietf-httpapi-ratelimit-headers-12.html>). It defines two Structured
  Fields lists: `RateLimit-Policy` (parameters `q` quota, `qu` unit, `w` window seconds, `pk` partition key) and `RateLimit` (`a` available,
  `w`, `pk`, `c` cost). Example: `RateLimit: "fixedwindow";a=99;w=50` with `RateLimit-Policy: "fixedwindow";q=100;w=60`. When both
  `Retry-After` and these fields are present, `Retry-After` takes precedence.
- **Vendor headers in use**: Brave sends `X-RateLimit-Limit`, `X-RateLimit-Policy` (for example `50;w=1, 0;w=2592000`),
  `X-RateLimit-Remaining` and `X-RateLimit-Reset`, and a 429 with `RATE_LIMITED` or `QUOTA_LIMITED`
  (<https://api-dashboard.search.brave.com/documentation/guides/rate-limiting>). Tavily and Exa document 429 with `Retry-After`.
- **Today's code**: `retryDelay` reads only the delay-seconds form (`internal/engine/http_helpers.go:33-36`); an HTTP-date `Retry-After` is
  ignored and the local backoff is used. It caps the wait at the request deadline (`:38-42`), so a long `Retry-After` becomes a retry inside
  the same call instead of a stored backoff. No RateLimit or `X-RateLimit-*` field is read anywhere (`git grep` finds none).

### Adaptive concurrency and circuit breaking (recommendation)

- **Token bucket per provider.** `golang.org/x/time/rate` (BSD-3-Clause, v0.16.0 of 2026-08-19, <https://pkg.go.dev/golang.org/x/time/rate>)
  is already compiled into this binary through go-sdk (`go mod why -m golang.org/x/time` shows `internal/handler/media` → go-mcp-lib →
  go-sdk → `x/time/rate`) and listed as indirect (`go.mod:62`). Importing it directly is still a dependency change under `CLAUDE.md` and
  needs a MADR naming it. The stdlib alternative is a mutex, a token count and `time.Now`, about 40 lines, with an injectable clock.
- **AIMD on concurrency.** Per provider, a concurrency window starts at 1 and grows by one after N consecutive successes, up to
  `limits.default.max_concurrency` and never above the published rate. A 429, a 503 or a challenge halves it (minimum 1) and sets a backoff.
  The engine only ever adapts **downward from** the published or default ceiling; it never probes above it.
- **Circuit breaker per provider.** Closed; open after K consecutive failures or on any challenge; open lasts the backoff (the escalating
  5 minutes to 1 hour that 0020 row B21 already decided for bing.com); then half-open, where the next **real user call** is the probe
  (no synthetic traffic). This subsumes today's health filter (`internal/store/health.go:11-20`, `:81-84`; `internal/engine/runner.go:32-47`),
  which skips a provider after three failures for one hour and counts an empty result as a failure (`runner.go:49-55`).
- **Retry policy.** Retry only transport errors and 503 within the call budget. Never retry 403, 429 or a challenge inside the call: store
  the backoff and fail over.

### What is stored in BuntDB (facts, then recommendation)

Today (`internal/store/`): `vqd:<base64(query)>` for 5 minutes (`vqd.go:11-23`); `cookie:[@]<domain>:<name>` capped at 24 hours
(`cookies.go:15-21`, `:74-82`); `ua:pool`, `ua:current:<host>`, `ua:blacklist:<hash>` (`useragent.go:14-32`); `health:<provider>` for one
hour (`health.go:11-20`). The file is `scraping.db` under the user cache directory (`store.go:18-20`; `serve.go:96-106`), and one cookie jar
serves every host, including arbitrary `fetch_url` targets (`client.go:58`, `:77`).

Proposed key scheme:

| Key | Value | TTL | Notes |
| :--- | :--- | :--- | :--- |
| `vqd:<provider>:<b64(normalized query)>` | token, fetched-at | 5 min (today's value; DuckDuckGo publishes none) | deleted on `invalidate_on` |
| `cookie:<provider>:[@]<domain>:<name>` | cookie set by a normal response | `min(Expires, 24 h)` | per-provider jar, opt-in per spec; `fetch_url` uses no persistent jar |
| `limit:<provider>` | `{rate, burst, concurrency, source: published\|default\|adaptive, updated}` | 24 h | adaptive state only; published values come from the spec |
| `backoff:<provider>` | until-timestamp, reason, last status | until − now, capped at 1 h | set from `Retry-After` (both forms), RateLimit `w`, or the escalation step |
| `breaker:<provider>` | `{state, consecutive_failures, opened_at, step}` | 1 h | replaces today's `health:` failure counter as the gate |
| `health:<provider>` | EWMA success rate, EWMA latency, challenge count | 24 h | the key is kept but repurposed for scoring only ([Creative ideas](#creative-ideas-within-scope)) |
| `cache:<tool>:<b64(normalized key)>` | normalized results, provider, fetched-at | `min(spec.cache.result_ttl, terms limit)` | never for a provider whose terms allow only transient storage |
| `robots:<host>` | parsed rules, fetched-at, state | 24 h (RFC 9309 §2.4) | for `fetch_url` |
| `session:<session_id>` | URLs already returned in this session | 1 h | optional de-duplication across calls |

Removed: `ua:*` keys. A one-time delete on open, or simply letting the 1-hour and 7-day TTLs lapse (`useragent.go:24-31`), clears them.
Clearance cookies written by the browser sync expire within 24 hours of the last sync (`cookies.go:187-193`).

## 4. Honest challenge handling

### Detection (facts)

- `isJSONEndpointServingHTML` (`internal/engine/captcha.go:29-32`): HTML from a JSON endpoint. Broad and reliable for i.js, news.js and v.js.
- `detectDDGChallenge` (`captcha.go:35-44`): `anomaly-modal` or `Please try again` → `ddg_anomaly_modal`; `cf-turnstile` or
  `challenges.cloudflare.com` → `cloudflare_turnstile`. The 202-with-challenge case is handled at `web.go:66-76`.
- `detectGoogleChallenge` (`captcha.go:47-54`) and `detectBingChallenge` (`captcha.go:57-64`) for the Google and Bing HTML paths.

### Backoff and failover (recommendation)

- On a challenge: record it against the provider (no UA blacklist), open the breaker with the escalating step, and fail over. Drop the
  `"Please try again"` marker and run provider markers only on that provider's responses, not on `fetch_url` pages.
- Failover order comes from the chain in [section 5](#5-providers-that-allow-automated-access), filtered by configuration (a keyed provider
  with no key is `not_configured`, never tried) and by breaker state.
- Keep 0020's rule that a caller cancel ends the call and records no health (row B18).

### MCP error shape (recommendation)

go-mcp-lib v0.2.1 turns a handler error into an `isError` result reading "tool handler failed" (`mcp/tools.go:129-140` in the module), and
a handler may instead return its own `isError` result whose `structuredContent` "is not validated" (FA27, `mcp/tools.go:65-66`).
`protocol.CallToolResult` carries `IsError` and `StructuredContent` (`protocol/owned.go:173-180`). A clear shape:

```json
{
  "isError": true,
  "content": [{"type": "text", "text": "search_web: no provider answered. duckduckgo: challenge page served (HTTP 202); not retried before 2026-12-26T12:05:00Z. brave: not configured (set BRAVE_SEARCH_KEY). searxng: not configured."}],
  "structuredContent": {
    "error": {
      "code": "providers_unavailable",
      "tool": "search_web",
      "providers": [
        {"name": "duckduckgo", "status": "challenged", "http_status": 202, "retry_after": "2026-12-26T12:05:00Z"},
        {"name": "brave", "status": "not_configured"},
        {"name": "searxng", "status": "not_configured"}
      ]
    }
  }
}
```

Status vocabulary: `challenged`, `rate_limited`, `backing_off`, `circuit_open`, `unavailable`, `timeout`, `format_changed`,
`not_configured`. A partial success (one provider answered) returns results as today; carrying a per-provider notice there changes the shared
`SearchResponse` output schema (`internal/models/models.go:70-79`) and needs its own record row.

## 5. Providers that allow automated access

### Comparison (facts)

| Provider | Access model | Auth | Published limits | Pricing | Terms on automated use | Result quality notes |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Brave Search API | official REST API at `api.search.brave.com/res/v1/…`; web, news, images, videos | `X-Subscription-Token` header; card required | 50 req/s (Search) | $5 per 1,000 requests; $5 monthly credit | API is the sanctioned route; terms (updated 2026-09-01) bar storing or caching results "other than transient storage" (§3(b)(i)), using results to train or benchmark AI (§3(b)(xiii)), and bypassing rate limits (§3(b)(v)) | independent index |
| Mojeek Web Search API | official REST API | key (method not on the pricing page; docs site returned HTTP 500 on 2026-12-26) | 5/s and 100k/day; 10/s and 400k/day | £2 or £3 per 1,000 | commercial use permitted under its ToS; no attribution required; Startup results cacheable one hour, Business storage rights | independent crawler; up to 10 or 40 results per request |
| SearXNG (self-hosted) | user-run metasearch with `/search?format=json` | none, or the operator's | operator-set | free software, AGPL-3.0-or-later | JSON must be enabled in `settings.yml` or the request gets 403; SearXNG itself queries upstream engines, whose terms still apply to the instance | quality is that of the upstream engines enabled; requires the user to run a server, so it conflicts with "self-contained" and is opt-in only |
| Bing Web Search API | **retired 2025-08-11**; existing instances decommissioned; no new sign-up | n/a | n/a | n/a | Microsoft points to "Grounding with Bing Search" in Azure AI Agents, which lets agents "incorporate real-time public web data when generating responses with an LLM" | not available |
| Google Custom Search JSON API | official, **closed to new customers**; ends **2027-01-01** | key + engine id | 100/day free; up to 10k/day | $5 per 1,000 | not adoptable: six days of life left at the time of writing | n/a |
| Kagi Search API | official, pay per use | `Authorization` header with a bot token (help portal, via search snippet; not re-read) | not published | $12 per 1,000 requests | none stated on the pricing page | Kagi index plus sources |
| Tavily | AI search API | key | 100–1,500 req/min by plan | 1,000 free credits/month; $0.008 per credit PAYG; basic search 1 credit, advanced 2 | 429 with `Retry-After` | returns LLM-oriented snippets and optional extracted content |
| Exa | AI search API | key | 10/25/50 QPS by plan | `lite` $4, `auto` $7, `deep` $12 per 1,000; $10 monthly free credit | 429 with `Retry-After` | neural index; content extraction priced separately |
| DuckDuckGo Instant Answer API | keyless JSON at `api.duckduckgo.com` | none | not published | free | no current documentation; terms link at `duckduckgo.com/api` renders no text to a fetch | returns `Abstract`, `Answer`, `Definition`, `Infobox`, `RelatedTopics`, `Results` (official links); **not** a web results list |
| Marginalia | official API at `api2.marginalia-search.com` | `API-Key` header; `public` key for development | not published; `public` key often limited | free non-commercial key by email (CC-BY-NC-SA 4.0); metered commercial key | non-commercial licence on free keys | small, independent, text-heavy web; niche results |
| DuckDuckGo search (today's provider) | no published API for results | none | not published | free | terms (2025-01-07) and acceptable-use policy contain no explicit scraping clause; the AUP forbids "interfere with or disrupt the integrity or performance of the services" and unauthorized access; Duck.ai's separate terms bar automated querying (Duck.ai only; read in a search snippet, page not re-read); `robots.txt` disallows `/html` on `duckduckgo.com` and every path with a query except the root | today's primary for web, images, news, videos |

Sources: Brave pricing <https://api-dashboard.search.brave.com/documentation/pricing>, terms
<https://api-dashboard.search.brave.com/documentation/resources/terms-of-service>; Mojeek <https://www.mojeek.com/services/search/web-search-api/>;
SearXNG <https://docs.searxng.org/dev/search_api.html>, <https://docs.searxng.org/admin/searx.limiter.html>, licence header in
<https://docs.searxng.org/_modules/searx/limiter.html>; Brave endpoint and header
<https://api-dashboard.search.brave.com/documentation/services/web-search>; Bing
<https://learn.microsoft.com/en-us/lifecycle/announcements/bing-search-api-retirement>; Google <https://developers.google.com/custom-search/v1/overview>;
Kagi <https://kagi.com/api/pricing>, <https://help.kagi.com/kagi/api/search.html>; Tavily <https://docs.tavily.com/documentation/api-credits>,
<https://docs.tavily.com/documentation/rate-limits>; Exa <https://exa.ai/docs/reference/pricing>, <https://exa.ai/docs/reference/rate-limits>;
Instant Answer API <https://docs.searxng.org/_modules/searx/engines/duckduckgo_definitions.html>; Marginalia
<https://about.marginalia-search.com/article/api>; DuckDuckGo <https://duckduckgo.com/terms>, <https://duckduckgo.com/acceptable-use>,
<https://duckduckgo.com/aichat/privacy-terms>, <https://duckduckgo.com/robots.txt>.

### DuckDuckGo's documented position (facts)

- DuckDuckGo publishes no API for search results and no rate limit. Its only programmatic offer is the Instant Answer API, which returns
  instant answers, not result listings, and is no longer documented.
- Its terms and acceptable-use policy do not mention scraping by name. They forbid unauthorized access and disrupting the service, and
  reserve suspension "for any users who we deem in violation of the spirit of these conditions".
- Its `robots.txt` disallows `/html` and every query-string path except the root on `duckduckgo.com`, which covers the JSON endpoints this
  server calls for images, news and videos. `html.duckduckgo.com` allows all paths.
- It serves challenge pages to clients it classifies as automated (observed by 0013 and the code at `web.go:66-68`).

### Recommended default chain (recommendation)

Zero configuration must work with no key and nothing installed. Keys are configuration, not installs.

| Tool | Default, no keys | With keys configured, in order |
| :--- | :--- | :--- |
| `search_web` | DuckDuckGo html (best effort, honest headers, backs off on a challenge) | Brave → Mojeek → SearXNG (if a URL is set) → DuckDuckGo html |
| `search_news` | DuckDuckGo news → Bing News RSS (as 0020 decided) | Brave news → DuckDuckGo news → Bing News RSS |
| `search_images` | DuckDuckGo images | Brave images → DuckDuckGo images |
| `search_videos` | DuckDuckGo videos | Brave videos → DuckDuckGo videos |
| `search_books` | Open Library (already identifies itself; add its published 1 or 3 req/s limit) | unchanged |
| Zero-click facts (optional new use) | DuckDuckGo Instant Answer API, as a supplement, never as web results | unchanged |

Recommendations that need owner rulings: retire the Google HTML leg (its `robots.txt` disallows `/search` and its terms forbid automated
access contrary to it); retire the Bing web and image HTML legs (`/search` and `/images/search?` are disallowed); decide how DuckDuckGo's
`robots.txt` rules for `i.js`, `news.js` and `v.js` are treated. Do not adopt Google Custom Search JSON (ends 2027-01-01) or the Bing API
(retired). Kagi, Tavily and Exa are optional keyed providers; Marginalia's free key is non-commercial.

## 6. One honest User-Agent and standard headers

### Facts

- RFC 9110 §10.1.5: `User-Agent = product *( RWS ( product / comment ) )`; a user agent "SHOULD send a User-Agent header field in each
  request" and "SHOULD NOT generate a User-Agent header field containing needlessly fine-grained detail"
  (<https://www.rfc-editor.org/rfc/rfc9110.html>).
- A widely used convention (Wikimedia, last edited 2026-03-27): `<client name>/<version> (<contact information>) <library/framework
  name>/<version>`, for example `CoolBot/0.0 (https://example.org/coolbot/; coolbot@example.org) generic-library/0.0`
  (<https://foundation.wikimedia.org/wiki/Policy:Wikimedia_Foundation_User-Agent_Policy>).
- Open Library asks for exactly this and grants 3 requests/s instead of 1 when given (<https://openlibrary.org/developers/api>).
- This repository already does it for books: `openLibraryUserAgent` is `mcp-server-duckduckgo (+<repository URL>)` with an optional contact
  from `OPENLIBRARY_CONTACT` (`internal/engine/books.go:22`, `:109-115`), and books bypasses `newRequest` (`books.go:62-67`).
- Every other provider and `fetch_url` sends a rotated browser UA (`client.go:97-108`). Four call sites send a `Referer` for a page the
  client never loaded (`web.go:53`, `news.go:79`, `image.go:43`, `video.go:43`).
- No `Accept-Encoding` is set, so the Transport requests gzip itself and decodes it transparently (Go 1.27.5 `net/http/transport.go:199-207`).
  Brotli and zstd have no stdlib decoder.
- No conditional request (`ETag`, `If-None-Match`, `Last-Modified`), no `robots.txt` handling and no `CheckRedirect` exists in `internal/` or
  `cmd/` (`git grep` finds none); the default redirect policy stops after 10 requests (<https://pkg.go.dev/net/http>).

### Recommendations

- One UA for every request: `mcp-server-duckduckgo/<version> (+<repository URL>)`, with the version from the build identity already used
  by `identity` (`cmd/mcp-server-duckduckgo/identity.go:22`) and an optional operator contact appended from configuration, generalising
  `OPENLIBRARY_CONTACT`. Drop the Go-runtime assertion in `TestNewRequest` and pin the honest string instead.
- Headers: `Accept` per endpoint (`application/json`, `text/html`, `application/rss+xml`); `Accept-Language` from configuration (default
  `en-US`); leave `Accept-Encoding` to the Transport so gzip is decoded by the standard library; no `Referer`.
- Conditional requests for `fetch_url` and `robots.txt`: store `ETag` and `Last-Modified` beside the cached body and send `If-None-Match` and
  `If-Modified-Since`; a 304 serves the cached copy. Search endpoints are dynamic and gain little.
- `fetch_url` and `robots.txt` (RFC 9309, <https://www.rfc-editor.org/rfc/rfc9309.html>): match the product token case-insensitively
  (§2.2.1), apply longest match with allow winning ties (§2.2.2), follow up to five redirects (§2.3.1.2), treat 4xx as "no rules" (§2.3.1.3)
  and 5xx or network failure as "disallow all" (§2.3.1.4), cache at most 24 hours (§2.4), and parse at least 500 KiB (§2.5). Whether a
  user-directed single fetch should obey `robots.txt` is an owner ruling; the recommendation is to obey it and say so in the error.
- Connection reuse: one shared Transport, a per-provider `http.Client` value (own `CheckRedirect`, own or no jar) over it, as 0020 row B14
  already decided for Bing News.

## 7. Performance with the standard library

### Baseline from code (facts)

| Area | Today | Where |
| :--- | :--- | :--- |
| HTTP/2 | `ForceAttemptHTTP2: true` plus `x/net/http2.ConfigureTransport` | `client.go:60-71`; in Go 1.27.5 `ForceAttemptHTTP2` alone makes the default "HTTP/1 and HTTP/2" (`transport.go:316-318`) |
| Pool | `MaxIdleConns 100`, `MaxIdleConnsPerHost 20`, `IdleConnTimeout 90s`, `TLSHandshakeTimeout 10s`; no `ResponseHeaderTimeout`, no `MaxConnsPerHost` | `client.go:60-67` |
| Timeouts | client 15 s; provider run 15 s; VQD 15 s per attempt × 3 with 1 s and 2 s backoff, inside the caller context; fetch 15 s overall; browser 30 s plus a fixed 5 s sleep | `config.go:17`, `client.go:75`, `runner.go:119`, `client.go:129-171`, `fetch.go:85`, `playwright.go:173-197` |
| Stagger | 500 ms between provider launches | `runner.go:13-17`, `:93` |
| Body caps | 10 MiB read fully into memory for HTML providers; 32 KiB preview for fetch challenge detection | `config.go:18`; `web.go:61`, `google.go:36`, `bing.go:36`, `bing_web.go:36`; `fetch.go:132` |
| Copies | each `detect*Challenge` converts the whole body to a string (up to 10 MiB copied per check) | `captcha.go:36`, `:48`, `:58` |
| Per-call compile | `regexp.MustCompile` inside `extractStructuredText` on every fetch | `fetch.go:325` |
| Coalescing | `singleflight` only for VQD | `client.go:34`, `:120` |
| Result cache | none | 0020 "What news search does now" |
| Cookie lookup | per request, 3 + 2·(labels − 2) BuntDB prefix scans | `cookies.go:214-222`, `:227-264` |

Measured figures for the MCP layer already exist in 0020 "Baseline and hot spots" (2026-12-22, scratch copy): about 5–6.5 ms and 6–8 MB per
`tools/call`, 86 percent of bytes in go-mcp-lib's validation cache key. That cost is go-mcp-lib's (0020 row P3), not the engine's. No new
benchmark was run for this report.

### Recommendations

- Drop `x/net/http2.ConfigureTransport` (`client.go:15`, `:69-71`); set `Protocols` or keep `ForceAttemptHTTP2`. `x/net` stays for `html` and
  `publicsuffix`.
- Add `ResponseHeaderTimeout` (for example 10 s) and `MaxConnsPerHost` equal to each provider's concurrency ceiling; keep the shared pool.
- Run challenge markers with `bytes.Contains` on the byte slice; hoist the `fetch.go:325` regular expression to a package variable.
- Stream JSON with `json.NewDecoder` and a per-provider `io.LimitReader` smaller than 10 MiB (0020 chose 1 MiB for Bing News, row B8).
- Coalesce identical in-flight searches with the existing `singleflight` dependency, keyed like the result cache.
- Cache first: check `cache:` before any provider, then the breaker, then the limiter, then the network.

## Survey of Go libraries for this scope

| Library | Use | Licence | Status | Already a dependency |
| :--- | :--- | :--- | :--- | :--- |
| `golang.org/x/net/html` | HTML tokenizer and parser | BSD-3-Clause | Go project; `x/net v0.64.0` pinned (`go.mod:17`) | yes, direct |
| `github.com/PuerkitoBio/goquery` | CSS selectors over `x/net/html` (via cascadia) | BSD-3-Clause | v1.14.0, 2026-11-15, needs Go 1.26+, API declared stable (<https://github.com/PuerkitoBio/goquery>) | yes, direct (`go.mod:6`) |
| `encoding/xml`, `encoding/json`, `compress/gzip`, `net/http` | RSS, JSON, gzip, HTTP/2 | Go licence | standard library | yes |
| `golang.org/x/time/rate` | token bucket | BSD-3-Clause | v0.16.0, 2026-08-19 | indirect only (`go.mod:62`) |
| `golang.org/x/sync/singleflight` | request coalescing | BSD-3-Clause | Go project | yes, direct (`go.mod:18`) |
| `github.com/tidwall/buntdb` | TTL key-value store | MIT | v1.4.0 pinned (`go.mod:16`) | yes, direct |
| `github.com/temoto/robotstxt` | `robots.txt` with groups and crawl-delay | MIT | v1.1.2 shown as 2021-03-31, a newer module version exists (<https://pkg.go.dev/github.com/temoto/robotstxt>) | no |
| `github.com/jimsmart/grobotstxt` | port of Google's C++ `robots.txt` matcher | Apache-2.0 | v1.0.3 shown as 2022-03-16, a newer version exists (<https://pkg.go.dev/github.com/jimsmart/grobotstxt>) | no |
| Brave Go clients (`claywarren/go-brave-search`, `freespoke/brave-search`) | typed Brave client | unofficial; the latter MIT, few stars | not endorsed by Brave | no |

Recommendation: no new third-party module is needed. `x/net/html` and goquery cover parsing; `robots.txt` per RFC 9309 is small enough to
implement on the standard library with an RFC-derived test table; Brave, Mojeek and SearXNG clients come from provider specs, not
libraries. Promoting `x/time/rate` to direct is the only candidate, and a stdlib limiter avoids even that.

## Creative ideas within scope

- **Query-result caching with normalized keys.** Key on tool, `strings.Fields`-collapsed lower-case query after `prepareNewsQuery`
  phrase stripping (`news.go:139-195`), freshness, locale and a `max_results` bucket (5, 10, 25, 50). Serve a larger cached page for a
  smaller request. Deterministic, no embeddings. TTL bounded by each provider's storage terms: zero for Brave (transient only), one hour for
  Mojeek Startup.
- **Provider health scoring in BuntDB.** EWMA success rate and latency per provider; within the owner's tier order, try the healthiest
  first. A challenge drops the score sharply and decays over hours, never by synthetic probing.
- **A warm VQD cache with a correct TTL.** Images, news and videos for the same query already share one key (`vqd.go:21-23`), but news
  strips freshness phrases first (`news.go:54-59`), so a raw and a stripped query fetch two tokens; normalize first. DuckDuckGo publishes no
  VQD lifetime: keep 5 minutes, delete on `invalidate_on`, and record observed lifetimes passively (fetch time to first rejection) in
  `vqd:stats` to inform a later record.
- **Offline golden corpus.** `internal/provider/testdata/<provider>/<endpoint>/<case>.{html,json,xml}` with `<case>.golden.json` holding the
  normalized `[]SearchResult`. Record lawfully: one manual request per case by a developer through the honest client, never in bulk; strip
  `Set-Cookie`, cookies and tokens (VQD values become a placeholder); keep status, content type and date. Where terms forbid storage
  (Brave §3(b)(i)), hand-author synthetic fixtures from the documented response schema instead. Challenge fixtures are minimal synthetic
  bodies holding only the marker.
- **A generator-emitted conformance test per provider.** From each spec: validate the spec; run the parser over every golden and compare;
  assert the request shape (method, URL, parameters, the honest UA, no `Referer`); assert the limiter ceiling is at or under the published
  limit; assert a challenge fixture yields the typed error with **zero** retries and a stored backoff.

## Goldens and testing strategy

- **Parser goldens.** One golden per endpoint per case: normal, empty, field missing, a challenge page, HTML from a JSON endpoint, an
  oversized body. Today's only golden is `internal/handler/testdata/result_shape.golden`.
- **Schema validation.** `provider.schema.json` validated by go-schemagen's generated `Validate()`; each spec validated in a test; a spec with
  a refused keyword or a bad bound fails generation, as 0020 rows N29 and N30 decided for tool schemas.
- **Plants.** Each new test is first seen failing on a deliberate break in a scratch copy: rename a selector in a golden; set a limiter above
  the published limit; make the engine retry on 429; send a `Referer`; re-add the browser import (a test that `go list -deps` holds no
  `playwright-go` or `go-rod`); read only delay-seconds from `Retry-After`.
- **Race.** The limiter, breaker and cache are shared state: `-race -count=50` per the fleet rule before commit.
- **Live.** Only behind a `live` build tag, at most one request per minute, never in `go test ./...`, as 0020 row B11 set for Bing News.

## Proposed record breakdown

Proposals only. Numbers come from `python3 scripts/check_records.py --next` when each is written. Sizes are rough.

| Order | Pair (slug) | Decides | Depends on | Size |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `drop-the-browser-and-send-one-honest-user-agent` | remove `playwright.go`, the seam, both fallbacks, UA rotation and blacklisting, clearance sync, `Referer`; one honest UA; typed challenge error; docs; supersede 0004 | none | S–M: about 450 production lines removed, 8 tests removed or rewritten, 11 modules out of the build |
| 2 | `back-off-and-fail-over-on-challenges-and-rate-limits` | breaker, escalating backoff, both `Retry-After` forms, RateLimit fields, no retry on 403/429/challenge, the `isError` shape, chain order, Google and Bing HTML legs kept or retired | 1 | M |
| 3 | `store-provider-limits-and-state-in-buntdb` | key scheme and TTLs, limiter (stdlib or `x/time/rate`), AIMD ceiling rule, per-provider cookie jars, `ua:` cleanup | 2 | M |
| 4 | `describe-providers-in-schema-files` | `provider.schema.json`, the spec files, the generic executor; a wider go-schemagen profile (a record in go-schemagen) | go-schemagen first release; 0020's schema phases | L |
| 5 | `add-keyed-providers-brave-mojeek-searxng` | keyed providers, env names per the org secret rule, `not_configured` status, storage-term-aware caching | 3, 4 | M |
| 6 | `cache-and-coalesce-search-results` | result cache, singleflight, transport tuning, body caps, conditional requests | 3 | S–M |
| 7 | `obey-robots-txt-and-isolate-cookies-in-fetch-url` | RFC 9309 for `fetch_url`, no persistent jar for arbitrary hosts, narrower 403 handling | 1 | S–M |
| 8 | `record-provider-goldens-and-conformance-tests` | corpus layout, recording procedure, generated conformance tests | 4 | M |

0020's news and schema phases interleave with items 2 and 4; its Google news removal is a subset of item 2's ruling.

## Open questions for the owner

- How the engine treats DuckDuckGo's `robots.txt` rules for `i.js`, `news.js` and `v.js`, and whether `fetch_url` obeys `robots.txt`.
- Whether to retire the Google HTML and Bing web and image HTML legs.
- The conservative defaults for providers that publish nothing (the report's placeholder is one request per two seconds, burst one).
- The result-cache TTL for DuckDuckGo, whose terms say nothing about storage.
- Whether a keyed provider should lead the chain when its key is set.
