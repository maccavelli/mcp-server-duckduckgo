---
status: accepted
date: 2026-11-29
---
# Harden the search tool schemas and repair the challenge, cookie, and fetch defects

## Context and Problem Statement

A full audit of this tree at `5215d42` (main, clean) examined every tool
registration, every engine and store file, the emitted MCP schemas, and the
SDK contracts they rely on. The suite is green: `go test ./...` ran on
windows/amd64 through `run-on-host` on 2026-11-29 and all eleven packages
reported `ok` (exit 0). The defects below are therefore not test failures;
they are behaviours the current tests do not pin.

The server registers seven tools: `search_web`, `search_news`,
`search_books`, `fetch_url` (`internal/handler/search/tools.go`),
`search_images`, `search_videos` (`internal/handler/media/tools.go`), and
`get_internal_logs` (`internal/handler/system/tools.go` through mcplib
v1.6.0 `RegisterDiagnosticTool`). All six search/fetch tools pass a typed
input struct to `mcplib.HardenedAddTool`, which delegates to the official
`mcp.AddTool`. The SDK (go-sdk v1.8.0, the latest stable release; v1.9.0
exists only as `-pre.1`) infers `InputSchema` from the struct via
`github.com/google/jsonschema-go` v0.4.3.

### What the emitted schemas actually contain

A read-only in-process probe (a scratch `main.go` under the gitignored
`tmp/`, removed after the run) registered `search_web` against a real
`mcp.Server`, connected an in-memory client, and captured `tools/list` and
three `tools/call` results. The emitted `format` property was:

```json
{
  "description": "Output format: 'hybrid', 'json', or 'markdown'.,enum=hybrid,enum=json,enum=markdown",
  "type": "string"
}
```

There is no `enum`, no `default`, and no bounds anywhere in the schema.
The struct tags at `internal/handler/search/tools.go:50` and
`internal/handler/media/tools.go:44` embed `,enum=hybrid,enum=json,enum=markdown`
inside the `jsonschema` tag. jsonschema-go v0.4.3 treats the whole tag as
the property description (`infer.go`: `fs.Description = tag`) and only
reserves tags *beginning* with `WORD=` (`disallowedPrefixRegexp`). The
suffix is prose. The probe confirmed the consequences on the wire:

* `format: "yaml"` was accepted, silently fell into the `default: // json`
  branch (`tools.go:109` in both handlers), and returned JSON with no error.
* `max_results: 100000000` was accepted with no error. It flows into
  `make([]models.SearchResult, 0, maxResults)` (`internal/engine/web.go:86`,
  `internal/engine/runner.go:126`, and the news/image/video/books parsers),
  a ~5.6 GB capacity request before any network call. Only `BookSearch`
  clamps (`openLibraryLimit`, max 50).
* A `format=json` success returned `"content": []` with the payload only in
  `structuredContent`. The SDK fills a text fallback only when
  `res.Content == nil` (`server.go`, `toolForErr`); mcplib's nil-safety
  layer sets `Content` to an empty non-nil slice *before* the SDK reaches
  that branch (`mcplib@v1.6.0/hardened.go` L2), so the fallback never
  fires. Clients that read only `content` — the pre-2025-06-18 shape the
  spec's structured-content section explicitly warns about — see an empty
  success.

A second probe modified an inferred schema programmatically
(`Properties["format"].Enum`, `Minimum`/`Maximum` on `max_results`,
`Default: 5`) and confirmed jsonschema-go resolves it with
`ValidateDefaults: true` and rejects `format=yaml`, `format=3`, and
`max_results=100000000`. The repair path is supported by the pinned
dependency; no new module is needed.

None of the six tools sets `Title` or `Annotations`. The SDK's `Tool`
struct (protocol.go:1895) carries both, and `ToolAnnotations` defaults
`DestructiveHint` to true when absent — a read-only search tool is
advertised with no hint that it is read-only or that it reaches the open
internet.

### Tool descriptions

