---
date: 2026-12-26
kind: report
grounded-at: "ee8380a"
---

# Engagement engine: schema-driven, standards-aligned provider engine — research and evaluation

This report records what was observed and researched. It decides nothing. Every recommendation in it needs a MADR and
PLAN before any code changes; [Proposed record breakdown](#proposed-record-breakdown) lists the pair shape. It extends
[0023-REPORT-self-contained-provider-engine.md](0023-REPORT-self-contained-provider-engine.md) with a fresh pass over web
sources (read 2026-12-26), an explicit honesty boundary for the word "engagement", a full survey of Go libraries, and the
assessment the owner asked for: standards adherence, goldens, heuristics, algorithms, and BuntDB state.

## Scope and method

The owner renamed the goal: an **engagement engine**, not an evasion engine. The name only holds if the engineering
underneath it holds, so the scope boundary is explicit:

- In scope: a schema-driven provider engine; honest engagement with providers (correct requests, correct headers, backoff
  on refusal, caching, failover); DuckDuckGo as the primary zero-key provider; removal of host-installed dependencies
  (browser, driver); BuntDB-backed state for tokens, cookies, limits and caches; goldens and conformance tests; rate
  limits as data; standards adherence.
- Out of scope, and not built here or in any follow-up mutating record without a new owner ruling: CAPTCHA solving or
  "click the box" automation; VQD-token forgery or any circumvention of the token handshake; bypassing access controls;
  header or User-Agent rotation intended to make one installation look like many sources or to pass bot filters; TLS or
  browser fingerprint spoofing; retry-storming a challenged provider. Where a provider serves a challenge, the engine
  detects it, records it, backs off, and fails over. That is the ceiling, and it is deliberate.
- "Resolve as many captcha cases as possible" is therefore implemented as: **detect as many challenge signatures as
  possible, degrade gracefully for all of them, and never attempt to defeat one.** The detection matrix in
  [Challenge detection](#challenge-detection-the-honest-reading-of-resolve-as-many-captcha-cases) is the deliverable.

Method: repository claims cite `file:line` at `ee8380a` (branch `main`; the tree is identical to `551cba8` except for
the addition of report 0023 itself). Web sources were read on 2026-12-26 and are cited by URL. No live request was sent
to any provider; searches were done through a separate search service, not through this repository's client.

## Naming and the honesty boundary

An engine that engages a provider is one that sends the requests the provider documents or tolerates, declares itself
honestly, honours refusal signals, and stops when told to stop. That is implementable today with the standard library.
A "challenge evasion engine" is not implementable honestly, and its development would also put the project on the wrong
side of every provider's terms cited below. The distinction is not cosmetic:

| Evasion framing | Engagement framing (this report) |
| :--- | :--- |
| Rotate 22 browser User-Agents so requests "do not appear to be from the same source" | One honest UA; the server already exists (`books.go:22`); extend it |
| Disguise headers to pass bot filters | Send exactly the headers the chosen endpoint needs, per RFC 9110 |
| Forge or replay VQD to reach `i.js` | Perform the documented-by-observation two-step (GET the page, read the token) as a normal browser-grade client would, honour rate limits, and stop on a challenge |
| "Click the box" to clear Turnstile | Detect Turnstile, record it, back off, fail over; never interact |
| Defeat rate limits | Read `Retry-After` / `RateLimit`, store the backoff in BuntDB, and wait |

What the owner loses by this boundary: nothing that was ever reliably available. What they lose if they cross it: the
project's standing with every provider it depends on, and the ability to ship under the terms those providers publish.

## What the current tree already contains (facts)

Unchanged from 0023's findings at `551cba8`, re-verified at `ee8380a`:

- Browser path: `internal/engine/playwright.go` (Chromium via playwright-go, `stealth.JS` injection, cookie sync back to
  BuntDB to "bypass the challenge" for later requests). Callers: `web.go:66-89`, `fetch.go:131-150`.
- UA rotation pool and blacklist: `internal/store/useragent.go:14-200`; seeded at `cmd/mcp-server-duckduckgo/serve.go:116`.
- Challenge detection: `internal/engine/captcha.go` — `isJSONEndpointServingHTML` (`:29-32`), `detectDDGChallenge`
  (`:35-44`, includes the over-broad `"Please try again"` marker), `detectGoogleChallenge` (`:47-54`),
  `detectBingChallenge` (`:57-64`).
- BuntDB store: `internal/store/` — `vqd:` keys (5 min TTL), `cookie:` jar capped at 24 h, `ua:*` keys, `health:` keys
  (1 h). File `scraping.db` under the user cache dir.
- VQD flow: `getVQD` in `internal/engine/client.go` — token cached per query, retried on 403 (a refusal; retrying is not
  honest backoff, per 0023 §1).
- `go.mod` still pins `github.com/mxschmitt/playwright-go v0.6401.0` (line 13) and `github.com/go-rod/stealth v0.4.9`
  (line 7); `go-rod/rod` and the ysmood toolkit are indirect (lines 27, 54-58). Removal per 0023 removes 11 modules from
  the build.

## DuckDuckGo today (facts, read 2026-12-26)

- Terms: <https://duckduckgo.com/terms> (updated 2025-01-07) and <https://duckduckgo.com/acceptable-use>. The AUP forbids
  interfering with or disrupting "the integrity or performance of the services" and reserves suspension "for any users
  who we deem in violation of the spirit of these conditions". No scraping clause either way.
- `robots.txt` (`https://duckduckgo.com/robots.txt`): `Disallow: /lite`, `Disallow: /html`, `Disallow: /*?`,
  `Allow: /?*`. Under RFC 9309 §2.2.2 longest-match (allow wins ties), `/?q=…` is allowed and `/i.js?…`, `/news.js?…`,
  `/v.js?…` are disallowed. `https://html.duckduckgo.com/robots.txt` allows all paths.
- No published rate limit for any search endpoint; no published API for search results. The Instant Answer API
  (`api.duckduckgo.com`) returns instant answers, not result listings, and is no longer documented (per SearXNG's engine
  notes, <https://docs.searxng.org/_modules/searx/engines/duckduckgo_definitions.html>).
- VQD is a per-query token the provider serves to an ordinary page request; the two-step is how the site works for every
  browser, not a secret the client must forge. The honest client performs it as part of a normal page fetch, caches it
  briefly, and stops when the provider signals refusal. SearXNG documents the same two-step for its no-JS path
  (<https://docs.searxng.org/dev/engines/online/duckduckgo.html>). Fetching it is not evasion; hammering it is, and the
  engine must not.
- Challenge pages are served to clients DuckDuckGo classifies as automated (0023, code-observed; consistent with the AUP).

**Owner ruling needed (not decided here):** how the engine treats DuckDuckGo `robots.txt` for `i.js`/`news.js`/`v.js`,
and whether the html.duckduckgo.com endpoint (allowed by robots) is the preferred web path while the JSON endpoints are
treated as best-effort. This report recommends: honour `robots.txt` for `fetch_url` targets; for the search providers the
owner picks, treat the rules as data in the provider spec and surface the conflict honestly in the report and docs, since
RFC 9309 addresses crawlers and this tool is user-directed. Either way, no request is made that the owner has not
approved in the provider specs.

## Providers, rate limits, and terms (facts, read 2026-12-26)

Published limits (unchanged from 0023 unless noted):

| Provider | Published limit | Notes / source |
| :--- | :--- | :--- |
| DuckDuckGo (all search endpoints) | not published | terms/AUP: <https://duckduckgo.com/terms>, <https://duckduckgo.com/acceptable-use> |
| DuckDuckGo Instant Answer | not published | no current docs |
| Bing News RSS | not published | feed is the sanctioned syndication route; see 0020 |
| Open Library | 1 req/s unidentified; 3 req/s with descriptive UA + contact | <https://openlibrary.org/developers/api> |
| Brave Search API | plan-dependent; commonly 50 req/s Search plan; headers `X-RateLimit-Limit/Remaining/Reset`; 429 with `RATE_LIMITED`/`QUOTA_LIMITED` | <https://api-dashboard.search.brave.com/documentation/guides/rate-limiting> |
| Mojeek Web Search API | Startup 5 q/s, 100k/day; Business 10 q/s, 400k/day | <https://www.mojeek.com/services/search/web-search-api/> |
| Google Custom Search JSON API | 100/day free; closed to new customers; ends 2027-01-01 | <https://developers.google.com/custom-search/v1/overview> |
| Kagi Search API | not published; pay-per-use | <https://kagi.com/api/pricing> |
| Tavily | 1,000/min paid; 429 + `Retry-After` | <https://docs.tavily.com/documentation/rate-limits> |
| Exa | 10/25/50 QPS by plan; 429 + `Retry-After` | <https://exa.ai/docs/reference/rate-limits> |
| Marginalia | not published; `public` key rate-limited; free key non-commercial (CC-BY-NC-SA 4.0) | <https://about.marginalia-search.com/article/api> |
| SearXNG (self-hosted) | operator-set; limiter off by default; requires Valkey/redis for limiter | <https://docs.searxng.org/admin/searx.limiter.html> |

Key observations:

- Brave is the only keyed provider with a published per-second limit and machine-readable headers on every response. It is
  the best-behaved citizen in the chain and should be the first keyed provider added.
- Every rate-limited keyed API uses 429 + `Retry-After` and/or `X-RateLimit-*` / the IETF `RateLimit` draft. An engine
  that parses those two signals generically covers Brave, Mojeek, Tavily and Exa without per-provider code.
- Bing's official Search API is retired (2025-08-11); Google Custom Search ends 2027-01-01 and is closed to new
  customers. Neither is adoptable. DuckDuckGo and SearXNG remain the zero-key options; SearXNG requires the operator to
  run a server, which conflicts with "self-contained" unless the operator opts in with a URL.
- `robots.txt`: Google `/search` disallowed; Bing `/search` and `/images/search?` disallowed (`/news/search` not
  disallowed); html.duckduckgo.com allows all. Google terms forbid automated access contrary to machine-readable
  instructions. Recommendation (owner ruling): retire the Google HTML and Bing web/image HTML legs; keep Bing News RSS
  (0020) and html.duckduckgo.com/news.js/i.js under whatever the owner rules for DuckDuckGo.

## Standards this engine should implement (assessment)

| Standard | Status | Where it lands |
| :--- | :--- | :--- |
| RFC 9110 HTTP Semantics — §10.1.5 User-Agent (SHOULD send; no needless detail); §10.1.8 Accept; §10.2.3 Retry-After (`HTTP-date` or `delay-seconds`); §15.6.4 503 MAY send Retry-After; ETag/If-None-Match, Last-Modified/If-Modified-Since | Published standard | one honest UA; per-endpoint Accept; conditional requests for cacheable GETs (`fetch_url`, `robots.txt`, Open Library); both Retry-After forms parsed |
| RFC 6585 §4 — 429; MUST NOT store 429 responses | Published | limiter backoff; no result caching of 429/503 |
| RFC 7232 (obsoleted into 9110) — preconditions | folded into 9110 | conditional requests above |
| RFC 9309 — robots.txt: groups, longest match w/ allow-wins ties (§2.2.2), 4xx = no rules (§2.3.1.3), 5xx/network = disallow-all (§2.3.1.4), ≥5 redirects, ≥500 KiB parse, 24 h cache (§2.4) | Published standard | `fetch_url` policy; `robots.txt` cached in BuntDB `robots:<host>` |
| RFC 9110 §12 — content negotiation | | unchanged; Accept per endpoint |
| RateLimit fields — draft-ietf-httpapi-ratelimit-headers-12 (2026-11-20; Standards Track intended; `RateLimit-Policy` q/qu/w/pk, `RateLimit` a/w/c). When both present, `Retry-After` wins | Internet-Draft | parse defensively; store `w` as backoff floor when present; never required |
| Structured Fields (RFC 9651) | Published | parser for the above two headers — small hand-rolled parser or `golang.org/x/net` helpers; no new dependency required |
| RFC 6265bis cookie rules | Draft | per-provider jars, `__Host-`/`__Secure-` prefix handling comes free with stdlib jar semantics if per-provider jars are used |
| Open Library etiquette (UA + contact → 3 req/s) | Site policy | existing `openLibraryUserAgent` generalised |
| Go `html/template` / `x/net/html` for parsing | | already a dependency; goldens built on its output |

What standards do **not** cover, and must be decided by the owner: robots applicability to user-directed single fetches;
the DuckDuckGo `i.js`/`news.js`/`v.js` question above; result-cache TTL under terms that are silent.

## Header manipulation: what is legitimate, what is not

Legitimate, and recommended:

- One constant, identifying UA on every request, with optional operator contact from config (generalise `OPENLIBRARY_CONTACT`). This is RFC 9110 §10.1.5 and the Wikimedia policy pattern.
- `Accept` per endpoint from the provider spec (`application/json`, `application/rss+xml`, `text/html`, `image/*`).
- `Accept-Language` from config, default `en-US`.
- `Accept-Encoding` left to the Go Transport (it requests and transparently decodes gzip; brotli/zstd would need new deps — not worth it).
- Conditional requests where a validator was seen (`ETag`, `Last-Modified`) — saves bandwidth and is exactly what the standards intend.
- Per-provider auth headers from env-configured secrets (Brave `X-Subscription-Token`, Marginalia `API-Key`, Kagi `Authorization`) — never logged, never persisted to BuntDB.
- `Connection: keep-alive` via Transport reuse; `MaxIdleConnsPerHost` tuned (see Performance).

Not legitimate, and excluded from the design:

- Rotating UAs or any header to simulate a fleet of clients, or to defeat per-IP/per-UA heuristics.
- Falsifying `Referer`, `Origin`, `Sec-Fetch-*`, `Sec-CH-UA` or `DNT` to impersonate a browser context the client does not
  have. (Today's code already fabricates `Referer` at four call sites — `web.go:53`, `news.go:79`, `image.go:43`,
  `video.go:43`; remove.)
- "Header randomization" generally: it does not improve reliability and it defeats the owner being able to debug what the server actually received.
- `X-Forwarded-For` spoofing, proxy rotation, or any source forging. Out of scope, and the engine has no hook for it.

## Challenge detection: the honest reading of "resolve as many captcha cases"

"Resolve" = detect with confidence, refuse to proceed, record, back off, fail over, and report clearly. Coverage matrix
(markers already exist in `internal/engine/captcha.go`; the fix is discipline, not new tricks):

| Challenge | Detection signal (bytes/status) | Engine behaviour |
| :--- | :--- | :--- |
| DDG anomaly modal | `anomaly-modal`, `Please try again` (narrow to `anomaly-modal` + title text; drop bare `Please try again` — ordinary English) | typed `ErrChallenge`, provider breaker opens, fail over |
| DDG JSON-endpoint-serving-HTML | `Content-Type: text/html` on an endpoint whose spec says `application/json` | same; strongest single signal, covers i.js/news.js/v.js wholesale |
| Cloudflare Turnstile (any provider) | `cf-turnstile`, `challenges.cloudflare.com`, `cf_chl_` | same |
| Google challenge page | `id="captcha-form"`, `g-recaptcha`, unusual-traffic copy | same |
| Bing captcha | `class="captcha"`, `CaptchaChar`, `bing.com/ck/a?!&&p=captcha` | same |
| Generic HTTP 202 with HTML body | status 202 + `text/html` on a JSON endpoint | same |
| Generic 403 / 429 / 503 | status alone | backoff; **no** challenge label; do not retry 403/429 in-call |
| Retry-After / RateLimit present | parsed per RFC 9110 §10.2.3 and the draft | stored as `backoff:<provider>` until the stated time |

The detection layer is table-driven from the provider spec (`challenge.markers[]`, `challenge.statuses[]`,
`challenge.json_endpoint_serving_html`), so adding a signature is a data change with a golden, not a code change. There is
no row in this table — and there will never be one — for "solve", "click", "inject" or "forge". Detection that fires must
never be retried within the call; the only permitted retry is after the stored backoff expires, from a real user call,
and it is a single probe (circuit-breaker half-open), never a loop.

Typed errors surface as `isError` results with a per-provider breakdown (shape per 0023 §4): provider, status, reason,
`retry_after`. No silent swallowing, no browser fallback.

## BuntDB as the state plane

BuntDB (MIT, pure Go, ACID, single-writer/multi-reader, TTL, sorted keys, `github.com/tidwall/buntdb v1.4.0`, already a
direct dependency; also wrapped by `github.com/maccavelli/mcp-buntdb v1.0.1`) is the right store: embedded, zero
host-level install, survives restarts, and TTL-native. Proposed single namespace (extends 0023 §3):

| Key | Value | TTL | Notes |
| :--- | :--- | :--- | :--- |
| `vqd:<provider>:<b64(norm(query))>` | token, fetched-at | 5 min | delete on spec `invalidate_on` |
| `vqd:stats:<provider>` | first-rejection latency histogram | 24 h | passive observation only; never probed |
| `cookie:<provider>:[@]<domain>:<name>` | cookie from a normal response | min(Expires, 24 h) | per-provider jars; `fetch_url` gets **no** persistent jar |
| `limit:<provider>` | adaptive ceiling + source (`published`/`default`/`adaptive`) | 24 h | published values come from the spec, never from BuntDB |
| `backoff:<provider>` | until, reason, last status | until−now, cap 1 h | written from Retry-After (both forms), RateLimit `w`, or escalation step |
| `breaker:<provider>` | `{state, consecutive_failures, opened_at, step}` | 1 h | subsumes `health:`; half-open probe = next real call |
| `health:<provider>` | EWMA success rate + latency, challenge count | 24 h | scoring for chain ordering only |
| `cache:<tool>:<b64(key)>` | normalized results, provider, fetched-at | min(spec TTL, terms limit) | zero TTL when terms forbid storage (Brave) |
| `robots:<host>` | parsed rules + fetched-at | 24 h | RFC 9309 §2.4 |
| `session:<session_id>` | URLs already returned | 1 h | optional cross-call de-dup |
| `lock:` (BuntDB native `Update` transaction) | — | — | single-process; multi-instance deployments would need more, documented as unsupported |

Removed: `ua:*` (rotation), and the shared cross-host cookie jar. Operational notes: keep values small (BuntDB is
in-memory); run `shrink`/`Sync` on a timer if the file grows; one `*buntdb.DB` guarded by its own lock, not shared
bufio writers.

## Provider engine shape (generator-driven, schema-driven)

Extending 0023 §2 with names and responsibilities:

- `internal/provider/schema/provider.schema.json` — draft 2020-12 schema of the provider-spec format. Generates
  `ProviderSpec` + `Validate()` via the fleet's go-schemagen (needs the wider named profile 0023 flags: numeric bounds,
  regex constraints — otherwise those live in hand-written validation with tests).
- `internal/provider/specs/*.json` — one file per provider, `//go:embed`-ed; unknown fields rejected; validated in
  `TestMain` and by a dedicated test.
- `internal/provider/engine.go` — the one executor: render request from `endpoints[].params` (`from`: `query`, `const`,
  `token`, `max_results`, `freshness`), attach auth, send through the shared client, classify the response
  (challenge markers / status / content-type), parse per `response` (JSON paths, CSS selectors via goquery, or RSS via
  `encoding/xml`), map to `models.SearchResult`, record metrics, and apply cache/limiter/breaker around the call.
- `internal/provider/limiter.go` — token bucket (stdlib mutex + `time.Now`, or `x/time/rate` promoted to direct — see Go
  library survey; one of the two, picked in the MADR).
- `internal/provider/breaker.go` — closed/open/half-open with escalation (5 min → 15 → 1 h cap).
- Goldens + a generated conformance test per spec (see below).

Tool schemas remain generated per 0020 (go-schemagen); what this adds is *provider* schemas. The `format` contract,
`SearchResponse` and the handlers are unchanged.

## Go library survey for this scope (2026-12-26)

| Need | Candidate | Verdict |
| :--- | :--- | :--- |
| HTML parse | `golang.org/x/net/html` v0.64.0 (direct) | keep; goldens build on its tokenizer |
| CSS selectors | `github.com/PuerkitoBio/goquery v1.14.0` + cascadia (direct) | keep; API stable per upstream |
| HTTP / HTTP/2 | stdlib `net/http`; drop `x/net/http2.ConfigureTransport` ( redundant on Go ≥1.13 with ForceAttemptHTTP2; the module notes it) | keep stdlib only |
| JSON/XML/gzip | stdlib | keep |
| Token bucket | stdlib hand-roll (~40 lines, injectable clock) vs `golang.org/x/time/rate v0.16.0` (already in the module graph via go-sdk) | MADR picks; promoting to direct is one line but is a dependency decision |
| Coalescing | `golang.org/x/sync/singleflight v0.25.0` (direct) | keep for VQD and cache fills |
| Key-value | `buntdb v1.4.0` | keep |
| robots.txt | hand-rolled RFC 9309 matcher (~150 lines + table tests) vs `temoto/robotstxt` (unmaintained 2021) vs `grobotstxt` (2022, Apache-2.0) | hand-rolled preferred: no new dep, RFC is small, goldens pin semantics |
| Brave client | `cnosuke/go-brave-search` and similar unofficial clients | do not adopt; spec-driven client instead — no unofficial client is Brave- endorsed; fewer deps, one code path |
| DDG clients (`duckduckgo-scrape` etc.) | various | do not adopt: unofficial, and several bake in rotation/evasion |
| DuckDuckGo Instant Answer | stdlib HTTP + JSON | optional supplement, never as web results |
| Structured Fields | none needed beyond stdlib string ops | implement minimal parser with tests |
| Browser automation | playwright-go / rod / stealth | **remove** (0023 item 1); no replacement |

Net: **no new third-party module is required.** The only dependency decisions left to the MADR are promoting
`x/time/rate` to direct (optional) and removing two direct modules plus their 9 transitive ones.

## Goldens, heuristics, algorithms

**Goldens.** One golden per provider-endpoint-case: `internal/provider/testdata/<provider>/<endpoint>/<case>.{html,json,xml}`
with `<case>.golden.json` (normalized `[]SearchResult`). Cases: normal, empty, field missing, malformed, oversized
(body-cap), challenge page (synthetic marker only), JSON-endpoint-serving-HTML, `Retry-After` present. Recording rule:
one manual request per case through the honest client, never bulk; strip cookies/tokens (VQD → placeholder); keep status,
content type, date; where terms forbid storage (Brave), hand-author fixtures from the documented schema instead. A
repo-wide test fails if a spec or parser drifts from its goldens.

**Heuristics (all bounded, all testable):**

- Challenge markers: per-spec `markers[]`, matched with `bytes.Contains`, never regex over multi-MiB bodies; the bare
  `Please try again` marker is deleted (false positives on ordinary prose).
- Result normalisation: collapse whitespace; strip DDG ad redirects (`duckduckgo.com/y.js?`) by URL prefix; drop empty
  titles/URLs; HTML-unescape via stdlib.
- Freshness parse: shared date parser (RFC 3339, unix, `time.RFC1123Z`) used by news/videos; unknown → omit, never guess.
- Health scoring: EWMA with α = 0.3 over success and latency; a single challenge multiplies the score by 0.2; decay
  half-life 6 h. Purely observational; never probes.

**Algorithms:**

- Token bucket per provider (ceiling = min(published, configured, adaptive)); burst = 1 (0023 placeholder) until a
  provider's published burst says otherwise.
- AIMD on the adaptive ceiling: +1 per N=20 consecutive successes, halve on 429/503/challenge, floor 1, ceiling =
  published/default from spec. Never probes above the published limit.
- Circuit breaker: closed → open after 3 consecutive failures or any challenge → open for backoff step (5 m → 15 m → 1 h
  cap) → half-open where the next real user call is the probe.
- Cache key: `tool | normalize(query) | freshness | locale | max_results bucket(5/10/25/50)`; normalize = case-fold,
  `strings.Fields` collapse, news phrase-strip (existing `prepareNewsQuery`). Serve a larger cached page for a smaller
  request.
- Singleflight on the same key for cache fill and VQD.
- Retry policy: only transport errors and 503, at most once, only inside the call budget; never 403/429/challenge.
- Backoff storage: absolute unix timestamp in `backoff:<provider>`; all workers check it before dispatch.

## Rate-limit and concurrency research summary (delta vs 0023)

- Brave's limiter is per-subscription, 1-second sliding window, monthly quota on some plans, headers on every response,
  shared across all keys of a subscription (source above). Implication: the engine's client-side ceiling for Brave must be
  ≤ the plan's per-second limit, and the monthly quota should live in the spec as data with a counter in BuntDB
  (`quota:brave:<month>`) — best-effort, since Brave does not expose quota introspection beyond the headers.
- `Retry-After` supports HTTP-date; today's `retryDelay` reads only `delay-seconds` (`internal/engine/http_helpers.go:33-42`). Fix both forms.
- The `RateLimit` draft is not final but is implemented by Brave-class APIs; parse it, prefer `Retry-After` when both exist.
- No provider found publishes anything for DuckDuckGo; the engines and open-source clients converge on "be slow and back
  off fast". Keep 1 req / 2 s, burst 1, as the default and make it data, not code.
- `Retry-After` MUST NOT be sent by us and is advisory only; treat 429 as non-cacheable (RFC 6585 §4).

## Performance notes (stdlib only)

- Drop `x/net/http2.ConfigureTransport`; keep `ForceAttemptHTTP2` (Go 1.27 behaviour already prefers H2) — deletes a
  dependency edge, not a feature.
- Add `ResponseHeaderTimeout` 10 s; `MaxConnsPerHost` = provider ceiling; keep `MaxIdleConns(PerHost)`, `IdleConnTimeout`.
- JSON endpoints: `json.NewDecoder` over `io.LimitReader` (1 MiB), streaming, no intermediate 10 MiB buffer.
- Marker scan on raw bytes; compile all patterns once at package init.
- Result cache lookup before any network; hot path is one BuntDB `Get`.
- Race rule: limiter, breaker, cache and BuntDB counters under `-race -count=50` in CI (fleet rule).
- Expected wins: fewer wakeups (no 500 ms stagger; dispatch gated by bucket), fewer bytes (conditional requests, cache),
  fewer allocations (streaming decode, no string copies for detection). No new benchmark was run for this report; the PLAN
  must add `Benchmark*` for parse+route before optimizing further.

## Findings on "external dependencies requiring host installs"

Removing the browser path (0023 item 1) removes the only host-level installs: the Playwright driver and ~1.1 GB of
browsers under the user cache. What remains after the refactor is Go modules only — fetched by `go build`, pinned by
`go.mod`/`go.sum`, auditable in CI. Open Library's published 3 req/s allowance and Brave's header-driven 50 req/s are
runtime configurations, not installs. Recommendation: after removal, CI gains a step asserting the binary builds with
`CGO_ENABLED=0` and runs `identity` and `serve --help` on a clean runner with no network — the true "nothing to install"
proof.

## Proposed record breakdown

Proposals only; numbers from `scripts/check_records.py --next` at write time. Continue 0023's sequence; do not renumber.

| # | Pair (slug) | Decides | Depends on | Size |
| :-- | :--- | :--- | :--- | :--- |
| 1 | `engagement-engine-honesty-boundary` | accept this report's scope; name the engine; forbid solve/forge/rotate features permanently | none | XS |
| 2 | `drop-the-browser-and-send-one-honest-user-agent` (0023 #1) | as 0023 | 1 | S–M |
| 3 | `back-off-and-fail-over-with-unified-retry-after` | both Retry-After forms, 429/503 handling, breaker, isError shape | 2 | M |
| 4 | `store-provider-limits-and-state-in-buntdb` (0023 #3) | key scheme, limiter (stdlib vs x/time/rate), AIMD, per-provider jars, `ua:*` purge | 3 | M |
| 5 | `describe-providers-in-schema-files` (0023 #4) | provider.schema.json + specs + executor; go-schemagen wide profile (record in that repo) | go-schemagen release | L |
| 6 | `add-keyed-providers-brave-mojeek-marginalia` | specs, env-secret names, storage-term-aware caching (Brave zero-TTL), quota counter | 5, 4 | M |
| 7 | `cache-and-coalesce-search-results` (0023 #6) | cache keys, TTLs, singleflight, transport tuning, conditional requests | 4 | S–M |
| 8 | `obey-robots-txt-in-fetch-url` (0023 #7) | RFC 9309 matcher + tests; per-provider jars only; 403 handling | 2 | S–M |
| 9 | `record-provider-goldens-and-conformance-tests` (0023 #8) | corpus, recording procedure, generated conformance tests | 5 | M |
| 10 | `retire-google-and-bing-html-legs` | drop Google/Bing web+image HTML; keep Bing News RSS | 3 | S |

0020's news and schema phases interleave with items 3 and 5.

## Open questions for the owner

1. DuckDuckGo `i.js`/`news.js`/`v.js` under its `robots.txt`: best-effort with honest UA, or web-interface-only?
2. Confirm retirement of the Google and Bing web/image HTML legs.
3. Default limiter when a provider publishes nothing: 1 req / 2 s, burst 1 — confirm.
4. Result-cache TTL for DuckDuckGo (terms silent): 10 min placeholder, or zero until the owner rules?
5. Should a keyed provider (Brave) lead the chain when its key is set, or stay behind DuckDuckGo?
6. `x/time/rate` promotion vs ~40-line stdlib limiter.
7. SearXNG: document as opt-in (URL in config) or leave out entirely for "self-contained" purity?
8. Should `fetch_url` obey `robots.txt`? (Recommended: yes, and say so in the error.)

## Method notes and limits of this report

- No code was changed; this is a report. Numbers like the 500 ms stagger, the 5-minute VQD TTL and the 10-minute cache
  placeholder are today's values or 0023's placeholders, not DuckDuckGo commitments.
- The search tool used for research blends sources; every load-bearing claim above is tied to a primary page read on
  2026-12-26, quoted or paraphrased with its URL. Where nothing is published (DuckDuckGo limits), the report says so
  rather than inventing a figure.
- Web research cannot observe what DuckDuckGo serves to a high-volume client; all challenge behaviour is as recorded in
  this repository at `ee8380a` plus the challenge-marker literature, not a live probe.
- 0023 remains the authority for anything it documented in detail; this report supersedes nothing.