Every description is a `[DIRECTIVE: …] … Keywords: …` block written for
the orchestrator's semantic router. That convention is deliberate fleet
practice (mcplib's own diagnostic tool builds the same shape) and is not
the problem. The problems are factual drift inside the blocks:

* `search_web` claims results come from "the DuckDuckGo index". `WebSearch`
  runs DuckDuckGo *and Google* concurrently and falls back to Bing
  (`internal/engine/web.go:20-40`). `search_images` and `search_videos`
  likewise fan out to Google and Bing without saying so.
* `search_books` advertises the shared `Input`, including `fetch_content`
  ("fetches the full page content for each result URL"). The book URLs are
  Open Library work pages; the flag works but the description does not say
  the catalog is Open Library-first with a 50-result ceiling.
* `fetch_url` says "any URL". `FetchContent` builds a request from the raw
  string with no scheme validation (`internal/engine/fetch.go:74`);
  `file://`, `ftp://`, or a scheme-less string fail deep in the transport
  with an opaque error. There is no allow-list of schemes.
* No description states the result cap, the default of 5, or that
  `max_results` values are otherwise unbounded (they are, today).
* `search_news`'s freshness-phrase contract is accurate and tested
  (`news_endpoint_test.go`); it stays.

### Engine and store defects found in the debugging pass

1. **HTTP 202 challenge is invisible.** A live probe on 2026-11-29 from the
   session host got `HTTP 202` (15,090 bytes, 56 occurrences of
   `anomaly-modal`, zero result links) from both POST and GET on
   `https://html.duckduckgo.com/html/`. The upstream `ddgs` project and the
   nickclyde server's README both document the 202-empty-page block.
   `ddgWebSearch` (`web.go:61`) rejects only `!= 200`, so a 202 becomes a
   generic status error — but `getVQD` (`client.go:127`) retries only
   429/503/403 and *accepts* a 202 body, and the homepage probe returned
   `HTTP 202` with a usable `vqd="4-2645…"` token. `detectDDGChallenge`
   never sees the 202 search body because the status check fires first.
   The challenge classification therefore misses the exact block shape
   DuckDuckGo currently serves to non-browser TLS fingerprints.
2. **Cookie jar cross-domain leak.** `BuntDBJar.Cookies`
   (`internal/store/cookies.go:157-193`) matches stored cookies by domain
   suffix walk (`getCookieDomains`) but `SetCookies` stores any
   `Domain` attribute the server sends without validating it against the
   request host. A response from `evil.example` can set
   `Domain=duckduckgo.com`; the jar persists it and attaches it to later
   DuckDuckGo requests. Path matching is `strings.HasPrefix(u.Path, c.Path)`
   — `/foo` matches cookie path `/fo`, violating RFC 6265 §5.1.4. No
   public-suffix check exists, so `Domain=com` is storable. The jar is the
   hardened client's only cookie authority; this is the hardening gap with
   the widest blast radius.
3. **VQD retry leaks response bodies and cancels the winning request's
   context.** In `getVQD`'s retry loop (`client.go:113-155`), the
   rate-limited branch closes the body only `if i < 2`, leaking it on the
   last attempt; on success `defer reqCancel()` runs when the singleflight
   closure returns — but the body is read *after* that deferred cancel in
   the same closure only because `defer` order saves it today; the pattern
   is one refactor away from a cancelled read. `FetchContent`
   (`fetch.go:85-95`) has the identical `if attempt < 2` leak. Both loops
   also ignore `Retry-After`.
4. **Playwright fallback fabricates a 200.** `fetch.go:126` sets
   `resp.StatusCode = http.StatusOK` on a successful browser fetch but
   keeps the original response's `Content-Length` header and URL; the
   `FetchedContent.URL` reported is the request URL even across redirects
   (no `resp.Request.URL` capture). The browser path also runs with the
   remaining HTTP-context deadline (15 s minus retries), so the fixed 5 s
   challenge wait (`playwright.go:151`) plus launch can exceed it; the
   cancellation goroutine then closes the browser mid-`page.Content()`
   and the error is logged, not surfaced with its cause.
5. **`fetchWithPlaywright` cookie sync overwrites SameSite.**
   `playwright.go:176` forces `http.SameSiteLaxMode` on every synced
   cookie, discarding `SameSite=None` clearance cookies that Cloudflare
   sets; the stored cookie then fails the browser's own rules on the next
   real visit. `c.Expires` (playwright float seconds) is dropped entirely —
   every synced cookie becomes a session cookie capped at the jar's 24 h.
6. **UA blacklist is dead code.** `Store.BlacklistUA` exists
   (`useragent.go:163`) and `GetUA` honours it, but no production caller
   ever blacklists a UA — `RecordCAPTCHA` does not. The rotation machinery
   advertises a feedback loop that is not wired.
7. **Health window never re-probes.** `IsHealthy` skips a provider after 3
   consecutive failures for the full `HealthTTL` (1 h); `recordProviderResult`
   counts an empty result set as a failure, so three legitimate no-hit
   queries bench a provider for an hour. There is no half-open probe.
8. **`SearchResponse.ToMarkdown` nil-derefs on zero metadata.**
   `models.go:46` reads `r.Data.Metadata.Query` unconditionally; every
   current caller sets Metadata first, so this is latent, but the type is
   exported and the guard costs one line.
9. **Config file is write-only.** `config.Load` creates `config.yaml` and
   reads it, but no production code calls `GetString` (grep: only
   `config_test.go`). `DDG_DEFAULT_FORMAT` is read with `os.Getenv`
   directly. The docs already state this honestly; the decision here is
   whether to wire it or stop creating the file.
10. **`get_internal_logs` schema is hand-written map, not typed.** mcplib
    builds it (`diagnostic.go:104-117`) with no `required`, a `default: 0`
    that means "25", and no `maximum`. That is mcplib's surface, shared
    fleet-wide; this repository can only pass options, not reshape it.
    Out of scope here, recorded for the fleet record.

### Compatibility position

go-sdk v1.8.0 negotiates protocol versions through `2026-07-28` and
supports `2025-11-25`/`2025-06-18`/`2025-03-26` (`shared.go:50-58`).
`mcp.AddTool` validates input against the inferred schema, applies schema
defaults, and validates structured output. Everything this record proposes
uses those existing mechanisms: schema post-processing before `AddTool`,
`Tool.Title`/`Tool.Annotations`, and a text-content fallback. No SDK bump,
no new dependency, no protocol-version pin. The `UniversalBaseInput`
embedding (mcplib) stays; its `session_id` is correctly optional in the
emitted schema (`type: ["null","string"]`, not in `required`).

### Research: what comparable servers do

Fetched 2026-11-29 (`raw.githubusercontent.com`):

* `deedy5/ddgs` `engines/duckduckgo.py`: POST to `html.duckduckgo.com/html/`,
  payload `q`, `b`, `l` (region), `df` (timelimit), `s` (offset paging);
  filters out `https://duckduckgo.com/y.js?` ad hrefs from results. This
  tree does neither the `y.js` filter nor paging; the 2026-11-20 probe in
  0012-MADR saw direct hrefs, but the ad-filter is cheap insurance.
* `ddgs` `engines/duckduckgo_images.py`: `i.js` with `p` mapped from
  safesearch (`on/moderate → 1`, `off → -1`), `f` filter string for
  time/size/color/type/layout/license, `s` offset paging. This tree sends
  `p=1` fixed and no `f`.
* `ddgs` `utils.py` `_extract_vqd`: three literal delimiters, no regex
  fallbacks; this tree's five patterns are a superset and stay.
* `nickclyde/duckduckgo-mcp-server` README: rate limiting (search 30 rpm,
  fetch 20 rpm, optional per-host cap), an LRU page cache (300 s TTL),
  `region`/safesearch parameters, `fetch_content` pagination
  (`start_index`/`max_length`), and a `curl_cffi` Chrome-TLS-impersonation
  backend because `html.duckduckgo.com` fingerprint-blocks plain HTTP
  clients with the 202 page. The TLS-fingerprint finding matches this
  session's live 202 probe. This tree's answer to the same block is the
  Playwright fallback, which exists but is not reached for 202 (defect 1).

Ideas ranked for this repository: 202-challenge detection (fixes a live
failure), cookie-jar RFC 6265 correctness (security), schema enum/bounds/
defaults (contract), text-content fallback (client compatibility),
`y.js` ad filtering (result quality), fetch URL scheme validation
(hardening). Rate limiting, caching, region/safesearch parameters, and
fetch pagination are real features but new surface; they are listed as
considered-and-deferred, not smuggled in.

## Decision Drivers

* The emitted schema must say what the handler enforces: enum values,
  bounds, defaults. A client (or a model) reading `tools/list` should not
  be able to send `format=yaml` or `max_results=100000000` and get silence.
* A success must be readable by both structured-content clients and
  text-only clients, per the spec's structured-content guidance.
* The cookie jar must not attach a cookie to a host that could not
  legitimately have set it (RFC 6265 domain and path matching).
* The challenge path must recognise the block DuckDuckGo actually serves
  today (HTTP 202 + anomaly modal), so the Playwright fallback can run.
* Descriptions must state the providers actually queried and the limits
  actually enforced, keeping the fleet's `[DIRECTIVE: …] Keywords: …`
  routing shape.
* No new dependency; stay on go-sdk v1.8.0, mcplib v1.6.0, jsonschema-go
  v0.4.3 (already in the module graph).
* Every behaviour change is pinned by a test that fails on the unfixed
  tree.

## Considered Options

* Repair in place: schema post-processing, content fallback, description
  truth, cookie-jar RFC 6265 matching, 202-challenge detection, retry-loop
  body leaks, Playwright cookie fidelity, URL scheme validation, plus the
  small latent guards
* Schema-only repair: fix enum/bounds/defaults and descriptions; leave the
  engine and store defects for a later record
* Replace the scraping engine with a maintained library or the nickclyde
  approach (curl-impersonation backend, rate limits, cache, paging)

## Decision Outcome

Chosen option: "Repair in place", because every defect is local, the
pinned SDK already provides the schema and validation mechanisms, and the
live 202 probe shows the challenge gap is not theoretical. The schema-only
option leaves a cross-domain cookie leak and a live search block unfixed.
The replacement option discards the BuntDB resilience store, the provider
fan-out, and the 0012 repairs this repository just landed, and adds
dependencies the fleet's MADR rule would each have to name.

This record is `accepted`. The owner ruled on 2026-11-29: follow all
recommendations, accept the MADR, approve the PLAN. Each state-table row
is decided as its recommended ruling, with one amendment: the cookie-jar
public-suffix rule uses `golang.org/x/net/publicsuffix` (a subpackage of
the already-required `golang.org/x/net` v0.62.0), not the minimal
two-label rule. See Amendment 2026-11-29. Features marked
`out of scope` (rate limiting, caching, region/safesearch, paging,
TLS impersonation, mcplib's diagnostic schema) are deferred deliberately,
not forgotten; a later greenfield record can take them.

### Confirmation

* A schema test asserts the emitted `tools/list` entry for each search
  tool: `format` has `enum` `[hybrid, json, markdown]`, `max_results` has
  `minimum: 1` and `maximum: 50`, `query` has `minLength: 1`, and the
  description no longer contains `,enum=`.
* A wire test asserts a `format=json` success carries a non-empty
  `content[0].Text` that parses to the same payload as `structuredContent`.
* A validation test asserts `format=yaml` and `max_results=51` are
  rejected as tool errors, and `max_results` omitted still yields 5
  results-worth of request (default applied by the SDK).
* A cookie test asserts a `Domain=duckduckgo.com` cookie set from
  `evil.example` is not stored, `/fo` does not match path `/foo`, and a
  `Domain=com` cookie is refused.
* A challenge test asserts a 202 + anomaly-modal body from the HTML
  endpoint records a CAPTCHA and takes the Playwright path (mocked), not
  the generic status error.
* A retry test asserts every response body is closed on every attempt,
  including the last (counting closer).
* A Playwright cookie-sync test asserts `SameSite=None` and expiry survive
  the sync (fixture cookies, no browser).
* A fetch test asserts `file:///etc/passwd` and `notaurl` are rejected
  before any request is built.
* Each new assertion is shown to fail on the unfixed tree before it is
  kept. That experiment stays off the tree.

## Consequences

* Good, because the schema and the handler agree: invalid formats and
  absurd result counts are rejected at the protocol boundary, and the
  5.6 GB allocation path is closed.
* Good, because text-only clients see the payload again; structured
  clients are unchanged.
* Good, because the jar stops trusting server-supplied Domain attributes
  and starts doing RFC 6265 path matching.
* Good, because the 202 block reaches the challenge classifier and the
  existing Playwright fallback, instead of a bare status error.
* Good, because descriptions name Google and Bing where they are queried,
  and the ad-link filter drops `y.js` hrefs.
* Neutral, because the `[DIRECTIVE: …] Keywords: …` description shape is
  kept; only its factual content changes.
* Neutral, because `max_results` gains a ceiling of 50 (Open Library's
  documented page size, already enforced for books). Callers asking for
  more than 50 today get an error instead of a silent partial page.
* Bad, because a schema `default: 5` makes an omitted `max_results` arrive
  as 5 rather than 0; handler code that special-cased 0 keeps working
  (`<= 0` guard) but the double default is now redundant and must stay
  consistent.
* Bad, because tightening the cookie jar may drop clearance cookies that
  were previously (incorrectly) shared across hosts; a challenge that
  relied on the leak re-runs Playwright instead.
* Bad, because rate limiting, caching, and region/safesearch remain
  unimplemented; comparable servers have them and this one still does not.

## Pros and Cons of the Options

### Repair in place

* Good, because each fix is small, testable, and uses the pinned SDK's
  existing schema/validation path; the probe proved the mechanism works.
* Good, because the two security-relevant defects (cookie domain/path,
  URL scheme) close without new surface.
* Neutral, because the description rewrite keeps the fleet routing
  convention and changes only claims that are false today.
* Bad, because it touches handler, engine, and store layers in one record;
  the PLAN must phase them so each phase is independently verifiable.

### Schema-only repair

* Good, because it is the smallest diff that fixes the contract drift.
* Bad, because the cookie leak, the 202 block, and the body leaks remain
  live; the audit found them, and leaving them undocumented-but-unfixed
  is the worst of both options.

### Replace the engine with a maintained library or curl-impersonation approach

* Good, because TLS-fingerprint impersonation addresses the 202 block at
  its root, and rate limiting/caching are proven in the nickclyde server.
* Bad, because it discards the BuntDB store, provider fan-out, health
  tracking, and the 0012 repairs; every new dependency needs its own MADR.
* Bad, because a Go curl-impersonation binding is a new, unmaintained-here
  dependency; the Playwright fallback already exists and only needs to be
  reached.

## State table

| State | Ruling | Test that pins it |
| --- | --- | --- |
| `format` omitted | decided: schema `default` stays empty; handler keeps `DDG_DEFAULT_FORMAT` then `json`, because a schema default would override the env var | Handler test: env set + omitted format uses env; env unset uses json. |
| `format` is `hybrid`, `json`, or `markdown` | decided: accept, unchanged behaviour | Existing format tests stay green. |
| `format` is any other string | decided: schema enum rejects it as a tool error | Wire test: `format=yaml` → IsError, message names the enum. |
| `max_results` omitted or ≤ 0 | decided: schema `default: 5`; handler `<= 0` guard stays as defence | Wire test: omitted → engine receives 5. |
| `max_results` > 50 | decided: schema `maximum: 50` rejects; books already clamp | Wire test: 51 → IsError. Engine clamp stays for direct callers. |
| `query` empty or whitespace | decided: `minLength: 1` in schema; handler trims and rejects whitespace-only | Wire test: `""` → IsError. Handler test: `"   "` → IsError. |
| `fetch_url` URL scheme not http/https | decided: reject before building the request | Unit test: `file://`, `ftp://`, `notaurl` → error, zero requests. |
| Success with `format=json` or `hybrid` | decided: handler sets a TextContent JSON fallback itself, since mcplib L2 pre-empts the SDK's | Wire test: content[0] parses equal to structuredContent. |
| Response from host A sets `Domain=B` (unrelated) | decided: refuse to store | Jar test: evil.example cannot plant a duckduckgo.com cookie. |
| Cookie path `/fo` vs request path `/foo` | decided: RFC 6265 boundary match | Jar test: `/fo` no match, `/foo` and `/foo/bar` match. |
| `Domain=com` (public suffix) | decided: refuse via `golang.org/x/net/publicsuffix` (Amendment 2026-11-29; subpackage of the already-required x/net, no new module) | Jar test: `Domain=com` and `Domain=co.uk` refused, `Domain=example.com` kept. |
| HTML endpoint returns 202 + anomaly modal | decided: classify as challenge, record CAPTCHA, take Playwright path | Engine test with mocked 202 body; Playwright seam mocked. |
| VQD/fetch retry, last attempt rate-limited | decided: close body on every attempt; honour Retry-After capped at the remaining deadline | Counting-closer test: closes == attempts. |
| Playwright cookie sync, SameSite=None + expiry | decided: map SameSite faithfully; convert Expires seconds | Unit test on the mapping function with fixture cookies. |
| `FetchedContent.URL` after redirect | decided: report `resp.Request.URL` | httptest redirect fixture asserts final URL. |
| DDG result href is `y.js` ad link | decided: filter, per ddgs | Parser fixture with one ad href asserts it is dropped. |
| `ToMarkdown` with nil Metadata | decided: guard, render empty query | Unit test: zero-value response renders without panic. |
| Tool `Title`/`Annotations` absent | decided: set Title and ReadOnlyHint=true, OpenWorldHint=true on all six | Schema test asserts annotations present. |
| Descriptions name only DuckDuckGo | decided: name Google/Bing fan-out and the 50 cap, keep DIRECTIVE shape | Description test asserts provider names; guide updated in same change. |
| `BlacklistUA` never called | decided: call it from `RecordCAPTCHA` with the UA that was served the challenge | Store test: CAPTCHA record blacklists the current UA. |
| Provider benched 1 h after 3 empty results | out of scope (half-open probing is a behaviour change to health tracking; separate record) | None. |
| `config.yaml` unread | out of scope (docs already state it; wiring or removing is a product choice) | None. |
| `get_internal_logs` schema shape | out of scope (mcplib surface; fleet record, not this repo) | None. |
| Rate limiting, page cache, region/safesearch, paging, TLS impersonation | out of scope (new features; greenfield record if the owner wants them) | None. |
| `session_id` telemetry field | out of scope (mcplib contract, correctly optional today) | Existing schema probe shows it optional. |

## More Information

Probe evidence, 2026-11-29, session host (darwin/arm64, go1.27.4):

* `curl` POST and GET to `https://html.duckduckgo.com/html/` with a Chrome
  131 UA: HTTP 202, 15,090/15,092 bytes, 56 `anomaly-modal` occurrences,
  0 `result__a`, 0 `uddg`. Homepage `https://duckduckgo.com/?q=test`:
  HTTP 202, 22,900 bytes, `vqd="4-264512304316844938181116160090564624307"`
  present. The 202 body carries both the challenge and a usable token.
* In-process schema probe (scratch `tmp/schema-probe.go`, removed):
  emitted `format` description contains the literal `,enum=hybrid,…`
  suffix; `format=yaml` and `max_results=100000000` accepted; `content`
  empty on structured success. Programmatic enum/bounds/default on the
  inferred schema resolves and validates (jsonschema-go v0.4.3).
* Suite: `run-on-host --need any -- go test ./...` → mac420-laptop
  (windows/amd64), eleven packages `ok`, exit 0, 2026-11-29.
* SDK: `go list -m -versions` shows v1.8.0 latest stable; v1.9.0-pre.1
  only. `shared.go` supports protocol versions through 2026-07-28.
* Upstream references fetched 2026-11-29:
  `deedy5/ddgs` `engines/duckduckgo.py`, `engines/duckduckgo_images.py`,
  `utils.py`; `nickclyde/duckduckgo-mcp-server` README (rate limits,
  cache, 202/TLS-fingerprint backend note).

Related records:
[0012-MADR-repair-duckduckgo-news-video-and-fetch.md](0012-MADR-repair-duckduckgo-news-video-and-fetch.md)
established the current news/video/fetch behaviour this record builds on;
its out-of-scope rows (region, page size, Playwright-on-empty) are not
reopened here. The 202-challenge row extends its challenge coverage; it
does not contradict it.

## Amendment 2026-11-29

The owner accepted this record on 2026-11-29 with "follow all
recommendations, accept the MADR, approve the plan, proceed", and chose
option Q6B over the MADR's original Q6A recommendation: the public-suffix
guard uses `golang.org/x/net/publicsuffix` instead of the minimal
two-label rule. The MADR's original framing ("no PSL dependency") was
wrong: `publicsuffix` is a subpackage of `golang.org/x/net` v0.62.0,
which this module already requires directly for `http2` and `html`.
No new module enters `go.mod`; the two-label rule would have accepted
`Domain=co.uk`, the exact leak class the row exists to close. The
state-table row is updated above; the original recommendation is
preserved here as history. The query row also gains the handler-side
whitespace rejection the owner approved in Q3A (schema `minLength: 1`
plus trim-and-reject in the handler).

[0013-PLAN-harden-tool-schemas-and-repair-engine-defects.md](0013-PLAN-harden-tool-schemas-and-repair-engine-defects.md)
is approved and implements those rulings, all four phases in order.
