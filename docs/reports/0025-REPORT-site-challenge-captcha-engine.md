---
date: 2026-12-26
kind: report
grounded-at: "ee8380a"
---

# Site challenge and CAPTCHA engine: comprehensive research, owner rulings, schema, BuntDB, and algorithms

This report records what was observed and researched, and incorporates the owner's eight rulings of 2026-12-26 as **design inputs** for future
MADR and PLAN records. It decides nothing on its own and changes no production code, dependency, test, or configuration. Every recommendation in
it needs a MADR and PLAN before implementation (`AGENTS.md` / `CLAUDE.md` rules).

This report replaces the earlier version of `0025-REPORT-site-challenge-captcha-engine.md` at the same number and slug, and extends
[0023-REPORT-self-contained-provider-engine.md](0023-REPORT-self-contained-provider-engine.md) and
[0024-REPORT-engagement-engine.md](0024-REPORT-engagement-engine.md). Where the owner has now ruled differently from `0023-REPORT-self-contained-provider-engine.md`,
`0024-REPORT-engagement-engine.md`, or this report's
earlier revision (for example on browser removal, profile rotation, generator base, and scope), the owner's rulings below are stated plainly
alongside the technical risks and the records that a future MADR must amend.

## Scope, method, and corrections

Evidence labels used throughout:

- **Repo fact:** read in this repository at commit `ee8380a` (`main`), cited as `file:line`. The tree was already dirty before this work:
  `docs/README.md` modified (index row 0024) and `docs/reports/0024-REPORT-engagement-engine.md` untracked. Both are preserved untouched except
  appending this report's index row 0025 to `docs/README.md`.
- **Official docs:** vendor or provider documentation pages read directly on **2026-12-26**, cited by URL.
- **Upstream source:** source files read from public repositories on **2026-12-26**, cited by repository, path, and branch/commit where known.
- **Community observation:** issue or PR comments and user-reported measurements; never treated as provider specifications.
- **Scratch experiment:** local read-only/throwaway code executed under `/tmp` outside both repositories. Nothing in `acp-go-sdk2`,
  `go-schemagen`, or this repository was modified by experiments.
- **Proposal:** recommended design, numbers, TTLs, and defaults for future MADR/PLAN records. Numbers labelled placeholder are not provider facts.

Method notes and disclosures:

- Go stdlib internals cite `$(go env GOROOT)/src/...` for the installed Go `1.27.5` toolchain (`go.mod:3` declares `go 1.27.5`). No real-machine
  paths or account names appear in this file.
- GitHub metadata (stars, licence SPDX string, last push) comes from the GitHub REST API read on **2026-12-26** and is a point-in-time snapshot.
- Web research used the MCP search service plus direct GET requests for public documentation pages, `robots.txt` files, and `go.mod`/README/source
  files. Direct GET requests to `https://duckduckgo.com` were limited to `https://duckduckgo.com/robots.txt` (and `html.duckduckgo.com/robots.txt`)
  and two documentation lookups of `https://duckduckgo.com/api` (which served HTML pages titled `api at DuckDuckGo` rather than API docs).
  **No CAPTCHA submission, token replay, clearance-cookie replay, or rate-limit/concurrency stress probe was sent to any provider.** Real VQD values
  present in those two HTML responses were redacted before analysis and are never reproduced here.
- Local tests run read-only on this tree: `go test ./internal/engine ./internal/store` passed on 2026-12-26 (`engine` 28.855s, `store` 0.342s).
- Local sibling repositories inspected read-only: `acp-go-sdk2` (HEAD `a315363`, 2026-12-23) and `go-schemagen` (HEAD `5f91c74`, 2026-12-24, dirty
  working tree with uncommitted generator packages). Cited by repository and relative filename per `AGENTS.md`.

Corrections to earlier statements in `0023-REPORT-self-contained-provider-engine.md` and `0024-REPORT-engagement-engine.md` and this report's first revision:

1. **go-schemagen engine code exists locally as uncommitted work.** Its `README.md:6` still says the module "holds the module itself, its gates
   and CI, and no engine code yet", and its last commit `5f91c74` predates that work, **but** its working tree contains untracked `model/`, `load/`,
   `emit/`, `output/`, `enginetest/` and `internal/` packages. That is active, uncommitted, untagged code — usable to understand direction, not a
   pinned dependency.
2. **`go-schemagen` has two different profiles.** The narrow profile that refuses `minimum`, `maximum`, `default`, and `pattern` is its **default
   LLM tool-schema output profile** (`0001-MADR-shared-go-stdlib-schema-generator.md` in `go-schemagen`, row S25, lines 293–350). Its MADR's **engine keyword policy** supports `minimum`/`maximum`
   (line 178), `pattern` with restrictions (line 181), and explicitly allows wider named adopter profiles (lines 352–355: an adopter plug-in
   declares its targets and never exceeds the engine keyword policy). The provider-spec schema is a Go data-structure schema, not a published LLM
   tool input schema, so it never needs to fit the narrow LLM tool profile — today or after migration.
3. **Even so, the uncommitted `go-schemagen` lift does not yet implement `pattern` or `maxLength`.** Its untracked `model/keywords.go` is nearly
   identical to `acp-go-sdk2` `cmd/generate/internal/model/keywords.go` and lists `minimum`, `maximum`, `minLength`, `minItems` (`1` only), `default`,
   and `if`/`then` (marked Validate in map, refused by model in `acp-go-sdk2`) — but no `pattern` or `maxLength` key yet. The migration-safe schema
   subset in section 12 is built from keywords verified in **both** trees, with regex strings stored as ordinary `string` property values.

## 1. Owner rulings (2026-12-26) and their design consequences

The owner gave eight decisions on top of the first version of `0025-REPORT-site-challenge-captcha-engine.md`. They are recorded verbatim in substance and mapped to concrete
architecture. They are **owner rulings for future MADR/PLAN authoring**, not implemented code.

| Ruling | Owner decision (substance) | Consequences for design and required record amendments |
| :--- | :--- | :--- |
| **O1 — Dependency tier** | Choose **L1**: pure-Go Go modules with idiomatic `net/http` and no external dependencies requiring host installs (no browser, driver, Tesseract, Node, or cgo library). BuntDB is at our disposal. | Engine compiles with `CGO_ENABLED=0` into one static binary and runs on a clean host with no browser or OCR binary. Non-stdlib pure-Go Go modules (BuntDB, `x/net/html`, goquery, cascadia, optionally `goja` or a pure-Go TLS profile module) are allowed **only** when named in a MADR (`AGENTS.md` dependency rule). L2 browser drivers and cgo OCR are excluded permanently. |
| **O2 — Target scope** | "All sites supported by the mcp server." | Provider spec catalog must cover every site the server calls today: DuckDuckGo (web, images, news, videos, plus its official HTML/Lite/no-AI/safe endpoints), Google (web, image, current news leg), Bing (web HTML, image HTML, plus Bing News RSS per accepted `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`), and Open Library. `fetch_url` fetches arbitrary caller URLs, so it gets a separate generic **fetch policy profile** (no shared search cookies/tokens across arbitrary origins). Optional official keyed alternatives (Web IQ, Google CSE for existing customers only) are evaluated in section 4 and kept separate from scraping specs. |
| **O3 — No external solver; innovative native solutions** | No external CAPTCHA solver service or solver SDK API calls. Come up with highly innovative, creative, effective native solutions. | No `2captcha-go`, `capsolver-go`, or external HTTP solver endpoints. Native resolution focuses on: multi-source VQD/CSRF/flow-token lifecycle, server-rendered form replay, meta-refresh and HTTP `Refresh` header following, Anubis SHA-256 PoW and Anubis timed meta-refresh, HTML consent/cookie preference flows, honeypot-aware form completion, inline SVG `<text>` captcha parsing plus safe arithmetic evaluation, and an opt-in sandboxed `goja` pure-JS computation runner for non-attestation puzzles. For commercial risk-attestation tokens (reCAPTCHA v3 scores, Turnstile non-interactive attestation, Kasada/Akamai sensor telemetry), native L1 has no honest universal solver — the engine maximizes non-triggering request/flow fidelity, native token/session protocols, endpoint pivoting, adaptive persona strategy, and friendly backoff/failover instead of faking tokens. |
| **O4 — Both profile rotation modes** | Implement **per-search rotation** and **session-sticky profiles across sessions**, depending on site responses. Try sticky-session profiles first and fall back to per-search rotation when blocked; save session state to BuntDB. | Spec supports `mode: session_sticky_profile` and `mode: per_search_rotation` plus `policy.mode_policy: adaptive_sticky_then_per_search` (initial mode sticky, automatic transition to per-search on profile-scoped blocks, hysteresis cooldown before returning to sticky). Implemented with **Persona Lanes** (an atomic bundle of profile + cookie jar namespace + token scope) so rotating a UA/profile never replays another profile's VQD or UA-bound clearance cookie. Selection uses a non-repeating shuffle-bag cycle with BuntDB-persisted cursor and block-scope attribution (profile vs endpoint vs egress IP) so rotation does not storm an IP-level block. Risks (SearXNG PR #5931 retraction, VQD-UA binding, TLS/HTTP2 mismatch) are documented in sections 7 and 8 and mitigated by lane isolation and rotation limits. |
| **O5 — Remove browser entirely** | Remove the browser path entirely. Only Go-native solutions and tooling in the MCP server. | Delete `internal/engine/playwright.go`, `playwrightFetch` seam and `browserFetch` on `SearchEngine`, all `browserFetch` fallbacks in `web.go` and `fetch.go`, and `go.mod` direct requirements `mxschmitt/playwright-go` and `go-rod/stealth` (plus transitive `go-rod/rod` and its modules when unreferenced). `playwright.Install()` runtime downloads disappear. Requires a MADR superseding `0004-MADR-move-playwright-to-maintained-module.md` and amending `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` fallback behaviour, plus docs (`docs/architecture.md`, guides, tool descriptions) and tests (`hardening_test.go`, `playwright_test.go`, `client_test.go`). |
| **O6 — Optimal endpoints, pivoting, state in BuntDB** | Prefer optimal endpoints; engine determines best endpoint and pivots if necessary. Save all state discovery and session facts to BuntDB for the life of the session, or with a 24h TTL for some data. | Each provider spec declares multiple full **EndpointSpec** variants (each with its own request, headers, token binding, response parser, selectors, and pagination — pivoting switches the whole spec, never just a URL). Engine ranks endpoints by utility (success EWMA, challenge rate, latency EWMA, locale/freshness fit, token availability) and discovers canonical endpoints from responses (`link#deep_preload_link` `d.js` URL, `<meta http-equiv="refresh">`, post-redirect final URL). Session-scoped items use **session-lifetime TTL** (defined in §11 because MCP has no `session/close` RPC); discovery/metric items use explicit **24h TTL** (or fixed shorter window where stated). Pivot never bypasses an explicit server `Retry-After` or global IP cooldown. |
| **O7 — Interim generator from acp-go-sdk2, then go-schemagen** | Base generator core on what is in `~/gitrepos/acp-go-sdk2` now; migrate to `go-schemagen` once it is in place. | Use `acp-go-sdk2/cmd/generate` (stdlib-only nested Go module, Apache-2.0) as base. Empirical scratch tests proved what must be adapted (`sdkPackage` hardcoded `"acp"`, RPC `agent_gen.go`/`client_gen.go` always emitted, small runtime shim needed, `additionalProperties: false` not enforced by generated unmarshal, `default` must not coexist with `required`, only `$defs` in `schema.json`). Interim integration: copy-with-provenance into `internal/specgen` with provenance pin, attribution, strict-key pre-validation, and semantic validation layer, invoked by `go generate`. Schema files written to the **common keyword subset** of `acp-go-sdk2` and `go-schemagen` engine policy. Migration swaps generator to `go-schemagen` after a tagged/stable release, gated on **differential validation parity tests** over all golden specs. Must amend or scope `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` row O1b if its planned `TestSchemagenUsesSharedBase` forbids a repo-local generator indiscriminately (that row O1b targeted *tool* schemas; keep tool schemas on the path in `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`). |
| **O8 — Friendly limits, exponential backoff, status intelligence** | Be friendly: limit concurrency, exponential backoffs, return-code intelligence (`404` vs `429` vs `505`, etc.), dynamic engine response via heuristics/algorithms so the server "understands" return codes and takes appropriate action, or logs failures and reasons. | Dedicated status-and-error decision layer (§10): status is combined with `Content-Type`, provider scope, body error schema (Web IQ `errorCode`/`errorCategory`/`retryAfter`, JSON vs HTML), and response headers. Non-standard codes are **provider-scoped** (Web IQ `202` = live crawl pending, `520` = content processing failure, vs DDG `202` anomaly vs Cloudflare `520` origin error). `505` pins endpoint transport to HTTP/1.1 and retries once. Exponential backoff with full jitter, `Retry-After` (HTTP header both forms + vendor headers + Web IQ JSON `"60s"` duration or ISO timestamp) stored as absolute timestamps in BuntDB. Hard per-call request budget prevents nested retry explosions. Structured `slog` JSON logs flow to stderr and the existing in-memory log buffer (`serve.go:70`) read by `get_internal_logs`, and compact decision/status records persist in BuntDB with 24h TTL. |

### Cross-record conflicts a MADR must explicitly resolve (before any code change)

- **Playwright and rotation vs `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md`:** `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` and its tests (`hardening_test.go:35-68`)
   pin the Playwright fallback on DDG 202 challenge; O5 removes it. Cookie and UA hardening tests from `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` and
   `useragent_test.go`, `health_captcha_test.go`,
  `client_test.go:36-49` pin UA rotation/blacklist behaviour that this design replaces with Persona Lanes (or honest Open Library UA on books).
  New MADRs must list and rewrite those tests rather than leaving contradictory tests failing.
- **Tool schemas and generator vs `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`:**
  `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` row O1b (`:728-738`,
  `:881`) decided tool schemas use `go-schemagen` and no private `cmd/` generator for them, and row G1 binds tool-schema migration to `go-schemagen`
  adoption in `go-mcp-lib` (row X5, `:890`). Interim `internal/specgen` generates **only** engine/provider-spec data structs, not MCP `inputSchema`
  files. Its MADR must state that separation and amend the scope of `TestSchemagenUsesSharedBase` if that test from
  `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` checks for any local generator
  package or `//go:generate` directive in the repo.
- **Google News and Bing News RSS:** code today still runs a Google `tbm=nws` leg (`internal/engine/news.go:35-40`);
  `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` (accepted) replaces
  Google News with Bing News RSS and has no PLAN merged yet. Specs should describe both the currently deployed legs (O2 scope) and the target in
  `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`
  leg (`bing_news_rss` endpoint spec) so implementing the engine can land alongside or after phases in
  `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` without inventing a third direction.

## 2. What L1 means concretely for `go.mod` and runtime

L1 means: the final binary is pure Go (`CGO_ENABLED=0`), needs **no host-installed binary, browser, Node runtime, Tesseract shared library, or
WebDriver**, makes **no external CAPTCHA-solver API calls**, and keeps default transport idiomatic `net/http`.

Three shades of L1 dependency choice remain (all need a MADR per `AGENTS.md` before adding to `go.mod`):

| L1 slice | Modules involved | Browser/cgo? | Trade-off |
| :--- | :--- | :--- | :--- |
| **L1-core (zero new Go modules)** | Existing `net/http` + existing `buntdb` (direct), `goquery` + `cascadia` (direct/indirect), `golang.org/x/net/html` and `publicsuffix` (`x/net` direct), `golang.org/x/sync/singleflight` (direct), stdlib `encoding/json`, `encoding/xml`, `crypto/sha256`, `compress/gzip` | None | Preferred baseline. Delivers all non-solver capabilities, token/form engine, PoW, meta refresh, status engine, BuntDB, specs, profile lanes, endpoint pivot. |
| **L1-js (one optional module family, MADR required)** | `github.com/dop251/goja` (`go.mod` pulls `Masterminds/semver/v3`, `dlclark/regexp2/v2`, `goja_nodejs`, `go-sourcemap`, `goccy/go-yaml`, `google/pprof`, `x/text` — several are needed only by tests or nodejs bridge but still enter module graph) | None (pure Go JS interpreter, no browser APIs) | Only needed if `js_computation_sandbox` action is enabled for pure computation JS puzzles. Off by default until MADR. |
| **L1-tls-profile (optional pure-Go TLS/HTTP profile transport, MADR required)** | Either `imroc/req/v3` + `refraction-networking/utls` (plus `brotli`, `klauspost/compress`, `quic-go` etc.) **or** `bogdanfinn/tls-client` + `bogdanfinn/fhttp` + forks | None in code, but heavy module additions and non-stdlib types | Can align ClientHello JA4 / HTTP header order with a browser profile better than stdlib `net/http`. Section 5.4 proves why stdlib `net/http` type and cookie interfaces do not drop in directly. Recommend isolating behind the engine's `HTTPDoer` interface and benchmarking separately — never silently mixing profiles. |

Removed modules after O5 (`0023-REPORT-self-contained-provider-engine.md` measured 11 modules leaving the compiled graph when Playwright and `go-rod/stealth` were removed):

- Direct: `github.com/mxschmitt/playwright-go`, `github.com/go-rod/stealth`.
- Transitive from those trees: `github.com/go-rod/rod` (already in `go.mod:27` indirect), `github.com/ysmood/{fetchup,goob,got,gson,leakless}`,
  `github.com/deckarep/golang-set/v2`, `github.com/go-stack/stack`, `go.mongodb.org/mongo-driver` (`0023-REPORT-self-contained-provider-engine.md` §1 measured 50 compiled modules today -> 39 after).
- Any removal must update `go.mod` and `go.sum` in the same commit (`AGENTS.md` lockfile rule), and a test must verify with `go list -deps` that
  neither `playwright-go` nor `go-rod` appears in the server binary's package graph.

## 3. Complete current-tree audit (facts at `ee8380a`)

Beyond `0023-REPORT-self-contained-provider-engine.md` findings, the second pass checked every provider file and stdlib cookie/transport behaviour. All items below remain present at `ee8380a`.

### 3.1 Challenge detection and Playwright path (removal per O5)

- `internal/engine/captcha.go:13-64` classifies five `ChallengeType` values from string substrings. It misses `cf-mitigated` header, `Refresh` header,
  `form#challenge-form`, `form[action*='anomaly']`, `input[name='challenge']`, iframe/script hosts parsed by URL, hCaptcha, reCAPTCHA v3 script-only
  scoring pages, DataDome `captcha-delivery.com`, Akamai `_abck` sensor interstitials, PerimeterX/HUMAN, Kasada `x-kpsdk-*`, GeeTest, Arkose, AWS WAF,
  and Google's `noscript` `/httpservice/retry/enablejs` soft block.
- `captcha.go:37` includes `"Please try again"` — ordinary prose. `detectDDGChallenge` is applied to arbitrary `fetch_url` previews (`fetch.go:137`).
- `fetch.go:139-148` sends **every** `fetch_url` HTTP 403 to Playwright; on Playwright success it overwrites `StatusCode = 200` and
  `Content-Type = text/html` and deletes `Content-Length`, losing the original response metadata.
- `web.go:69-88` runs browser fallback on DDG 202+challenge and 200+challenge and **does not re-classify** the returned Playwright HTML before
  parsing. `playwright.go:192-197` sleeps a fixed 5s and captures `page.Content()` regardless of whether challenge completed.
- `playwright.go:142` calls `e.store.GetUA(targetURL)` with the full URL (creating `ua:current:https://...` BuntDB keys per distinct URL string,
  1h TTL each — unbounded key cardinality). `playwright.go:121-150` hardcodes headless Chromium, viewport `1920x1080`, `en-US`, `America/New_York`,
  dark color scheme. `playwright.go:159-161` injects `go-rod/stealth` JS (module `stealth v0.4.9` last pushed 2024-03-28, MIT) into Playwright.
- `playwright.go:204-229` copies browser cookies into the shared BuntDB jar without recording which UA or profile obtained them.

### 3.2 VQD flow and extraction (`client.go`, `store/vqd.go`)

- `vqdPatterns` (`client.go:22-28`) has `vqd=([^&]+)` unbounded at the right end: on script `vqd=expr; ...` without a nearby `&` it captures code and
  markup up to the next `&` or end of a multi-MiB body. None of the patterns extracts `<input name="vqd" value="...">` where attribute order puts
  `value` before `name`, and none extracts the `vqd` URL query parameter from `<link id="deep_preload_link" ... href="...d.js?...&vqd=...">` (§4.1.4).
- `store/vqd.go` has **no `DeleteVQD`**. `image.go:51-54`, `news.go:87-90`, and `video.go:51-54` detect challenge/HTML and return
  `ErrCAPTCHADetected` without invalidating the cached VQD; the bad token remains cached for its 5-minute TTL.
- VQD key is `vqd:` + `base64.URLEncoding(query)` only (`vqd.go:21-23`) — omits normalised query, locale/region, safesearch, UA, and profile.
  `VQDDefaultTTL = 5 * time.Minute` (`vqd.go:16`) is unverified against any DDG spec.
- `getVQD` retries on 403, 429, and 503 (`client.go:145`) three times with `retryDelay` capped to request context deadline (`http_helpers.go:38-42`),
  ignoring HTTP-date `Retry-After` and discarding cross-call backoff. `defer reqCancel()` is inside the loop (`client.go:160`).
- `getVQD` `singleflight` key is raw `query` (`client.go:120`), so two callers with different locales/profiles share the same in-flight token fetch.

### 3.3 Cookie jar defects (`internal/store/cookies.go`)

Eight defects verified against stdlib `net/http/cookiejar/jar.go` and `net/http/cookie.go`:

1. `cookieKey(domain, name, hostOnly)` omits `Path` (`cookies.go:74-82`) — same name+domain cookies on different paths overwrite/delete each other
   (RFC 6265 §5.3 uniqueness is name/domain/path).
2. Missing cookie `Path` is stored as `""`, and `pathMatch` returns `true` for `cookiePath == ""` (`cookies.go:131-133`) — cookie from `/a/b/login`
   without Path is sent to `/` and everywhere, instead of default-path `/a` per RFC 6265 §5.1.4 (stdlib `defaultPath`, `jar.go:411-422`).
3. Session cookies (`Expires` zero) get persistent `cookieMaxTTL = 24h` (`cookies.go:20,187-193`), surviving process restart.
4. `Cookies` returns cookies in domain-bucket scan order (`cookies.go:214-264`), not longest-path first then creation order (RFC 6265 §5.4;
   stdlib sorts at `jar.go:248`).
5. `mapPlaywrightCookie` copies browser `Domain` string into `http.Cookie.Domain` (`playwright.go:79-105`), and `SetCookies` computes
   `hostOnly := sc.Domain == ""` (`cookies.go:168`) — so imported browser host-only cookies become domain cookies shared with subdomains.
6. SameSite cannot be enforced via `http.CookieJar` (`Cookies(u *url.URL)` has no HTTP method, top-level navigation flag, or site-for-cookies
   context), and `toHTTPCookie` rewrites `SameSiteDefaultMode` (0) to Lax (`cookies.go:41-44`), losing the distinction on round trip.
7. Positive `Max-Age` without `Expires` gets 24h TTL: Go's cookie parser leaves `c.Expires` zero and sets `c.MaxAge` seconds, while `cookies.go:187-193`
   computes persistent TTL only from `c.Expires` — so `Max-Age=30` persists for 24 hours instead of 30 seconds (RFC 6265 §4.1.2.2 precedence).
8. Jar is global to the single `http.Client` across DDG, Google, Bing, Open Library, and arbitrary `fetch_url` hosts (`client.go:58-78`).

Strengths to keep: public-suffix rejection (`cookies.go:122-127`), domain-match validation, `Secure` on non-HTTPS filtering (`:242-245`), atomic
BuntDB `Update` transaction for writes, `0600` chmod after open (`store.go:57-59` — tighten to create-time `0600` or umask in future hardening).

### 3.4 User-Agent rotation and health/runner defects

- `defaultUAPool` (`store/useragent.go:36-70`) has 22 UAs: Chrome 128–132, Firefox 128/132/133 (+ESR 128), Edge 130/131, Safari 18.1/18.2. For age
  context, uTLS's current README states `HelloChrome_Auto` selects `HelloChrome_155` (read 2026-12-26).
- `GetUA(provider string)` keys on caller string; `newRequest` passes hostname (`client.go:105-106`), `recordCAPTCHA` passes host or URL depending on
  caller, `fetchWithPlaywright` passes full URL (`playwright.go:142`).
- UA blacklist key `ua:blacklist:<sha256-prefix>` (`useragent.go:164`) is **global across all sites**, so a CAPTCHA on one host blacklists that UA
  everywhere. If every pool UA is blacklisted, `GetUA` falls back to `shuffled[0]` which may itself be blacklisted (`useragent.go:138`).
- `GetUA` logs `selected[:40]+"..."` (`useragent.go:157`) — a custom pool entry shorter than 40 bytes would panic with slice bounds out of range.
- `recordCAPTCHA` blacklists the UA (`health.go:53-62`) while leaving its UA-bound cookies in the shared jar — guaranteed clearance mismatch.
- `runner.go` issues:
  - `recordProviderResult` (`:49-55`) counts `len(data) == 0` with `err == nil` as failure.
  - `filterHealthyProviders` (`:42-45`) tries **all** unhealthy providers when every provider is marked unhealthy — defeats the circuit breaker.
  - Early `return merged, nil` on `done` (`:137-138`) triggers deferred `cancel()`, and cancelled slower providers then record `RecordFailure`
    through `recordProviderResult` (`:98-100`) — a fast success penalises slower providers' health. Caller `context.Canceled` is never filtered.
  - Fixed 500ms `staggerDelay` (`:13-17,93`) sleeps before each provider launch; it is not a sustained per-provider rate limit.
  - Transport `MaxIdleConnsPerHost: 20` (`client.go:63`) is idle pool capacity, not a cap on live connections; `MaxConnsPerHost` is unset (0 = unlimited),
    and `ResponseHeaderTimeout` is unset.

### 3.5 Provider endpoints and parsers — concrete gaps

| Provider code | Current behaviour (file:line) | Gap vs observed/upstream protocols |
| :--- | :--- | :--- |
| DDG web (`web.go:42-115`) | `POST https://html.duckduckgo.com/html` (no trailing slash), form `q` and `b=""`, `Content-Type` form, hardcoded `Referer: https://html.duckduckgo.com/`; selectors `.web-result`, `.result__title`, `.result__a`, `.result__snippet`. | Only `.web-result` HTML layout — misses JS SERP `article[data-testid='result']` and other variants if pointed at root URL. Ad filter only drops absolute `https://duckduckgo.com/y.js?` prefix — relative `/y.js?...` ad links pass. No `/l/?uddg=` redirect unwrapping (`grep` found no `uddg` handling in `internal/`). Hardcodes `kl` absent and ignores locale/safesearch. |
| DDG VQD source (`client.go:133-141`) | `GET https://duckduckgo.com?q=<query>` (root path, query param `q`). | Upstream SearXNG extra engine uses `https://duckduckgo.com/?q=...&iar=images&t=h_` (`duckduckgo_extra.py:54-67`); current works for `vqd="..."` JS config when served (observed in curl-UA fetch) but misses DOM `<link>` preload URL and `<input name=vqd>`. |
| DDG images (`image.go:38-43`) | `GET i.js` with hardcoded `l=us-en`, `p=1`, `o=json`, `q`, `vqd`; `Referer` only. | No `kp`/`p` safesearch mapping from official `kp` values, no `ct` param (SearXNG sends `ct`, `u=bing`, `bpia=1`, `a=h_`, and cookies `ad`, `ah`, `l`), no pagination `s`, no `Sec-Fetch-*` context headers. |
| DDG news (`news.go:54-90`) | `prepareNewsQuery` strips freshness phrase into `df` for DDG and uses stripped `q` for VQD and `news.js` (`p=-1`, `noamp=1`). | `NewsSearch` passes **original unstripped query** to Google News leg (`:35-40` closure inside `runProviders(ctx, query, ...)`), so the two providers search different queries. Hardcoded `l=us-en`, `p=-1`. |
| DDG videos (`video.go:38-43`) | `GET v.js` with `l=us-en`, `p=-1`, `o=json`. | Hardcoded region/safesearch; `video.go` parses `Published` field into `SearchResult` — check `news`/`video` date parsing goldens in refactor. |
| Google (`google.go:17-94`) | `GET https://www.google.com/search?q=...&tbm=<tbm>` — sends `tbm=` even for web (`tbm == ""`). Web parser finds `div.g`, first descendant `a` href, snippets `.VwiC3b, .y67o5b, .MUF9Of`. Images parser reads `img[data-src], img[src]` thumbnails. | Legacy `div.g` misses modern Google result blocks (`div.tF2Cxc`, `div[data-hveid][data-ved]` per OpenSERP selectors). First descendant `<a>` of a container can pick a sitelink rather than the title `<a>` (`h3` `Closest("a")` is safer). No `/sorry/` final-URL check after redirects, no `enablejs` noscript soft-block detection. Image `ImageURL` receives thumbnails (`0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md` for full image records is still marked proposed at `docs/README.md:39`). |
| Bing web (`bing_web.go:19-70`) | `GET https://www.bing.com/search?q=...`, `li.b_algo`, `s.Find("a")` first link, `strings.HasPrefix(link, "http")` filter. | Accepts `https://www.bing.com/ck/a?...` tracking URLs without unwrapping `u` parameter (algorithm in §7.3). First `<a>` in `li.b_algo` vs title `h2 a` can mismatch title/link. Narrow selectors vs `#b_results > li.b_algo` main-column scoping (OpenSERP excludes carousel cards reusing `b_algo`). |
| Bing images (`bing.go:50-70`) | `GET /images/search?q=...`, `img.mimg, div.imgpt img`, returns hardcoded `Title: "Image result"` and `src`/`data-src` (thumbnails). | Misses full media URL in `a.iusc` `m` JSON attribute (`murl` field, `turl` thumbnail — selector `a.iusc` per OpenSERP and Bing markup). |
| Open Library (`books.go:21-23,55-101`) | `GET search.json` with `q`, `limit` (cap 50), `fields`, descriptive UA `mcp-server-duckduckgo (+<repo URL>)` and `OPENLIBRARY_CONTACT` support. | Returns Go `error` `"book search returned no results"` when `docs` empty (`books.go:96-98`) instead of an empty result set — makes legitimate zero-hit queries indistinguishable from failures to callers and health logic. Uses `e.Client` (shares global cookie jar) while setting its own UA. |
| `fetch_url` / `FetchContent` (`fetch.go:81-175`; `util/schema.go:69-81`) | `ValidateFetchURL` checks only `http`/`https` scheme and non-empty `u.Host`. Retries 429/503/transport errors 3 times with backoff capped to ctx. Reads 32 KiB preview, reconstructs body via `io.MultiReader`. Returns metadata-only `FetchOK` for non-HTML/text types. | **No private-IP/loopback/link-local SSRF guard** in `ValidateFetchURL` and default redirect handling does not validate redirect destination IPs — any new meta-refresh, form-resubmit, or link-resolve follower must validate every hop's destination against private ranges (with explicit allowlist for loopback/self-hosted SearXNG). Retrying 429 inside a 15s ctx instead of honouring `Retry-After` across calls is unfriendly. |

Other repo facts:

- `docs/README.md:39-40` lists `0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md` and `0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`
  as `proposed` — treat full-image URL extraction as desired
  direction but record current status accurately.
- Logging: `cmd/mcp-server-duckduckgo/serve.go:70` sets default logger to `slog.NewJSONHandler(io.MultiWriter(os.Stderr, logBuffer), nil)` — JSON logs
  go to stderr (stdout stays clean for MCP stdio per `docs/architecture.md:11-12`) and into `logBuffer`, which backs the internal logs tool. So
  structured `slog` fields are the correct O8 logging channel; BuntDB stores durable aggregates and decision state.

## 4. Official provider documentation evaluation

### 4.1 DuckDuckGo official sources

#### 4.1.1 Official help pages, terms, acceptable use, and robots (all read 2026-12-26)

| Source | Verified content (official) | Design consequence |
| :--- | :--- | :--- |
| Non-JavaScript search help page (`https://duckduckgo.com/duckduckgo-help-pages/features/non-javascript`; markdown source in `duckduckgo/duckduckgo-help-pages` repo on `master` at `_docs/features/non-javascript.md`, MIT licence repo) | "We have two non-JavaScript versions of our search results, which come up automatically for some browsers that don't work with the regular JavaScript version." Links: **HTML `https://duckduckgo.com/html`** and **Lite `https://duckduckgo.com/lite`**. Notes non-JS sites lack some features of primary JS site. | DDG officially links the root-domain `/html` and `/lite` paths (not only the `html.`/`lite.` subdomains). Provider spec should include root-domain `/html` and `/lite` plus subdomain variants as candidate endpoints, each with its own parser and redirect-canonicalisation discovery (store effective URL after redirects in BuntDB). |
| Safe Search help page (`https://duckduckgo.com/duckduckgo-help-pages/features/safe-search`, repo `_docs/features/safe-search.md`) | Official URL parameters on `duckduckgo.com` pages: **`&kp=1` (strict), `&kp=-1` (moderate — don't show explicit results), `&kp=-2` (off)**. `!safeoff` bang turns safe search off. **`safe.duckduckgo.com`** always has safe search set to strict; DNS CNAME mapping to it forces strict. | Use documented `kp` on HTML/page URLs and safe-domain endpoint variants (`safe.duckduckgo.com`) for strict safe-search specs. Do **not** confuse HTML `kp` with `i.js` `p` parameter or `p` query/cookie on form endpoints — keep explicit per-endpoint parameter names in spec (`Djarvur` puts `p` on `/html`, which is not DDG's documented HTML param). |
| `noai.duckduckgo.com` help page (`https://duckduckgo.com/duckduckgo-help-pages/ai-features/about-noaiduckduckgocom`) | Official domain where searching "works the same as search on duckduckgo.com, except all AI features are turned off and AI-generated images are filtered out of results by default": blocks Search Assist, Duck.ai, AI-generated images. | First-class endpoint host candidate in spec (`noai.duckduckgo.com` with `html` fallback path or root query) — officially supported by DDG and already noted by SearXNG (`duckduckgo.py:9`). |
| Advanced syntax help (`https://duckduckgo.com/duckduckgo-help-pages/results/syntax`) and Instant Answers help (`_docs/features/instant-answers-and-other-features.md`) | Syntax page documents advanced operators. Instant Answers help documents `!bang` syntax searching **other sites directly** (e.g. `!amazon shoes` / `!a`, `!w` Wikipedia), redirecting to external sites, and `ia` parameters (`ia=calculator`, `ia=answer` links in examples) and zero-click instant answers above results. | **Bang redirect hazard:** a query starting with `!` can make DDG redirect the HTTP client to a third-party website. SearXNG quotes bang tokens with single quotes (`quote_ddg_bangs`, `duckduckgo.py:343-356`) to prevent unintended bang redirects during search. Engine must implement `bang_policy` in spec: `quote_literal` (wrap `!token` in single quotes unless caller explicitly requested bang navigation) or `allow_bang_redirect` with per-hop public-IP SSRF validation and cross-origin header/cookie stripping. |
| Terms of Use (`https://duckduckgo.com/terms`, updated 2025-01-07 per page cited in `0023-REPORT-self-contained-provider-engine.md`) and Acceptable Use Policy (`https://duckduckgo.com/acceptable-use`) | Terms: use Services as authorized or access may be suspended; may suspend/terminate access at any time if Terms violated. AUP prohibitions include attempting to access/interfere with services "without authorization", and **"Interfere with or disrupt the integrity or performance of the services"**, plus framing/inlining portions of services in another service and violating service-specific terms. Neither page states numeric rates or a named scraping rate. | `policy.terms_notes` in spec records these facts verbatim (short quotes + URLs + `read_on`), including framing restriction and performance interference clause. Specs must enforce friendly concurrency/rate caps and backoff (O8) and never hammer. |
| `robots.txt` (fetched `https://duckduckgo.com/robots.txt` and `https://html.duckduckgo.com/robots.txt` on 2026-12-26) | `duckduckgo.com` group `*`: `Disallow: /lite`, `Disallow: /html`, `Disallow: /*?`, `Allow: /?*` (comment explicitly says allow root `?q=` SERP, allow wins on tie per Google/Bing least-restrictive rule), plus `Allow: /search.html` and disallows for `/chrome_newtab`, `/email/` with specific allows; sitemaps listed. `html.duckduckgo.com/robots.txt`: `User-agent: *`, `Allow: /`, comment says all paths crawled so `noindex` tags are respected. | Tension is real and documented: official help links `duckduckgo.com/html` and `duckduckgo.com/lite` while `robots.txt` disallows those paths; `robots.txt` allows root `/?q=...` and `html.duckduckgo.com` allows `/`. Under RFC 9309 longest-match (§2.2.2), `Allow: /?*` beats `Disallow: /*?` on root `/?q=` (length 3 vs 3 -> allow wins tie) and disallows `/i.js?...`, `/news.js?...`, `/v.js?...`. Store robots rule facts per host/path in spec `policy.robots_facts` and BuntDB `robots` cache. Under O2/O6, engine applies `robots_policy` chosen in owner config (default per provider in spec), never silently hiding the rule status. |
| `https://duckduckgo.com/api` lookup (fetched twice 2026-12-26 for official API docs) | Both returned HTML documents titled `api at DuckDuckGo` (one a JS-driven SERP shell with `<meta http-equiv="refresh" content="0;URL=/html?q=api">`, one with preload link) — **not** an Instant Answer API documentation page. | Do not cite `duckduckgo.com/api` as live official Instant Answer docs. `api.duckduckgo.com` Instant Answer endpoint exists and returns JSON Abstract/Answer/Definition/Infobox/RelatedTopics/Results (`0023-REPORT-self-contained-provider-engine.md`; SearXNG notes official API docs no longer maintained), and `format=json`, `no_html`, `skip_disambig` parameters are widely used by clients — label them **unofficially documented / client-observed** in specs, and treat Instant Answer as supplemental answers only, never full web result lists. |

#### 4.1.2 Direct HTML observations of DDG responses (2026-12-26 doc fetches; tokens redacted)

Two GETs of `https://duckduckgo.com/api` returned normal non-CAPTCHA HTML pages (`<title>api at DuckDuckGo</title>`, no `anomaly-modal`):

- Browser-UA response (`official/ddg_api_page.html` in scratch, 34 KB): contained
  `<link id="deep_preload_link" rel="preload" as="script" href="https://links.duckduckgo.com/d.js?q=api&t=D&l=us-en&s=0&ct=US&vqd=<REDACTED>&bing_market=en-US&...">`
  and `<meta name="referrer" content="origin">`, `<meta name="robots" content="noindex,nofollow">`, and
  `<meta http-equiv="refresh" content="0;URL=/html?q=api">`. The `d.js` URL also carried `perf_id`, `parent_perf_id`, `journey_id`, `bing_market`, `ct`,
  and experiment params (`biaexp`, `litexp`, etc.). It did **not** contain `<input name="vqd">` or `.web-result` markup.
- Curl-UA response (28 KB): a client-rendered JS shell loading `/dist/wpm.main.<hash>.js` as `type="module"`, with inline JS configuration
  containing `vqd="4-..."` (double-quoted), `locale="en_US"`, `rl="us-en"`, `df=""`, `iar=""`, `safe_ddg=0`, `perf_id="..."`, `parent_perf_id="..."` —
  and **no `.web-result` elements** in the initial HTML body.

Engineering conclusions (high value for native Go design):

1. **Three clean native VQD sources exist without regex hacks:**
   - **DOM `<input name="vqd">` `value` attribute** on no-JS HTML forms (SearXNG uses XPath `//input[@name="vqd"]/@value`, `duckduckgo.py:468-479`).
   - **URL query parameter `vqd` on `<link>` preload URL:** CSS selector `link#deep_preload_link[href*="d.js"]` (fallback `link[href*="/d.js"]`), read
     `href` attr, `url.Parse(href)`, `u.Query().Get("vqd")` — gives percent-decoded token automatically, zero regex parsing. Validate token charset
     and length (`^[A-Za-z0-9._-]{4,512}$` — observed tokens contain digits, hyphens, dots, and underscores after `4-` prefix; allow broad safe token
     charset `[A-Za-z0-9._-]` bounded at 512 chars, no quotes/spaces/HTML delimiters).
   - **Bounded script assignment regex:** `vqd\s*=\s*"([A-Za-z0-9._-]{4,512})"` and single-quote variant, replacing greedy `vqd=([^&]+)`. The strict
     character class prevents capturing code/markup and handles tokens containing dots/hyphens.
2. **`link#deep_preload_link` `href` is server-issued flow state.** It already contains DDG's chosen `l`, `ct`, `s`, `t`, `vqd`, and session/perf
   identifiers. Rather than hand-constructing every `d.js` parameter (and inventing `perf_id`), the spec can support a **`url_from_dom_link` step
   template**: extract the `<link>` `href` URL itself as a flow URL (resolve relative via `url.ResolveReference`), optionally add/override spec
   params such as `o=json` or `q`, and classify response media type before treating it as results JSON. The `d.js` endpoint returns JS-wrapped or
   JSON content depending on parameters — spec must verify `Content-Type` and parse format in goldens before making it a primary search leg.
   (`d.js` with `o=json` / `v=l` also appears in SearXNG pagination form `api=d.js`, `o=json`, `v=l`, `duckduckgo.py:421-425`.)
3. **Referrer policy and robots meta can be learned from the DOM.** `<meta name="referrer" content="origin">` (HTML standard meta referrer policy)
   explicitly tells the client to send origin-only Referer on subsequent requests. Store `meta_referrer_policy` per page/session in BuntDB and derive
   `Referer` from the **actual previous URL + its policy** rather than a hardcoded string. Note `noindex,nofollow` meta tells crawlers not to index
   or follow links — a user-directed search client is not an indexing bot, but `robots.txt` and ToS posture remain recorded as data.
4. **The initial `duckduckgo.com/?q=...` body can be a JS shell without organic results** — so "HTTP 200 and `vqd` present" does not mean web results
   are in that HTML. Web result extraction must use HTML/Lite endpoints that return result cards server-side, or a `d.js` JSON flow, never parse the
   JS shell's initial HTML for web cards and mistake zero `.web-result` nodes for zero search results. This is a major native-engine correctness rule.

#### 4.1.3 DDG VQD/token semantics and rate limits — separating facts from community hypotheses

| Claim | Evidence class | What is actually supported |
| :--- | :--- | :--- |
| VQD expansion | Upstream/community labels, not official DDG spec | SearXNG calls it "Validation query digest" (`duckduckgo.py:77,86`); Dart package docs said "Vague Query Detection" (quoted in issue #4824). DDG publishes no definition. |
| VQD needed for media/pagination | Upstream code consensus | SearXNG states VQD required for all follow-up/media loads and refuses page-2 form requests without VQD to avoid bot signature (`duckduckgo.py:86-96,402-413`). `ddgs` images requires `vqd` (`duckduckgo_images.py`). Repo media endpoints already pass `vqd`. |
| VQD bound to User-Agent / impersonation profile | Upstream cache key + community test | SearXNG caches VQD by `query + "//" + impersonate` where `impersonate` is its `curl_cffi` TLS profile (`"firefox"`, `duckduckgo.py:229,244,375`; `client.py:19,96-97`). Commenter `ggfevans` (2026-01-31, issue #4824) reported VPS tests where VQD rejected when not matching original query or User-Agent. Our design scopes VQD by `profile_id` by default (`token_scope_includes_profile: true`). |
| VQD lifetime | Conflicting community observations — unmeasured by us | SearXNG `EngineCache` stores VQD with `expire=3600` (1 hour) (`duckduckgo.py:230`). SearXNG maintainer `return42` (2026-01-29, issue #4824) hypothesised very short lifespan ("possibly for one, two, or three requests") after observing IP unblocks lasting minutes. Repo uses 5m TTL. **Design response:** keep TTL as spec data (default 5m), record `use_count` per token and passive age-at-invalidation histograms in BuntDB (`s2:tokenstats`) so actual lifetime/use ceiling is learned from real traffic. Never probe VQD lifetimes synthetically. |
| DDG rate limit QPS/concurrency | Not published | Official terms/AUP publish no numeric limit. No provider-published QPS exists to put in a "published" spec field — `limits.published` stays `null`. |
| Blocking behaviour | Upstream code + community observations | SearXNG docstring: "In DDG's bot blocker, the IP will be blocked (DDG does not have a client session!)" and historical sliding unblock after ~1h without requests, changed in Q3/Q4 2025 (`duckduckgo.py:117-126`). Issue #4824 comments: 401 observed for Lynx/curl while Firefox worked and temporarily unblocked IP (`return42` 2026-01-28); page-2-without-VQD blocks (`useralias` 2025-06-10); pure-CJK query CAPTCHA sensitivity reported (`yoshyv`, `kotaromiyasaka`). |
| Header/UA randomisation evidence | Community experiment with retraction | SearXNG PR #5931 (opened 2026-03-29, closed unmerged): proposed per-search random UA/`Accept`/`Accept-Language`. Author reported still getting blocked with simultaneous searches, then retracted efficacy claim in follow-up comment ("maybe changing headers isn't helping"), noting a manual curl request sometimes preceded unblock. Under O4 we support both modes and test empirically with bounded state, but the engine must **not** hard-code blind rotation during IP-level backoff. |
| Safe concurrency defaults | Proposal placeholder | Start unpublished-DDG default `rate = 0.5/s` (1 per 2s), `burst = 1`, `max_concurrency = 1` per `(provider, egress_identity)`; limiter spacing shared across DDG host variants in one limiter group (`duckduckgo.com`, `html.duckduckgo.com`, `lite.duckduckgo.com` share provider bucket by default so switching subdomains does not multiply IP request rate). |

#### 4.1.4 DDG endpoint and parameter catalog (inputs to provider specs)

Parameters labelled (official) come from DDG help pages above; others are from upstream source code (SearXNG/`ddgs`/OpenSERP) or current repo code.

| Candidate endpoint ID | Method & URL | Parameters and tokens | Pagination & format | Notes for spec |
| :--- | :--- | :--- | :--- | :--- |
| `ddg_html_sub` | `POST https://html.duckduckgo.com/html/` (trailing slash canonical; repo uses non-slash `.../html` — follow redirect discovery) | Form `q` (URL-escaped via `url.Values`), `b=""` page 1; optional `kl` region (`wt-wt` all or e.g. `us-en`, `uk-en`), `df` (`d/w/m/y`); safesearch `kp` or cookie `kp` tested in goldens. `Content-Type: application/x-www-form-urlencoded`. `Referer: https://html.duckduckgo.com/` per `Referrer-Policy: origin` / `<meta name=referrer origin>`. | Page 1 HTML cards (`.web-result`, `.result__a`, `.result__snippet`) and server-rendered pagination form inputs (`vqd` hidden input included in form). `robots.txt` on this host `Allow: /`. | Canonical trailing-slash URL avoids POST->GET redirect body loss on 301/302. Parser supports `.result__*` layout. Prefer native form-replay pagination from next-page `<form>` hidden inputs (`the-go-tool/websearch` pattern). |
| `ddg_html_root` | `GET` or `POST https://duckduckgo.com/html` (official non-JS help link target) | Same `q`, `kl`, `df` parameters; observe redirect target (`Location` / final `resp.Request.URL`) and meta refresh `/html?q=...`. | HTML/Lite layout; store canonical resolved URL in BuntDB endpoint facts. | `duckduckgo.com/robots.txt` disallows `/html` even though official help page links it — record conflict in `policy.robots_facts`; useful under owner policy choice. |
| `ddg_lite_sub` / `ddg_lite_root` | `POST https://lite.duckduckgo.com/lite/` and official `https://duckduckgo.com/lite` | Form `q`, `kl` (SearXNG notes Lite guesses language from `Accept-Language`, optional region), `df` (`duckduckgo.py:46-58,137-142`). Lite uses form field `api=d.js` for follow-up rather than separate endpoint (`:141-142`). | HTML table layout distinct from `/html` result cards — separate `response.item` selectors in spec. | Lite lacks some features; include its own selector goldens. |
| `ddg_js_root` (token source + JS SERP link discovery) | `GET https://duckduckgo.com/?q=<query>&ia=web` (robots `Allow: /?*`) | `q`, optional `ia=web` (OpenSERP `BuildURL` sends `t=h`, `ia=web`), `kl` region (OpenSERP `ddgKLByLocale` maps e.g. `en-gb` -> `uk-en`, `pt` -> `br-pt` etc. — 30+ mapping table usable as spec locale map with attribution), `kp` official safe search (`1`/`-1`/`-2`), `df` (`d/w/m/y` per SearXNG). | Initial HTML shell supplies `<link#deep_preload_link>` `d.js` URL + `vqd`, `<meta name=referrer origin>`, and meta refresh fallback — **not** necessarily `.web-result` cards. | Use primarily as VQD + `d.js` link discovery step; also yields noscript `<meta http-equiv="refresh" content="0;URL=/html?q=...">` native fallback URL. |
| `ddg_djs_flow` | `GET <URL extracted from link#deep_preload_link>` or `GET https://links.duckduckgo.com/d.js?...` | Token/flow URL extracted from page DOM; optional param overrides (`q`, `s` offset, `o=json` variant — verify content type in goldens). | Must classify `Content-Type` and body shape (JSON object vs JS callback wrapper vs HTML). Only enabled as result parser endpoint after golden verification. | Native endpoint discovery at runtime from actual page avoids guessing params. Never fabricate `perf_id` or `journey_id` — either use page-supplied URL as-is or omit them. |
| `ddg_images_json` | `GET https://duckduckgo.com/i.js` | `q`, `vqd` (from TokenSpec), `o=json`, `l` region (`us-en` default from locale map), `p` safesearch (ddgs maps `on`/`moderate` -> `1`, `off` -> `-1`; SearXNG `safesearch_cookies` maps levels to `-2`/unset/`1` — make mapping explicit spec data), optional `f` filters (`time:Day`, size/color/type/layout/license per `ddgs_duckduckgo_images.py`), `ct` (ddgs `AT`, SearXNG locale upper country — make configurable/omit when unneeded), `u=bing`, `bpia=1`, `a=h_` (SearXNG extras — test in goldens, keep minimal verified subset). Headers: `Accept: */*`, `Referer: https://duckduckgo.com/` (origin), `Sec-Fetch-Dest: empty`, `Sec-Fetch-Mode: cors`, `Sec-Fetch-Site: same-origin` when profile emits fetch metadata. | Offset `s = (page - 1) * 100` (ddgs and SearXNG both use `*100` offset for media). JSON `{results: [...]}` fields `title`, `url`, `image` (full), `thumbnail`, `source`, `width`, `height`. | Cookies `ad` (lang), `ah` (region), `l` (region), `kl`/`df` optionally set by upstream clients; model in `cookies.expected` / `preferences` only after golden verification. `robots.txt` disallows `/i.js?` on `duckduckgo.com` — record in policy. |
| `ddg_news_json` | `GET https://duckduckgo.com/news.js` | Same `vqd` TokenSpec, `o=json`, `l`, `p` safesearch, `df` freshness (`d/w/m/y` from `prepareNewsQuery` phrase stripping — normalize query **once** and use the same normalised query for VQD key, DDG request, and cache key). `noamp=1` (current repo). | JSON `results` fields `title`, `url`, `excerpt` (strip HTML via `x/net/html` or tokenizer), `source`, `date` (unix seconds or string — repo handles both), `image`. Pagination `s`. | Strip freshness phrases consistently across all providers for cache/query parity (fixes `news.go:35-40` mismatch). |
| `ddg_video_json` | `GET https://duckduckgo.com/v.js` | Same `vqd` TokenSpec, `o=json`, `l`, `p` safesearch. | JSON `results` fields `title`, `content` (watch URL — repo maps `Content` into URL; verify in goldens), `description`, `duration`, `publisher`, `published`, `images` thumbnails (`duckduckgo_extra.py` reads `images.small`/`images.medium`). | Replace fmt-built URL (`video.go:38` only `QueryEscape` on q and raw `vqd` — `vqd` contains dots/digits safe, but `url.Values` for all params is cleaner and avoids encoding bugs). |
| `ddg_noai_root` | `GET https://noai.duckduckgo.com/?q=...` (and `/html` path variant discovered at runtime) | Official AI-free search domain; same query params (`q`, `kp` etc. per help page "works the same as search on duckduckgo.com"). | Filter AI images out by default (help page states AI-generated images filtered). Reuse root/HTML parser for discovered layout. | Officially documented alternative host; can also serve as a distinct endpoint variant in pivot ranking — but still shares DDG backend reputation, so never treat as an independent limiter pool without evidence. |
| `ddg_safe_host` | `GET https://safe.duckduckgo.com/?q=...` | Official help page: searches on `safe.duckduckgo.com` always have safe search set to strict (`kp` client controls disabled per DNS note). | Same SERP layout for its paths. | Strict-safe-search endpoint variant when caller requests strict safe search. |
| `ddg_instant_answer` (supplement only) | `GET https://api.duckduckgo.com/` | `q`, `format=json`, `no_html=1`, `skip_disambig=1` (parameters from client conventions — label unofficially documented; official `/api` docs page not found). | JSON fields `Abstract`, `AbstractURL`, `Answer`, `Definition`, `Infobox`, `RelatedTopics`, `Results` — not ranked web SERP. | Never used to synthesise fake organic `SearchResult` lists from non-link abstract text; map only official URL-bearing records if owner enables supplement, and label `Source`. |

Community/upstream parameter facts to treat as code-observed (not official guarantees): SearXNG notes query length **>= 500 chars** not accepted
(`duckduckgo.py:84,361-364` — enforce client-side max 499 runes/bytes rule configurable in spec with clear validation error before network call);
SearXNG pagination `offset = 10 + (pageno-2)*15`, `dc = offset+1`, `s = offset` on HTML form page 2+; OpenSERP `BuildURL` uses `s = page*25` on root JS
URL — **different DDG flows use different pagination offsets**, which is why `pagination` belongs on each EndpointSpec rather than one global helper.

### 4.2 Google official sources

| Official source (read 2026-12-26) | Verified content | Evaluation for this engine |
| :--- | :--- | :--- |
| Custom Search JSON API overview (`https://developers.google.com/custom-search/v1/overview`) | Requires configured Programmable Search Engine + API key. Offers **100 free queries/day**. Pricing: `$5` per 1,000 queries up to 10,000/day — page explicitly states **"The following pricing applies only to existing Custom Search JSON API customers until the service discontinuation on January 1, 2027. This API is not available for new customers."** Notice: **"The Custom Search JSON API is closed to new customers."** Recommends **Vertex AI Search** for searching up to 50 domains, and for full web search "contact us" for Google's full web search solution. Existing customers have until January 1, 2027 to transition. | Official general web search JSON API is a dead end for new integrations (closed Jan 2026 per third-party reports — only official facts quoted here are closed to new customers and Jan 1, 2027 shutdown). For existing customers with a key it is plain `net/http` JSON GET/POST (L1 transport compatible) with a keyed auth spec — optional config-gated provider spec only. Standard pricing page URL `/pricing` returned 404 because pricing lives on overview page. |
| Migrate from Custom Search Site Restricted JSON API (`https://docs.cloud.google.com/generative-ai-app-builder/docs/migrate-from-cse`) | Recommends Google Cloud **Agent Search** using `servingConfigs.search` REST method or the **`searchLite`** method for API-key authentication (with HTTP referrer/IP restriction options; page advises "Don't add any referrer restrictions" for certain setups to mirror legacy CSE behaviour, and turning off search summarisation/follow-ups to match legacy Site Restricted API). | Site-restricted / data-store scoped search (domains or indexed website data stores), not open full-web search. Requires Google Cloud project, Agent Search enabled, API key/OAuth2, and billing (links "Agent Search pricing" page). L1 HTTP-compatible if owner later adds a Google Cloud provider MADR; not a CAPTCHA-free drop-in for `google.com/search`. |
| Grounding with Google Search (`https://ai.google.dev/gemini-api/docs/google-search`, official Gemini API docs) | Connects Gemini model to real-time web content. Model automatically decides queries and synthesises an answer with inline `url_citation` annotations plus `google_search_call` and `google_search_result` steps (`search_suggestions` HTML snippet has separate display requirements). Pricing (Gemini 3 and newer): billed **per search query the model decides to execute**, **5,000 free search requests/month** shared across Gemini 3+ models, then **$14 per 1,000 search requests**. One user prompt can run multiple billable queries; `google_search_call` response field can **undercount** billed queries because intermediate uncited queries still count (docs explicitly warn not to use it to count billing). Default daily limit **1,500 requests/day per project** on Gemini 3+ Paid Tier (quota name `generate_content_search_request_paid`, quota increase via AI Studio). Gemini 2.5 and older billed per prompt. | Paid, model-coupled grounding tool — returns model text with citations, not a raw ordered SERP result list for `models.SearchResult`. Also explicit terms against using outputs to build competing ML models (Google terms) and grounding display rules (`search_suggestions` HTML snippet). Not a native scraping solution; list as evaluated-and-not-adopted for core `search_web` (would require Gemini API dependency/auth/billing and changes result semantics). |
| Indexing API quotas and scope (`https://developers.google.com/search/apis/indexing-api/v3/quota` and `.../quickstart`) | Can only be used for pages with **`JobPosting` or `BroadcastEvent` embedded in a `VideoObject`** (for URL_UPDATED/URL_DELETED crawl scheduling — a URL *submission* API, not a search query API). Default daily `publish` quota **200** requests per project per day (resets midnight Pacific Time); quota summary on page states **180 read-only requests/minute** and **380 requests/minute** all-endpoints default; quota adjustments may depend on document quality; API itself free. Page last updated 2026-11-07 UTC. | Not a search API — excluded from search engine endpoints. Documented here to close a common false lead. |
| Google Terms of Service (`https://policies.google.com/terms`) and `https://www.google.com/robots.txt` | Terms prohibit (verbatim): **"using automated means to access content from any of our services in violation of the machine-readable instructions on our web pages (for example, robots.txt files that disallow crawling, training, or other activities)"**, and **"hiding or misrepresenting who you are in order to violate these terms"**, plus misuse/scraping language in account suspension context and reverse-engineering service trade secrets. `www.google.com/robots.txt` has `Disallow: /search` (with narrow exceptions like map — re-verified `Disallow: /search` lines present). | Direct official basis for keeping Google's ToS posture recorded in spec `policy.terms_facts` and applying friendly rate/backoff/failover. Note especially: Google's ToS explicitly names both violating robots instructions with automated means and hiding/misrepresenting identity — so browser-UA/header impersonation on Google carries explicit written terms conflict. Under O2 ("all sites supported") we include Google HTML endpoint specs with these facts surfaced and backoff/pivot behaviour, and MADR must record owner's explicit policy ruling on them. |

Current Google HTML legs in this repo (O2 in-scope for spec coverage):

- Web HTML: `https://www.google.com/search` with `q`, `hl`/`gl` locale, `num` (Google default ~10, caps exist — do not exceed tested values without
  goldens), `start` offset, optional `tbm` (omit `tbm` entirely for web instead of sending empty `tbm=`), `tbm=isch` images, and current `tbm=nws`
  news leg (`news.go:35-40` — superseded by `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` Bing News RSS once implemented). OpenSERP
  `google/url.go` adds `oq` (original query), `pws=0`
  (no personalization), `filter=0` when showing duplicate/similar results, `tbs=cdr:1,cd_min:MM/DD/YYYY,cd_max:MM/DD/YYYY` custom date range,
  `lr=lang_<lang>` language restriction, `uule` region encoding, `ie=UTF-8` — treat those as upstream code-observed parameters, not official docs.
- Native URL wrapping and soft-block detection (pure Go, no JS):
  - Google `consent.google.com` hop (`isGoogleInterstitial` in OpenSERP: hostname `consent.` + Google public suffix host) and `/sorry/` path check on
    **final URL after redirects** (`resp.Request.URL.Path` — current `google.go` never checks final URL path). `/sorry/` or `form[action*='/sorry/']`
    is a strong Google challenge signal.
  - Soft block: OpenSERP `isGoogleSoftBlockDocument` detects `noscript` text containing `/httpservice/retry/enablejs` when no results blocks exist —
    Google's JS-required retry interstitial. Native action: `format_blocked` backoff/pivot (or alternative endpoint variant with appropriate
    client parameters in spec), never silent zero-results.
  - Google result wrappers: `/url?q=` or `/url?url=` plaintext parameters unwrapped **locally** with `url.Parse` + `Query().Get("q")`/`"url"` (scheme
    allowlist `http`/`https` only). Opaque `/goto` or JS-refresh wrappers require network hops: OpenSERP `core/wrapped_url_resolve.go` follows at most
    3 hops per wrapper with `200` `<meta http-equiv="refresh">` parsing via streaming `html.NewTokenizer` (stops at refresh tag before reading
    megabytes), 5s total timeout, concurrency 4, body read cap 64 KiB for non-redirect bodies, and 10-minute cooldown per egress exit on 403/429 or
    interstitial. **Never network-resolve ad click URLs** (`googleadservices.com/pagead/aclk` or paths `/aclk`, `/pagead/aclk`) — OpenSERP explicitly
    skips them because fetching ad clicks bills advertisers and violates fair use; drop ads from organic results (`data-text-ad` markers per OpenSERP).

### 4.3 Bing and Microsoft official sources (major new findings)

| Official source (read 2026-12-26) | Verified content | Evaluation |
| :--- | :--- | :--- |
| Bing Search APIs retirement (`https://learn.microsoft.com/en-us/lifecycle/announcements/bing-search-api-retirement`) | "Bing Search APIs will be retired on August 11, 2025. Any existing instances of Bing Search APIs will be decommissioned completely, and the product will no longer be available to be used or new customer signup." Encourages migration to Grounding with Bing Search as part of Azure AI Agents. | Legacy `api.bing.microsoft.com` Bing Web Search API (`bing/search/v7.0`) must not be targeted. Existing `bing.go`/`bing_web.go` already use HTML, not v7 API. |
| Bing Search Tools in Foundry Agents (`https://learn.microsoft.com/en-us/azure/foundry/agents/how-to/tools/bing-tools`) and Web grounding overview (`.../tools/web-overview`) and Web Search tool (`.../tools/web-search`) | Microsoft now routes general web search in Foundry to the **Web Search tool powered by Web IQ** (stage **GA**). For general search, Web Search does not require a separate Grounding-with-Bing resource or Bing project connection; domain-restricted custom search uses Bing Custom Search configuration (`bing_custom_search_preview` / domain-restricted Web Search). Classic Agents platform deprecated and retiring March 31, 2027 (stated on classic doc snippet linked from page — cite classic page `<https://learn.microsoft.com/en-us/azure/foundry-classic/agents/how-to/tools-classic/bing-grounding>` as search-snippet read). Web Search returns LLM answers with inline citations; Grounding with Bing offers more parameters and non-OpenAI Azure models. | Agent/LLM-coupled tool surface. Useful to understand Microsoft's direction, but not a raw ranked SERP API for arbitrary non-agent tool callers — except Microsoft also exposes standalone **Web IQ REST APIs** below. |
| **Microsoft Web IQ REST API reference — Web Search** (`https://learn.microsoft.com/en-us/web-iq/reference/web-search`) | Official standalone REST endpoint: **`POST https://api.microsoft.ai/v3/search/web`**. Auth headers: **`x-apikey: <key>`** OR **`Authorization`** (Entra ID access token), `content-type: application/json` mandatory. Sample body: `{"query": "...", "maxResults": 10, "language": "en", "region": "US", "maxLength": 3000, "contentFormat": "passage"}`. Params: `query` (required, max **1000 chars**, supports `site:` and `-site:` — docs note they inherently reduce relevance), `maxResults` (default 10, max **50**), `language` (2-letter ISO 639-1, default `en`), `region` (2-letter country, default `US`), `location` (`"lat:<float>;long:<float>"`), `freshness` (docs note `freshness: "day"` reduces relevance — use only for last-day need), `scopeName` (named scope from Web IQ AppID billing account, 1–128 ASCII `[A-Za-z0-9._-]`), `failOnMissingScope` (default `true` — if scope cannot apply, `true` returns HTTP 400 `HandlerInvalidInput` for confirmed missing scope or HTTP 500 `ScopeFailedToApply` for other failures; `false` allows unscoped response with `scopeApplied: false`). Response: `webResults` array, `querySignals`, `scopeApplied` (optional — don't assume always present), `riskLevel` (`low`, `moderate`, `high`, `veryHigh`), `instrumentationClick` etc. Official docs note coverage of optional fields is not 100%. | Pure JSON POST via `net/http` — L1 transport and schema-friendly (JSON Schema has exact field bounds `maxLength: 1000`, `minimum`/`maximum` on `maxResults` 1..50, `enum` on risk/freshness strings — all supported by acp-go-sdk2 generator!). Requires paid account/API key, so it is an optional keyed provider (`WEBIQ_API_KEY` style env var — exact env name set in MADR following `<SERVICE>_<PURPOSE>_{SECRET/TOKEN/PASSWORD/KEY}` naming rule). Not a CAPTCHA solver. |
| Web IQ Passages and content formats (`https://learn.microsoft.com/en-us/web-iq/concepts/content-formats`) | `contentFormat` values: `passage` (query-targeted extract), `text`, `html`, `markdown` (full structured indexed document). **Web IQ doesn't return the original web page** — it returns structured document content built at index time. Without full document access: only `passage` allowed, default `contentFormat` = `passage`, default `maxLength` = **3000**, and **maximum returned content length is 3,000 chars even if larger `maxLength` is set**. With full document access: default `contentFormat` = `html` (Web Search) or `text` (News Search), default `maxLength` = 10000, up to **500,000** chars; requesting full-document formats without access returns **HTTP 403 with error code `AuthContentFormatForbidden`**. `Browse` returns one URL per request (no `maxResults`), and `passage` on Browse requires a `query`. Docs instruct setting `contentFormat` and `maxLength` explicitly on every request. | Spec must set `contentFormat: "passage"` and `maxLength` explicitly, and map `webResults[].content`/URLs from official response fields in goldens. A `403` from Web IQ must read body `errorCode` before calling it a bot CAPTCHA (`AuthContentFormatForbidden` is a spec/permission config error — non-retryable without changing `contentFormat`, and `UserError` category confirms). |
| **Web IQ error handling** (`https://learn.microsoft.com/en-us/web-iq/reference/error-handling`) | Standard error JSON: `errorCode` (string), `errorCategory` (`UserError` client-side/non-retryable vs `SystemError` server-side/retryable — case-insensitive string enums per docs), `userMessage`, optional `technicalDetails`, optional `retryAfter` (string, **two formats**), optional `requestId`, `traceId`. **`retryAfter` formats**: duration string like `"60s"` for `AuthUserThrottled`, `AuthUserDailyUsageExceeded`, `InternalServerError`, `ScopeFailedToApply`; ISO 8601 UTC timestamp like `"2026-10-30T01:01:00Z"` for Browse granular errors (including `TooManyOnDemandCrawls` on **HTTP 429**) and Browse `202`. Docs explicitly warn: **"The HTTP status alone doesn't determine the format: `TooManyOnDemandCrawls` returns 429 but uses a timestamp. Retry logic should handle both formats."** Statuses table (v3 APIs): `200` success; `202` Browse only = accepted, live crawl in progress (`liveCrawl: "fallback"`), **not an error**; `400` all = invalid params/malformed JSON; `401` = invalid/missing API key; `403` all = permission insufficient AND `403` Browse only = content filtered/URL excluded by policy; `404` all = path not found AND `404` Browse only = document not found/invalid URL; `410` = HTTPS required (plain HTTP); `415` = wrong/missing content-type; `429` = rate limit or excessive on-demand crawls; `430` Browse legacy = too many on-demand crawls; `500` = server issue; `503` = maintenance/outage (reference table also lists `503`/`504` gateway timeout on Web Search reference page); plus Browse granular defaults: **`520` Content Processing Failed** (page retrieved but no usable content / dynamic render timed out — NOT Cloudflare's origin error), **`523` Crawl Canceled** (source host crawl quota limited), **`524` Crawl Timeout** (remote host timed out — different from Cloudflare 524 origin edge timeout). | This is the single strongest official proof of decision O8's thesis. Our status engine schema must support: per-endpoint `status_overrides` map, body JSON error pointer fields (`error_code_path`, `error_category_path`, `retry_after_path`), `retry_after` format detection (ISO timestamp vs duration vs HTTP-date vs integer seconds), `error_category` `UserError` -> no automatic retry (pivot or report error) vs `SystemError` -> bounded backoff retry, and `202` on Web IQ Browse treated as async-pending with bounded single poll after `retryAfter` (within request budget) or returned pending outcome. |
| Web IQ pricing (`https://learn.microsoft.com/en-us/web-iq/resources/pricing`) | GA SKUs per 1,000 API calls: Auto **$8.00**, Auto Advanced **$9.00**, Web Search **$7.00** ("Structured web search — ranked, fresh, citation-ready"), News Search **$7.00**, Image Search **$7.00**, Video Search **$7.00**, Places **$7.00**, Browse (content extraction from live URLs) **$1.00**; Commerce in private preview $7.00. | Published prices and SKUs verified from official docs (earlier reports had no Web IQ numbers). Rate/QPS numeric limits are **not** on this pricing page — reference and error docs reference throttling (`AuthUserThrottled`) and `429`/`retryAfter`; leave `limits.published.rps` `null` until rate-limit/quota docs or response headers are checked. |
| Web IQ official MCP server (`https://learn.microsoft.com/en-us/web-iq/integrations/mcp`) | Official hosted MCP endpoint **`https://api.microsoft.ai/v3/mcp`** (page also shows `https://api.microsoftol.com/v3/mcp` in one occurrence). MCP tools: `web`, `news`, `images`, `videos`, `browse` — accept same parameters as REST API. Scope on `web`/`news` passed per call (`scopeName`, `failOnMissingScope`), not global server setting. | Microsoft's own recommendation to MCP users for Web IQ access is a hosted HTTP MCP server — confirms Web IQ REST/MCP is a first-class official integration path. Our server could call REST directly with stdlib `net/http` (no extra MCP client dependency). |
| Web IQ Terms of Use (`https://www.microsoft.com/en-us/webiq/webiq-legal`) | Read directly. Key clauses: §2.5 **LLM Use** — content displayed on same UI as LLM content and used for grounding/summaries within Application; §2.5.2 LLM Summary display limits (verbatim character limit); §2.5.3 Anti-Circumvention (no using LLM summaries to avoid calling Web IQ APIs); §2.6 customer bears responsibility for news publisher licensing fees for display/use of responses; §3.2.13 no circumventing transaction limits; §3.2.12 do not falsify/obscure query source/referral IDs; §3.2.14 no using Content for ML training/evaluation/improvement; §3.2.15 **"Copy, store, cache, archive, or create a database of Content, except as expressly permitted in these TOU."** Exhibit A Storage/Processing Exceptions: allow per-user LLM Summary chat history (with limits), and **transient processing only for the duration of the Atomic Action**, never persisted or reused after completion — delete immediately after Atomic Action. Exhibit A display limits: source attribution links near displayed LLM content, no non-Microsoft ads near responses, **do not use Responses for websites where Customer is restricted by the website (including robots.txt crawler block)**, and per-source Grounding Content display Character Limit = lesser of **200 characters** or website owner max. | Critical constraint: Web IQ content is **transient-only per atomic workflow** — cross-call BuntDB result caching of Web IQ results is **prohibited** unless covered by specific summary-history exceptions (and raw result lists are not LLM summaries). Also our `SearchResponse` returns raw result items with up to snippet-length descriptions: spec for Web IQ must set `cache.result_ttl: 0` (in-memory only for the single call, no persistence of Content in BuntDB — and persist only non-Content metrics, status codes, and rate counters, **never** `webResults` content), `snippet_char_limit: 200` cap per source on description/summary text unless full permission applies, and explicit LLM-grounding/attribution framing documented for handlers. Not an unrestricted raw-SERP storage API. |
| Grounding with Bing Terms of Use (`https://www.microsoft.com/en-us/bing/apis/grounding-legal`) | Separate legal terms for Grounding with Bing Search/Custom Search (not Web IQ): §2(a) use only documented access methods; §2(e) no AI model training on Output; §3 no multiple accounts to circumvent limits; §4(b)a use only in Approved Microsoft Application; §4(b)m/n/o no falsifying referral IDs/source, no bypassing transaction limits, **no copying/storing/caching/archiving/database of Output**; Microsoft may limit rate/storage at sole discretion (§4(b)). | Strictest no-caching and LLM-coupled terms — Grounding with Bing is unsuitable as a cached general MCP web search provider without compliance review. Keep its terms separate from Web IQ terms (we read both separately). |
| Bing consumer `robots.txt` (`https://www.bing.com/robots.txt`) and Microsoft Terms of Use (`https://www.microsoft.com/en-us/legal/terms-of-use`) | `bing.com/robots.txt` `User-agent: *` disallows **`/search`** and `/images/search?` (plus `/images/async?`, `/local`, `/maps/...`, etc.). Microsoft consumer Terms page contains "Extracting Data. You may not use web scraping, web harvesting, or web data extraction methods to extract data from the AI services" — **that clause is scoped to AI services on that page**; we did not find a general public Bing Search API ToS because those APIs retired. | Record Bing HTML `/search` robots disallow in spec `policy.robots_facts` (same transparency as DDG/Google). Do not misquote the AI-services scraping clause as a general web search clause. Webmaster mRSS specification found in search is an **input** feed format publishers submit to Bing, not a search result feed. |
| Bing News RSS and Webmaster API | Bing News RSS (`https://www.bing.com/news/search?q=...&format=rss`) is an unofficial keyless syndication feed chosen by accepted `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` (no published numeric limit; that MADR measured 0.37–0.91s response latency in its research). Bing Webmaster Tools API handles URL submission and own-site management data, not general SERP results. | Include `bing_news_rss` as EndpointSpec using stdlib `encoding/xml` (streaming `xml.Decoder` with `io.LimitReader`, 1 MiB cap per row B8 of `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`) and RSS `item` fields (`title`, `link`, `description` HTML-stripped, `pubDate` via `time.RFC1123Z` variants). For web fallback today, Bing HTML `/search` remains in spec (O2) with robots note and native `/ck/a` unwrapping. |

Web IQ numeric status-code intelligence example that proves schema-driven status rules earn their keep:

- `400` can mean generic bad request OR `HandlerInvalidInput` (confirmed missing scope when `failOnMissingScope: true`).
- `500` can mean transient `InternalServerError` (`errorCategory: SystemError`, `retryAfter: "60s"`) OR `ScopeFailedToApply` (`ScopeFailedToApply` also
  carries `retryAfter` per error-handling table, but scope config is the underlying issue — retry after given delay once, and if repeated, report
  scope configuration error rather than infinite scope retries).
- `403` on `fetch_url` is often a plain refusal, on Cloudflare may be challenge/firewall 1020, and on Web IQ may be permission error or
  `AuthContentFormatForbidden` (fix `contentFormat` to `"passage"` and retry at most once only when error code is `AuthContentFormatForbidden`).

Bing HTML parameters from upstream code (OpenSERP `bing/url.go`, labelled code-observed, not official docs): `/search?q=...`, `first` 1-based offset
(`q.Start + 1` for pages after first), `FORM=PORE` ("what Bing's own next link sends"), `setlang` language, `cc` country (OpenSERP omits `cc` for
`US`, `CN`, `RU` and comments "Bing serves unrelated results when mkt or cc differs from exit IP"), date range `filters=ex1:"ez5_<startDays>_<endDays>"`
where values are Unix epoch days (`startDate.Unix()/86400`), and session-first flow (`sessionURL` strips `first`, `FORM`, `filters` on first load
so Bing honours paging/filters on next load in same cookie session — cookie-based state dependency worth noting in spec `session_flow` if needed;
prefer plain stateless `first` pagination in golden tests before adding session preloads).

## 5. Public Go projects and libraries usability assessment

All project source files below were read from public GitHub repositories on 2026-12-26. None is imported or vendored by this research. Remember
O1/O3/O5 constraints: pure-Go L1 modules only, **no browser**, and **no external CAPTCHA solver**.

### 5.1 Similar search/scraping projects in Go

| Project | Metadata (2026-12-26) | Architecture and dependencies | Code-level findings (borrow / avoid) | L1 usability verdict |
| :--- | :--- | :--- | :--- | :--- |
| `karust/openserp` | 1,705 stars, MIT, pushed 2026-11-25; `go.mod` `go 1.24.1` | Go HTTP API + CLI (Fiber) with MCP. Primary search via `go-rod/rod` browser (`duckduckgo/search.go` imports `rod` and navigates pages; raw HTTP mode listed in README for `google`, `yandex`, `baidu`, `ecosia` — DDG engine file itself is browser-only, though `duckduckgo/parse_html.go` has a pure goquery parser). Raw HTTP uses `bogdanfinn/tls-client` + `fhttp` (`core/http_client.go`). Also direct `2captcha-go`, `x/time`, `gofrs/flock`, large indirect tree (includes `wazero`, `go-re2`, dateparse, readability, trafilatura). | **Borrow ideas, do not import module:** (1) `core/browser/profile.go` `Profile` struct and embedded `profiles.json` catalog (fields `id`, `user_agent_template`, `uach_brands`, `uach_full_version_list`, `platform`, `platform_version`, `architecture`, `bitness`, `mobile`, `accept_language`, `locale`, `weight`, lane map `engine:region` -> `profile_id`) — direct blueprint for our `ProfileSpec` (drop browser-only fields for L1). (2) `core/http_client.go` pairs TLS profiles with Chrome major (`{133, Chrome_133}, {144, Chrome_144}, {146, Chrome_146}`) and sets explicit `rawHeaderOrder` via `fhttp` header order keys — profile coherence pattern; converts `fhttp` response to stdlib `http.Response` at boundary (`convertRawResponse`) and `DrainAndCloseResponse` drains before close for keep-alive. (3) `core/wrapped_url.go` `/ck/a` base64 unwrap and `core/wrapped_url_resolve.go` streaming meta refresh tokenizer + ad-click skip. (4) `selectors.go` per-engine ordered fallback selector slices and `classifyDDGDocument` `DocSignals` (CaptchaSelectors, CaptchaMarkers, EmptySelectors) — clean separation of challenge vs empty vs parse. (5) `duckduckgo/url.go` 30+ locale `kl` mapping, `df` custom date interval `YYYY-MM-DD..YYYY-MM-DD` (code-observed), `isDDGAdURL` host+path `/y.js` check including relative links. (6) `GuardPrivateNetworks` per-hop redirect validation (SSRF protection we lack). | **Do not import.** Imports `rod` (violates O5 browser removal), `2captcha-go` (violates O3 no external solver if used; even unused its package init links client code), and `tls-client`/`fhttp` (large forked stack). MIT licence permits borrowing small pure selector/unwrap algorithms with copyright notice in a MADR, or implementing from documented spec independently. |
| `gocolly/colly/v2` | 25,623 stars, Apache-2.0, pushed 2026-12-23; `go.mod` `go 1.24.0` | General web scraping framework (`Collector`, `Backend`, storage interface, extensions). `go.mod` requires 12 direct modules including `antchfx/htmlquery`, `xmlquery`, `gobwas/glob`, `temoto/robotstxt`, `saintfish/chardet`, and notably `github.com/gocolly/colly v1.2.0` alongside `/v2` (v1 dependency inside v2 module graph). | **Borrow pattern, avoid import:** `LimitRule` in `http_backend.go` has `DomainRegexp` or `DomainGlob`, `Delay`, `RandomDelay` (extra random delay added to `Delay`), `Parallelism` buffered semaphore channel. Its `Init()` comment documents a real bug they fixed: replacing `waitChan` while slots were checked out orphaned acquired slots and deadlocked in-flight requests' deferred release. Lesson for our dynamic concurrency limiter: **never swap semaphore channel under load** — resize by atomic weight target and let loop goroutines acquire/release against a fixed semaphore or use mutex-weight accounting. `extensions/random_user_agent.go` is a negative example: random desktop UA on every request from `genFirefoxUA`/`genChromeUA`/`genEdgeUA`/`genOperaUA` whose version arrays start at **Firefox 102 (2022) and Chrome 102.0.5005.115 (2022)** with 2022–2023 entries. | **Do not import.** Framework-shaped, pulls duplicate v1+v2 and XPath/charset dependencies we do not need. Borrow `Delay` + `RandomDelay` (polite burst jitter, distinct from identity randomisation) and `Parallelism` safety lesson. |
| `Djarvur/ddg-search` | 16 stars, MIT, pushed 2026-12-21 | CLI using `go-resty/resty/v2` wrapper over `net/http` (`internal/search/client.go`, `search.go`, `parser.go`). UA set to `Mozilla/5.0 (compatible; ddg-search/1.0)` (self-identifying bot token). | **Negative example on retries (exact bugs):** `Client.Do` loops `attempt <= MaxRetries` retrying `isRateLimited` (which returns true for any network `err != nil`, status 202, 429, or any >=500), sleeping `base*multiplier^attempt + rand(0, 500ms)` and **ignoring `Retry-After`**. `Searcher.Search` wraps `s.searchAttempt` in a **second** loop of `MaxRetries+1` attempts that calls `s.client.Do` (which retries again internally) and sleeps its own unjittered backoff. Worst case `(MaxRetries+1)^2` HTTP requests per search (16x for MaxRetries=3) and double backoff latency. Also `isRateLimited` treats plain 5xx and any network error as "rate limited" and labels them so in debug logs (reason misclassification). Sets `p` (`1`/`-1`) as safe search query param on `/html` rather than official `kp` (§4.1.1). | **Do not import.** Only ~5k lines app code with `internal/` packages (not importable outside module). Borrow context-aware sleep (`select` on `ctx.Done()` vs timer) and reason-string logging idea — but compute reason from structured classification, and enforce **one global per-call attempt budget** across all layers so nested helpers can never multiply retries. |
| `the-go-tool/websearch` | 16 stars, MIT, pushed **2023-05-17**; `go.mod` `go 1.14`, `goquery v1.5.1`, `x/sync` 2020 | Small multi-engine library (`DuckDuckGo`, Qwant, Google, Yandex, Bing). DDG provider `provider/unofficial_duckduckgo.go` posts to `https://html.duckduckgo.com/html/`. | **Best pagination idea in survey:** after parsing results, it extracts the next-page form: finds `.nav-link` nodes (picks index 0 or index 1 when `Length()==2`), wraps node, collects **every `form input` `name` and `value`** into `paramsNext` and submits those on next request. That naturally carries `vqd` and server-issued hidden pagination fields without computing them. Weaknesses: `api.RawQuery` puts POST params in query string (verify `helpers/request.go` before copying exact wire encoding); `navLinks.Get(0)` called even when `Length()==0` (potential nil node passed to `goquery.NewDocumentFromNode`); hardcoded second-index heuristic for Next; pins goquery v1.5.1 and Go 1.14-era deps. | **Do not import** (stale 3.5-year-old pins, simplistic logic). **Adopt the algorithm improved:** schema-driven `pagination: {mode: form_replay, next_selector: "...", form_selector: "form"}` that finds the next control by CSS/text configured in spec, finds its owning `<form>` (or ancestor form), collects successful form controls (§7.5), and submits with form `method`/`action`/`enctype`. |
| `Role1776/mcp-retrieval` + `free-llms-foundation/retrieval-go` | `mcp-retrieval`: 24 stars, MIT, pushed 2026-10-24. `retrieval-go`: 3 stars, MIT, pushed 2026-09-16. | `mcp-retrieval` wraps `retrieval-go` (`app/internal/adapter/web/search.go` delegates `client.SearchWithQuery`). `retrieval-go` uses `imroc/req/v3` (`go.mod` `v3.57.0`) and `refraction-networking/utls` (`v1.8.1`) plus `brotli`, `klauspost/compress`, `go-readability`, `html-to-markdown`, `robotstxt`, `quic-go` transitive via `req`. | `mcp-retrieval` is architecturally clean (domain/usecase/dto/adapter separation, semaphore helpers in `internal/pkg/parallel`, typed domain errors like `ErrUnexpectedStatusCode`). `retrieval-go/impersonate.go` builds Chrome profiles with `c.ImpersonateChrome().SetTLSFingerprint(utls.HelloChrome_133)` and matching `user-agent`, `sec-ch-ua`, `sec-ch-ua-platform`, `accept-language` and explicit `accept-encoding: gzip, deflate, br, zstd` (decoders provided by `req`/brotli/compress modules). Hardcoded Chrome 131 and 133 profiles in `impersonate.go` (already older than 2026 current Chrome) and sets `pragma: ""` and `cache-control: ""` headers. | Architectural layering reference only. Importing `retrieval-go` pulls `req/v3` + uTLS + QUIC + Brotli + zstd + readability modules and replaces plain `net/http` client semantics. Under L1 if we ever want pure-Go TLS parroting, write our own small adapter (MADR) behind `HTTPDoer` rather than importing an entire retrieval library. |
| `imroc/req/v3` | Repo `imroc/req`: 4,884 stars, MIT, pushed 2026-09-11; `go.mod` `go 1.25.0` | High-level pure-Go HTTP client. Direct `go.mod` deps: `andybalholm/brotli`, `google/go-querystring`, `icholy/digest`, `klauspost/compress`, `quic-go/qpack`, `quic-go/quic-go` (`v0.61.0`), `refraction-networking/utls` (`v1.8.2`), `x/net`, `x/text` (plus indirect `x/crypto`, `x/sys`). Built-in `ImpersonateChrome()` and `SetTLSFingerprint`. | Good example of packaging uTLS + custom TLS fingerprint + Brotli/zstd + HTTP/2/QUIC coherently inside one client wrapper — this is **why** it can safely set `accept-encoding: gzip, deflate, br, zstd` while stdlib `net/http` cannot. Pure Go (no browser or cgo binary), so fits L1 definition if owner accepts adding its ~10+ module dependency tree by MADR. | Optional `L1-tls-profile` transport candidate behind `HTTPDoer` interface (§5.4), **not** default transport (O8 friendliness and minimal dependencies favour stdlib `net/http` baseline first, measured before adding modules). |
| `serpapi/google-search-results-golang` | 80 stars, MIT, pushed 2026-12-11 (`serpapi/serpapi-golang` repo also exists, 34 stars) | Official SerpApi client for its hosted Google SERP API. `go.mod` has **zero external module requirements** (`module ...`, `go 1.17` only — stdlib wrapper). | Pure stdlib HTTP wrapper, but points at SerpApi's hosted search API — an external paid SERP service (L3 external network service), not local native scraping and not within "all sites supported by mcp server" unless owner adds a new provider and service subscription. Mentioned for completeness of Go SDK survey; not adopted under O2/O3 scope. | Not adopted (external service, new provider beyond O2 scope). |

### 5.2 CAPTCHA generators and PoW CAPTCHA servers in Go (why they matter to a solver-free engine)

Top search results for `captcha language:Go` are overwhelmingly **server-side CAPTCHA generators/protectors**, not solvers:

| Project | Metadata | What it actually is | Usefulness to us (no import needed) |
| :--- | :--- | :--- | :--- |
| `dchest/captcha` | 2,066 stars, MIT, last push 2024-12-11 | Generates image-text CAPTCHA PNGs (with random fonts, rotation, distortion, noise) and corresponding audio MP3/WAV; server stores/verifies ID+answer. | Explains why classical template matching fails on distorted text CAPTCHAs. Use **synthetic** fixtures in tests rather than importing generator code: hand-author simple SVG `<text>` arithmetic captchas for our SVG parser goldens. |
| `mojocn/base64Captcha` | 2,362 stars, licence `NOASSERTION` on API metadata (check licence file before any code borrowing — avoid copying without clarity), pushed 2025-09-29 | Server-side image/audio/digit string captcha generator with driver options. | Same: reference for what server-side image challenges look like; do not add dependency. |
| `wenlng/go-captcha` | 2,521 stars, Apache-2.0, pushed 2026-03-07 | Interactive behaviour CAPTCHA library (click icons/characters in order, slide puzzles, rotate/tilt puzzles) for Go web apps — includes DOM/JS frontend and server point verification with tolerance blocks. | Confirms "click boxes" in interactive behaviour CAPTCHAs are **ordered click-coordinate puzzles on canvas**, not one HTML checkbox. Server verifies click offsets and tolerance — pure HTTP without rendering canvas positions/puzzle data cannot solve them natively. |
| `PrivateCaptcha/PrivateCaptcha` | 198 stars, licence metadata `NOASSERTION`, pushed 2026-12-26 | Self-hostable privacy-first PoW CAPTCHA service in Go. README features: adaptive challenge difficulty, custom rules, and **"compute- and memory-hard proof-of-work"**. | Shows PoW family beyond SHA-256 (memory-hard PoW exists — a naive SHA-256-only PoW runner will not solve a memory-hard variant). PoW spec entries must name exact algorithm (`sha256_anubis` implemented and verified; other PoW algorithms added only when their public spec/test vectors are read and golden-tested). |
| `a-ve/wicketkeeper` | 231 stars, licence metadata `NOASSERTION`, pushed 2026-01-18 | Go backend + embeddable JS client PoW captcha; README describes stateless **signed JWT** challenge/response, **Redis Bloom filter** replay prevention, configurable PoW difficulty. | Illustrates replay protection: even if PoW is solved natively, each challenge token is single-use via Bloom filter, so PoW solution cannot be cached or replayed across calls. Also marks backend as Go 1.23. Treat non-verified hash specifics as unverified until source read. |

### 5.3 Pure-Go JS runtime for optional computation sandbox (`goja`)

- `github.com/dop251/goja`: 7,242 stars, MIT, pushed **2026-12-26**, not archived. `go.mod` declares `go 1.26.0` and requires
  `Masterminds/semver/v3 v3.5.0`, `dlclark/regexp2/v2 v2.11.0`, `goja_nodejs` at a 2021 pseudo-version (`v0.0.0-20211022123610-...` — note `goja_nodejs`
  repository itself was last pushed 2026-12-04, 447 stars, MIT, so goja's pinned version is old relative to that repo's HEAD), `go-sourcemap`,
  `goccy/go-yaml`, `google/pprof`, `golang.org/x/text`.
- Sandbox primitives verified in `runtime.go` (master branch read 2026-12-26):
  - `Runtime.RunProgram(p *Program)` runs a precompiled program (`goja.Compile(...)`).
  - **`Runtime.Interrupt(v interface{})`** interrupts running JS execution (`r.vm.Interrupt(v)`), and **`Runtime.ClearInterrupt()`** resets the
    interrupt flag for reuse (comment in source: "ClearInterrupt resets the interrupt flag. Typically this needs to be called before the runtime
    is made available for re-use if there i[s an interrupt]" — read full doc in implementation phase).
  - **`Runtime.SetMaxCallStackSize(size int)`** limits function call depth; exceeding it throws `*StackOverflowError` returned as error — direct
    defence against infinite recursion.
- Security boundary facts: `goja.New()` starts with ECMAScript built-ins and **no** `require`, filesystem, network, `process`, or DOM globals unless
  the Go host explicitly registers them. That makes default host bindings safe (no exfiltration or local file read from JS).
- **Critical limitation — no per-runtime heap quota:** `Interrupt` is delivered at JS execution safe points (loop backedges, function calls), not
  as a hard OS memory limit. A single statement allocating a gigantic array/string (`"x".repeat(1<<30)`) can consume large memory before an
  interrupt fires. Therefore `js_computation_sandbox` must be restricted by policy: disabled by default, enabled only for named challenge classes
  in spec, source byte cap (e.g. <= 128 KiB), only run pure challenge compute functions with small bounded input strings, fresh `Runtime` per run
  (never reuse after a panic/fatal memory event — `ClearInterrupt` is for normal interrupt recovery on a clean runtime, but fresh instance is
  safer and still ~sub-millisecond), timeout (default 250ms), `SetMaxCallStackSize` (default 64). Never stub fake browser fingerprint surfaces
  (canvas/WebGL/navigator lies) to try to trick reCAPTCHA/Turnstile — low expected pass and high complexity.

### 5.4 Pure-Go TLS and HTTP profile transports — exact integration constraints with stdlib `net/http`

Under O1 these are pure-Go Go modules (no browser binary, no cgo). Whether to use them at all is a separate MADR decision; here is what is proven
about integrating them:

- **`refraction-networking/utls`** (2,674 stars, BSD-3-Clause, last push 2026-11-18; README and source `u_conn.go`, `u_common.go`, `conn.go`):
  - Fork of `crypto/tls` for ClientHello fingerprinting resistance. README warns explicitly: **"Parroting could be imperfect, and there is no
    parroting beyond ClientHello"** — TLS only, not HTTP/2 SETTINGS/headers, cookies, JS, or behaviour. It also recommends keeping and reusing a
    working randomised fingerprint rather than constantly changing fingerprints ("avoid suspicious behavior of constantly changing fingerprints").
  - Type incompatibility with `net/http`: `type UConn struct { *Conn; ... }` (`u_conn.go:29-30`) embeds uTLS's own forked `*utls.Conn`, not
    `*crypto/tls.Conn`; `(*utls.Conn).ConnectionState()` (`conn.go:1625`) returns uTLS's own `ConnectionState` struct (`u_common.go:263`, its own
    struct definition, not a type alias to `crypto/tls.ConnectionState`). stdlib `http.Transport` type-asserts TLS conns to `*tls.Conn` for
    `ConnectionState` and ALPN-driven HTTP/2 upgrade. Returning `*UConn` from a custom `DialTLSContext` therefore does **not** automatically give
    working HTTP/2 and `resp.TLS` metadata — you must wire HTTP/2 explicitly (`x/net/http2` or another client wrapper). That is why OpenSERP and
    `retrieval-go` use wrapper clients instead of `UConn` straight into `net/http`.
  - Also if a `uTLS` `ClientHelloID` like `HelloChrome_155` is chosen, the HTTP `User-Agent` and `Sec-CH-UA` major should match `155` — pairing a
    Chrome 133 UA with a Chrome 155 ClientHello creates a version mismatch (OpenSERP explicitly pairs `Chrome_133` -> UA major 133 etc. in
    `core/http_client.go:31-38` for this reason). If O4 per-search UA rotation rotates among profiles while TLS profile stays fixed or absent,
    coherence check fails. Mitigation: ProfileSpec binds `tls_profile_id` to the exact profile, or `transport_profile_mode: stdlib_only` keeps no
    false TLS claim while varying UA only within same-family coherent profiles (and engine measures actual block rates in BuntDB).
- **`github.com/bogdanfinn/tls-client` + `fhttp`** (1,994 stars BSD-3-Clause / 72 stars `fhttp` — check licence file of `fhttp` before any code copy:
  GitHub API licence field returned `null`; avoid vendoring `fhttp` code without licence clarity; module import is normal Go build):
  - `tls-client` README `HttpClient` interface (`Do(req *http.Request) (*http.Response, error)`, `SetCookieJar(jar http.CookieJar)`) writes `http`
    for **`github.com/bogdanfinn/fhttp`**, not stdlib `net/http` (README imports `http "github.com/bogdanfinn/fhttp"`). We verified `fhttp/jar.go`
    declares `CookieJar` methods with `[]*Cookie` where `Cookie` is `fhttp.Cookie`. In Go, `func() []*fhttp.Cookie` and `func() []*http.Cookie` are
    **different interface signatures**, so our stdlib `BuntDBJar` **cannot** be passed directly to `SetCookieJar` and `req` passed to `Do` must be a
    constructed `fhttp.NewRequestWithContext`. OpenSERP `core/http_client.go` does exactly this conversion and `convertRawResponse` back to stdlib.
  - Its `go.mod` (`master`) adds 11 direct requirements (`fhttp`, `quic-go-utls`, `utls` fork `v1.8.3-barnius`, `websocket` fork, `uuid`, `bdandy/go-socks4`, `hpkp`, etc.)
    plus Brotli/zstd/compress indirect deps. Features in README: HTTP/1.1, HTTP/2, HTTP/3, TLS and HTTP/3 fingerprints, custom header ordering, cookie jar management, proxy
    support. Custom header order via `fhttp.HeaderOrderKey` and HTTP/2 pseudo order via `http.PHeaderOrderKey` (`fhttp/header.go:37,42`).
- **Stdlib HTTP/3 status in Go 1.27.5:** `net/http/transport.go:1845-1846` returns error
  `http: Transport.Protocols contains HTTP3, but Transport does not support HTTP/3` when `Protocols` enables only HTTP3 without custom `h3Transport`.
  So browsers that negotiate QUIC/HTTP/3 have another transport difference from default stdlib Go. Adding `quic-go` HTTP/3 support is pure Go (L1)
  but pulls a large QUIC dependency tree — not minimal L1 baseline.

Recommendation under O1 and "leveraging idiomatic standard http library":

1. **Default transport is stdlib `net/http` with one shared `http.Transport`** (tuned `Protocols`, `MaxConnsPerHost`, `ResponseHeaderTimeout`,
   `IdleConnTimeout`, `DisableCompression: false` leaving `Accept-Encoding` unset for automatic gzip). Headers per profile are coherent at HTTP
   semantic level (`User-Agent`, `Sec-CH-UA` family, `Sec-Fetch-*` per context, `Accept`, `Accept-Language`).
2. Put all HTTP calls behind `type HTTPDoer interface { Do(req *http.Request) (*http.Response, error) }` — engine logic never calls `http.DefaultClient`
   or Playwright. If owner later wants pure-Go TLS-profile parroting, an adapter (`req/v3` or `tls-client` with a BuntDB `fhttp` cookie adapter)
   implements `HTTPDoer` and is selected by `EndpointSpec.transport_profile_id` via its own dependency MADR and benchmarks.

### 5.5 Other Go libraries quick verdicts

| Need | Candidate (metadata read 2026-12-26) | Verdict under L1 |
| :--- | :--- | :--- |
| HTML parse + CSS | `x/net/html` v0.64.0 and `goquery` v1.14.0 + `cascadia` v1.3.5 (already direct/indirect in `go.mod:6,17,23`) | Keep. No new modules. `cascadia` compiles selectors once (`cascadia.Compile` or `cascadia.QueryAll` — verify compile API: cascadia exposes `Compile(sel string) (Matcher, error)` and `QueryAll(n *html.Node, m Matcher) []*html.Node`; goquery also caches nothing per query, so compile matchers in `Spec` load via cascadia or reuse `goquery` with pre-compiled matcher via `Matcher` wrapper). |
| XPath | `antchfx/htmlquery` | Not needed when CSS selectors + `x/net/html` traversal suffice; avoid new module. |
| RSS/Atom parse | stdlib `encoding/xml` vs `mmcdole/gofeed` (2,894 stars, MIT, pushed 2026-12-26) | Bing News RSS needs only `rss/channel/item` fields (`title`, `link`, `description`, `pubDate`, `guid`) — stdlib `encoding/xml` with bounded struct and `io.LimitReader` avoids a new module. `gofeed` only if full Atom/media namespace support later needed (MADR). |
| Token bucket rate limit | Stdlib mutex + clock vs `golang.org/x/time/rate` (`v0.16.0` indirect `go.mod:62`) | Stdlib ~60 lines with injectable clock avoids promoting `x/time/rate` to direct (which would still be a MADR-named dependency). If `x/time/rate` chosen, MADR must name it. |
| Request coalescing | `golang.org/x/sync/singleflight` (`v0.25.0` direct) | Already in module; extend from VQD-only to full search request dedup and token fill dedup. |
| `robots.txt` parse | Stdlib hand-rolled RFC 9309 matcher vs `github.com/temoto/robotstxt` (291 stars, MIT, last push 2026-05-25 — repo last push more recent than its `v1.1.2` tag date from 2021 noted in `0023-REPORT-self-contained-provider-engine.md`; that report treated release-tag age as activity age) | Hand-rolled ~150 lines + RFC table tests keeps zero new modules (recommendation in `0023-REPORT-self-contained-provider-engine.md` stands). |
| OAuth2 / Entra ID for keyed APIs | Stdlib HTTP token form POST vs `golang.org/x/oauth2` (`v0.38.0` already indirect `go.mod:59`) | Only needed if Web IQ Entra ID or Google OAuth auth chosen; API-key header mode needs zero OAuth module. |

## 6. Unified schema-driven engine architecture (L1)

### 6.1 Package layout and boundaries

All code lives inside the existing module `github.com/maccavelli/mcp-server-duckduckgo` (no new Go module in this repo):

```text
internal/
  engine/
    client.go, web.go, image.go, news.go, video.go, google.go, bing.go, bing_web.go, books.go, runner.go
      # existing entry points retained during migration, progressively delegating to SpecEngine (no browser calls)
    spec/
      schema/
        provider-spec.schema.json        # canonical schema (written to common keyword subset; $defs layout)
        meta.json                        # generator metadata required by interim acp-derived loader ({version, agentMethods:{}, clientMethods:{}})
      providers/
        duckduckgo.json                  # embedded specs per provider; include all endpoint variants
        google.json
        bing.json                        # includes bing_news_rss variant and bing html variants
        openlibrary.json
      profiles.json                      # embedded ProfileSpec catalog with verified version/date provenance
      specs.go                           # //go:embed loading, LoadSpec bytes, generated Validate + ValidateSemantics + strict keys
      types_gen.go, constants_gen.go     # generated by interim specgen (later by go-schemagen), never hand-edited
      runtime_validate.go                # small hand-written ValidationError / validation shim for interim generator
    specgen/
      cmd/                               # package main for go generate (interim acp-go-sdk2-derived core; deleted at go-schemagen migration)
      internal/...                       # or subpackages model/load/emit/output/util adapted per §12
      PROVENANCE.json                    # upstream repo, commit, files copied, sha256 hashes, adaptations list
      LICENSE                            # Apache-2.0 text for copied generator code
      NOTICE                             # attribution notice preserving upstream notices
    runtime/
      engine.go                          # SpecEngine orchestration (HTTPDoer seam, pipeline steps)
      doer.go                            # HTTPDoer interface + stdlib net/http Transport pool factory
      tokens.go                          # TokenSpec executor (VQD, CSRF, flow URLs, singleflight)
      cookies.go                         # namespaced BuntDBJarV2 (or moved internal/store/cookies_v2.go)
      forms.go                           # HTML FormFlow (successful controls, pagination form replay, consent, same-origin)
      unwrap.go                          # local URL unwrap (Bing /ck/a, DDG uddg, Google /url) with scheme validation
      refresh.go                         # meta refresh and Refresh header parser (streaming tokenizer)
      pow.go                             # SHA-256 PoW with work/deadline budgets (Anubis algorithm)
      svgcaptcha.go                      # inline SVG text extraction + arithmetic parser (no JS)
      jssandbox.go                       # optional goja sandbox (only if L1-js MADR approved; build-tag or interface isolated)
      classify.go                        # ChallengeClassifier and StatusInterpreter from spec rules
      status.go                          # HTTP status + provider error schema decision table
      profile.go                         # Profile catalog, coherence invariants, shuffle-bag selection
      lanes.go                           # Persona Lanes and adaptive sticky/per-search state machine (O4)
      endpoints.go                       # EndpointSpec registry, discovery, utility ranking, pivot (O6)
      limiter.go                         # token bucket + spacing jitter + concurrency weight accounting + AIMD
      backoff.go                         # Retry-After all formats + JSON retryAfter formats + exponential jitter backoff
      breaker.go                         # circuit breaker with single half-open probe
      policy.go                          # adaptive action selection (contextual utility / bandit with safe bounds)
      metrics.go                         # BuntDB checkpoints, EWMAs, status histograms, decision ledger
```

Boundary rules:

- MCP handlers (`internal/handler/...`) keep their current input/output contracts (`models.SearchResponse` per `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`, `session_id` and
  `fetch_status` outcomes per `0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md`). SpecEngine returns the same `[]models.SearchResult` or typed
  provider outcome error mapped to `isError`
  with structured provider details; handlers never learn about BuntDB keys or profiles.
- All network I/O goes through `HTTPDoer` (`Do(*http.Request) (*http.Response, error)`). Default is `*http.Client` with stdlib `Transport`. Tests
  inject a scripted fake `HTTPDoer` or `httptest` server — zero external network in `go test ./...`.
- All persistent state goes through typed methods on a `StateStore` wrapping `*buntdb.DB` — engine components never run raw BuntDB transactions
  with inline network calls inside them.

### 6.2 Complete `ProviderSpec` schema blocks

Canonical format file: `internal/engine/spec/schema/provider-spec.schema.json` (JSON Schema draft 2020-12 document using `$defs` for all named types;
interim acp-derived loader reads `$defs`; `ProviderSpec` is `$defs.ProviderSpec`). Decoding into generated types runs:

1. `specgen` strict JSON key check (`refuseUnknownKeys` pass against generated property lists — closes `additionalProperties:false` gap, §12),
2. generated `Validate()` (schema bounds `minimum`/`maximum`/`minLength`/`enum`/`required`/`minItems: 1`),
3. `ValidateSemantics()` (regex compile, selector compile, URL scheme/host checks, durations, rule shadowing, budget invariants — §12.5).

Blocks of `ProviderSpec`:

| Block | Fields (enums and nested structures) | Behaviour and guardrails |
| :--- | :--- | :--- |
| `id`, `display_name`, `version`, `schema_version` | `id` string pattern checked semantically (`^[a-z0-9_-]{2,64}$`), `display_name`, `version` integer >=1 | `version` bumps whenever endpoint/selector semantics change so BuntDB cached facts from older spec versions are ignored (`min_spec_version` check on read). |
| `tools` | list of tool names (`web`, `images`, `news`, `videos`, `books`) and optional `sources` mapping `Source` display strings | Keeps `SearchResult.Source` strings consistent with handler/tests. |
| `policy` / `terms` | `terms_url`, `terms_read_on`, `robots_url`, `terms_facts` list of short fact strings, `automated_access` (`allowed`, `keyed`, `unclear`, `disallowed`), `robots_policy` (`record_only` / `respect` — default set explicitly in owner config/MADR per O2), `robots_facts` list of host -> summary strings, `result_storage` (`none_transient`, `memory_call_only`, `ttl_cache`), `result_cache_max_ttl`, `snippet_char_limit` (int, e.g. `200` for Web IQ, `0` = no special cap beyond `MaxSnippetLength`), `require_attribution` bool | `result_storage` drives BuntDB caching: `memory_call_only` and `none_transient` never write result bodies to BuntDB (Web IQ §3.2.15 compliance). `robots_policy` makes owner stance explicit and auditable rather than hidden. |
| `egress` / `limiter_group` | `limiter_group` string (default = provider `id`; set `duckduckgo` across all DDG subdomains/hosts) | Ensures switching between `html.duckduckgo.com`, `lite.duckduckgo.com`, and `duckduckgo.com` does not multiply per-IP request rate against one backend. |
| `transport` | `http1_only` bool (set true dynamically for 505 pin — spec field is default), `connect_timeout_ms`, `response_header_timeout_ms`, `client_timeout_ms` (<= remaining ctx), `tls_handshake_timeout_ms`, `idle_conn_timeout_ms`, `body_limit_bytes` (default 4 MiB HTML, 2 MiB JSON, 1 MiB RSS), `preview_limit_bytes` (default 256 KiB — enough for head/DOM forms without 10 MiB buffer), `max_idle_conns`, `max_idle_conns_per_host`, `max_conns_per_host` (cap >= concurrency ceiling), `disable_compression` (`false` always — stdlib gzip) | One shared `http.Transport` per `transport_profile` (not one per request). `Protocols` configured once; when HTTP/1.1 pin requested for a specific `505` host, use prebuilt HTTP/1-only Transport variant (`Protocols` HTTP1 only) rather than mutating shared Transport. |
| `identity` / `profiles` | `pool_id` referencing embedded `profiles.json` or inline profiles, `default_mode` (`session_sticky_profile` or `per_search_rotation`, per O4 default `session_sticky_profile`), `mode_policy` (`fixed` or `adaptive_sticky_then_per_search` default adaptive), `honest_ua` string optional (used when `mode: honest_product` or provider like Open Library requires identification) | Profiles are atomic bundles (§8.2). Never pick `User-Agent` from one list and `Sec-CH-UA` from another. |
| `rotation_policy` (O4) | `sticky_max_consecutive_blocks` int (proposal default `2`), `per_search_min_searches` int (proposal `3`), `per_search_max_searches` int (proposal `12` — bounded trial before re-testing sticky on real traffic), `per_search_min_interval_ms` int (minimum spacing between searches that rotate persona so per-search mode cannot burst > limiter), `cooldown_after_per_search_blocks_ms` int (if per-search also gets N consecutive blocks, return to sticky + provider cooldown), `shuffle_bag` bool (`true` — no repeats until pool exhausted), `block_scope_attribution` (`{enabled: true, distinct_fresh_lanes_threshold: 2, window_s: 60}`) | Explicit tunable numbers live in spec and BuntDB session state, with plant tests verifying limits. Details and state machine in §8.4. |
| `cookies` | `jar_scope` (`per_lane` default — every Persona Lane has its own jar namespace; `per_session`; `ephemeral` for generic `fetch_url`), `persist_across_restart` (`false` default for session cookies; `true` only for explicit consent/preference cookies if owner wants), `max_cookie_ttl` (24h cap), `preferences` map of name->value template set client-side on new jar (`kp`, `kl` preference cookies — only non-CAPTCHA preference cookies; never seed clearance/captcha cookies by hand), `allowed_cookie_domains` list of registrable domain suffixes for this provider, `allow_cross_origin_redirect_cookies` (`false` — jar domain rules already enforce) | Cookie store keyed with `path` in key, RFC default-path, host-only flag, path-length sorting, SameSite stored faithfully (enforcement limitation documented). Changing a Lane's profile does not carry old lane cookies unless lane is reused intentionally. |
| `tokens[]` | `TokenSpec` items (see §6.3) | Generalises VQD, CSRF hidden/meta tokens, flow `d.js` URL discovery, PoW challenge context. |
| `headers` | `base` map of static header name->value template, `by_context` map (`html_navigation`, `html_form_post`, `xhr_json`, `rss`, `api_json`) of header maps, `referer_policy` (`from_previous_meta_or_header`, `origin_of_source`, `explicit_same_origin`, `none`), `emit_sec_fetch` (`true`/`false` — only when profile family supports and context map has matching values), `emit_client_hints` (`true`/`false` — only when profile has coherent hints), `accept_encoding_mode` (`transport_gzip` only supported value in L1-core) | Templates can only reference approved variables (`query`, `token:<id>`, `prev_origin`, `locale`, `scheme_host`) — no arbitrary code evaluation. Forbidden header names rejected at spec load (`Host` handled via URL/`req.Host` rules, `Content-Length` automatic, `Connection`/`Keep-Alive`/`Transfer-Encoding` rejected — Hop-by-hop never manually set on H2). |
| `endpoints[]` | `EndpointSpec` items (see §6.4) | Multiple variants per tool for O6 pivoting (e.g. DDG web has `html_sub`, `html_root`, `lite_sub`, `lite_root`, optional verified `djs_flow`). |
| `response` (default) + per-endpoint override | `format` (`html`, `json`, `rss`), `expect_media_types` list of base media types, `item` CSS selector (compiled via cascadia at load) or `json_items_path` (`["results"]`), `fields` map of result field -> `FieldSpec` (`selector` list of ordered fallback selectors, `attr` or `text`/`html_strip` or `json_key`, `url_unwrap` mode, `required` bool, `fallback_text` e.g. avoid hardcoded "Image result" by reading alt attribute), `image_url_fields` (`full` selector/JSON key vs `thumbnail` selector/JSON key mapped to `ImageURL` vs `Thumbnail` per `0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md` direction), `drop_if` rules (`url_host_path` / `url_prefix` / `selector` for ads, relative `/y.js`), `ad_markers` selectors (optional `include_ads: false` default for organic), `empty_indicators` CSS selectors or text patterns (`div[data-testid='no-results']`, `div[class*='no-results']`, `there are no results for`), `zero_results_regex` (`\b0 results\b` word-boundary pattern as string field compiled in `ValidateSemantics`) | Result parsing happens once on classified non-challenge body. Unwrapped target URLs used for dedupe (`web.go` dedupes by `URL`, so unwrapping fixes duplicate DDG/Bing redirect links). Empty legitimate page returns empty slice with nil error — caller/handler decides zero-result message, provider health does not record failure. |
| `challenge` | `rules[]` ordered first-match (`id`, `class`, `confidence` (`high`/`medium`), `priority` int, `when` predicate object: `status_in` ints, `media_type_in` strings, `headers` list of `{name, op: equals/contains_prefix/present, value}`, `final_url_host_suffix` / `final_url_path_contains` strings, `dom_selectors` list of CSS selectors (AND or ANY group via `any_dom`/`all_dom`), `script_or_iframe_host_suffixes` list of host suffixes extracted from parsed `script[src]`/`iframe[src]` `url.Parse` hostnames — never raw substring URL match, `body_prefix_contains` strings only for narrow token markers like `__cf_chl_jschl_tk__`), `all_of` bool | Rule precedence explicit. Bare `Please try again` banned by `ValidateSemantics` denylist check on spec load! Broad string markers like `"anomaly"` alone flagged by spec linter unless scoped to attribute/class or paired with `form`/`div` selectors. |
| `limits` | `published` nullable object `{rps, window_ms, burst, per_day, max_concurrency, source_url, read_on}` (`null` when none published), `default` `{rate, per_ms, burst, max_concurrency, min_interval_ms, interval_jitter_ms}` (e.g. DDG `1` per `2000` ms, burst `1`, concurrency `1`), `concurrency_mode` (`aimd` default with `increase_every_successes` 20, `decrease_factor` 0.5 floored at 1 — never above `min(published, configured)`), `headers_honour` list (`retry_after`, `x_ratelimit_brave_style`, `ratelimit_draft`, `webiq_body_retry_after`), `shared_limiter_group` ref | Published values are hard ceilings. Default unpublished values are conservative placeholders labelled in spec comments/docs. |
| `backoff` | `base_ms` (default 1000), `factor` (default 2.0 — float/number keyword allowed), `max_ms` (default 60000 for transient per-call backoff; cross-call open breaker cap separate e.g. 1h), `jitter_mode` (`full` default — AWS-style full jitter formula), `honour_retry_after` (`true`), `challenge_base_backoff_ms` (proposal default 300000 = 5m initial open backoff on confirmed challenge, escalating 5m -> 15m -> 1h cap), `suspended_times_reference` object optional (record SearXNG reference defaults as context data, not provider truth — see §10.4) | Exponential backoff with full jitter computed deterministically in tests via injected RNG (`math/rand/v2` PCG seeded per test or `math/rand` source interface — pick stdlib source interface so no global rand lock contention). |
| `breaker` | `failure_threshold` (default 3 consecutive provider-attributed failures; challenge opens immediately), `open_backoff_ms` (default from `backoff.challenge_base_backoff_ms` for challenge, shorter for transient 5xx), `max_open_backoff_ms` (default 1h), `half_open_max_inflight` (**always 1** in implementation; schema constant `const: 1` so no spec can set unbounded half-open concurrency) | `const` keyword is supported by `acp-go-sdk2` generator (`keywords.go`). Half-open probe is next real user call — no synthetic background traffic. |
| `status_rules[]` (O8) | Ordered status override rules `{id, status_in, conditions (media type / body json field errorCode enum or prefix / header present), decision: StatusDecisionTemplate}` — see §10.3 for `StatusDecision` fields and default status table | Spec overrides global default status table only where provider-specific facts exist (DDG 202, Web IQ 202/410/415/430/520/523/524, Google `/sorry/`, Bing 403 captcha). Global defaults cover everything else. |
| `actions` / `resolution_policy` | Ordered handler bindings per challenge/response `class` -> `ActionSpec` (`type` enum, parameters, hard budgets). Default for commercial CAPTCHA classes is `fail_and_backoff` + failover (no external solver per O3). Native resolvable classes map to native action handlers below. | Each action type has a compile-time allowlisted Go handler (`ActionHandler` registry); spec cannot name arbitrary functions or URLs outside policy. |

### 6.3 `TokenSpec` (generalising VQD, CSRF, pagination, and flow URLs)

`TokenSpec` fields:

| Field | Type and constraints | Notes |
| :--- | :--- | :--- |
| `id` | string (`minLength: 1`), e.g. `"vqd"`, `"csrf"`, `"djs_url"` | Referenced by endpoint params via `from: token`, `token: "vqd"`. |
| `kind` | enum: `form_token` (VQD/CSRF text value), `url_flow` (full extracted URL like `d.js` link), `challenge_context` (PoW challenge string/difficulty bundle) | `url_flow` stores full URL string in token slot; parameter injection can read fields from it. |
| `from_step` | string endpoint/step ID (e.g. `"ddg_js_root"` or same endpoint's form step) | Token acquired by executing that step with current Persona Lane (`profile_id` + jar) before the target request. |
| `extract` | array (`minItems: 1`) of `ExtractRule` (`type` enum `dom_attr`, `dom_input_value`, `url_query_param`, `json_string`, `regex`; `selector` string, `attr` string, `param` string, `json_path` string array, `pattern` string — **string property holding regex source**, `group` int default 1, `max_len` int default 512 max 4096) | Tried in order; first valid non-empty result wins. Validation of value: non-empty after `strings.TrimSpace`, length <= `max_len`, for `form_token` matches safe token charset `^[A-Za-z0-9._~-]{4,512}$` (rejects HTML quotes/spaces/code). URL values validated http/https. |
| `cache` | `key_fields` list of enum strings (`query_norm`, `locale`, `safesearch`, `profile_id`, `lane_id`, `jar_id`, `endpoint_id`), `ttl_ms` int (`minimum: 1000`, default 300000 for VQD), `single_flight` bool (`true`), `max_uses` int optional (`0` = unlimited until TTL/invalidation — set e.g. experimental observation counter without hard limit unless spec sets) | `lane_id` or `profile_id` included by default for VQD (`profile_id` default `true`) so rotating per-search persona does **not** reuse old persona's VQD. Scope key hashed with SHA-256 for BuntDB key. |
| `invalidate_on` | array of classifier outcome / reason codes (`challenge_any`, `ddg_anomaly`, `json_html_mismatch`, `status_403_challenge`, `status_429`, `status_401_block`) | On match, engine runs `tx.Delete` on all matching token keys for the current lane/scope **and** updates token stats `age_at_invalidation` and `use_count_at_invalidation`. |
| `single_use` | bool (`false` for VQD; `true` for one-time form nonces when declared by spec) | Single-use tokens bypass cache return after first submit and are never shared across concurrent calls. |

Native VQD `extract` order recommended for DDG (§4.1.2 verified DOM sources):

1. `dom_attr` selector `input[name="vqd"]` attr `value` (covers any attribute order on no-JS HTML pages).
2. `url_query_param` selector `link#deep_preload_link[href*="d.js"]` with fallback selector `link[rel="preload"][href*="d.js"]` — param `vqd` from parsed URL query.
3. `regex` pattern `vqd="([A-Za-z0-9._-]{4,512})"` (escaped in JSON string) and second `regex` pattern `vqd='([A-Za-z0-9._-]{4,512})'` — strict character
   class replaces `vqd=([^&]+)`.

### 6.4 `EndpointSpec` (O6 optimal-endpoint pivot unit)

Each entry is a complete self-contained fetch contract so pivoting changes parser and token flow together:

| Field | Fields | Purpose |
| :--- | :--- | :--- |
| `id`, `tool`, `enabled` | `id` unique within provider, `tool` enum, `enabled` default true (optional `const`/bool default handled by validator) | Identifies candidate endpoint in BuntDB ranking keys and logs (log `endpoint_id`, never full URL with tokens). |
| `method`, `url` | `GET` or `POST` (`enum`), `url` https absolute URL string | Base URL. Redirect discovery may update effective canonical URL per origin — record in BuntDB `s2:endpoint` (`canonical_url`), never silently rewrite to external origin without policy check. |
| `context` | enum `html_navigation`, `html_form_post`, `xhr_json`, `rss`, `api_json` | Selects matching `headers.by_context` and `Sec-Fetch-*` group. |
| `params[]` | items `{name, from: query/const/token/locale/safesearch/freshness/max_results/offset/page/url_flow_param, value, token, optional, omit_when_empty}` | Builds `url.Values` deterministically; GET -> query string, POST -> `application/x-www-form-urlencoded` body (or `url_query_and_form` if spec explicitly says form fields on query — avoid Djarvur ambiguity by defaulting POST fields to form body per WHATWG form rules). Tokens and `q` always percent-encoded by `url.Values.Encode()`. |
| `pagination` | `mode` (`none`, `params_offset`, `params_cursor`, `form_replay`, `url_from_dom`), `next_selector` (for `form_replay`/`url_from_dom`), `offset_param` (`s`/`start`/`first`), `offset_base` (int), `offset_step` (int — e.g. 10+15k vs 25 vs 100 per endpoint), `page_param` (`first` 1-based for Bing with `FORM=PORE`), `extra_params` map (like `FORM=PORE`), `max_pages_per_call` (hard cap default 3) | `form_replay` collects the server-rendered next-page `<form>` hidden/inputs and submits with form's real `method`/`action` (carries `vqd` naturally). `max_pages_per_call` bounds loop; stops when no next link/form, zero new results, or duplicate cursor. |
| `token_refs[]` | token IDs required before calling (`["vqd"]`) | If token acquisition fails due to challenge/refusal, endpoint skips with reason `token_unavailable` (does **not** call target endpoint without VQD — SearXNG lesson that requesting page 2/media without VQD flags bot and lowers IP reputation). |
| `headers_override` | optional map merged over context headers | Endpoint-specific `Accept` or `Content-Type` (multipart forms handled by form builder, not static string). |
| `response` | full parser config (same shape as §6.2 `response`) | `html_sub` uses `.web-result` selectors; `lite` uses Lite selectors; JSON `i.js` uses JSON path parser; pivot switches parser automatically. |
| `challenge_overrides` | optional extra rules appended before provider base rules | Endpoint-specific signals (e.g. `i.js` JSON endpoint serving HTML vs HTML page anomaly modal). |
| `transport_profile_id` | optional string (`stdlib_default` default; HTTP/1.1 pin variants automatic on 505) | Future L1-tls-profile binding point; absent by default. |

### 6.5 Worked example spec fragment (DuckDuckGo web + media, abridged JSON but structurally complete for core blocks)

Illustrative of schema shape — values like `default` TTLs and limits are proposals, not DDG published figures:

```json
{
  "id": "duckduckgo",
  "display_name": "DuckDuckGo",
  "version": 1,
  "schema_version": 1,
  "tools": ["web", "images", "news", "videos"],
  "policy": {
    "terms_url": "https://duckduckgo.com/terms",
    "terms_read_on": "2026-12-26",
    "automated_access": "unclear",
    "robots_policy": "record_only",
    "result_storage": "ttl_cache",
    "result_cache_max_ttl_ms": 600000,
    "snippet_char_limit": 0
  },
  "limiter_group": "duckduckgo",
  "identity": {
    "pool_id": "browser_coherent_v1",
    "default_mode": "session_sticky_profile",
    "mode_policy": "adaptive_sticky_then_per_search"
  },
  "cookies": {
    "jar_scope": "per_lane",
    "persist_across_restart": false,
    "max_cookie_ttl_ms": 86400000,
    "preferences": {"kp": "1"},
    "allowed_cookie_domains": ["duckduckgo.com"]
  },
  "tokens": [
    {
      "id": "vqd",
      "kind": "form_token",
      "from_step": "ddg_js_root",
      "extract": [
        {"type": "dom_attr", "selector": "input[name=\"vqd\"]", "attr": "value", "max_len": 512},
        {"type": "url_query_param", "selector": "link#deep_preload_link[href*=\"d.js\"]", "param": "vqd", "max_len": 512},
        {"type": "regex", "pattern": "vqd=\"([A-Za-z0-9._-]{4,512})\"", "group": 1, "max_len": 512},
        {"type": "regex", "pattern": "vqd='([A-Za-z0-9._-]{4,512})'", "group": 1, "max_len": 512}
      ],
      "cache": {
        "key_fields": ["query_norm", "locale", "safesearch", "profile_id"],
        "ttl_ms": 300000,
        "single_flight": true,
        "max_uses": 0
      },
      "invalidate_on": ["challenge_any", "ddg_anomaly", "json_html_mismatch", "status_403_challenge", "status_429"],
      "single_use": false
    }
  ],
  "limits": {
    "published": null,
    "default": {"rate": 1, "per_ms": 2000, "burst": 1, "max_concurrency": 1, "min_interval_ms": 1500, "interval_jitter_ms": 500},
    "headers_honour": ["retry_after"]
  },
  "backoff": {"base_ms": 1000, "factor": 2, "max_ms": 60000, "jitter_mode": "full", "honour_retry_after": true, "challenge_base_backoff_ms": 300000, "max_open_backoff_ms": 3600000}
}
```

All duration fields in `ProviderSpec` are integer milliseconds (`ttl_ms`, `result_cache_max_ttl_ms`, `max_cookie_ttl_ms`, `base_ms`, etc.)
so generated Go fields are `int64` and generated `Validate()` enforces numeric `minimum`/`maximum` bounds directly without string duration
parsing. Semantic validation (`ValidateSemantics`) additionally checks each duration is within its maximum-allowed milliseconds cap before
multiplying by `time.Millisecond` to prevent `time.Duration` overflow.

## 7. Page elements, URL unwrapping, and native resolution methods (O3)

### 7.1 Finding page elements natively in Go — real capabilities and boundaries

What works at L1 with `x/net/html` + goquery/cascadia:

- Parse static HTML into DOM tree (`x/net/html.Parse` or `goquery.NewDocumentFromReader` on bounded reader). Tokenizer streaming mode
  (`x/net/html.NewTokenizer`) extracts `<meta http-equiv="refresh">`, `<link id="deep_preload_link">`, `<form>` hidden inputs, and `<script>` src
  hosts from the first chunk **without** building a multi-MiB DOM — OpenSERP `googleRefreshLocation` uses exactly this tokenizer pattern.
- CSS selectors via precompiled `cascadia` matchers: IDs, classes, attributes (`[data-testid='result']`, `[name='vqd']`, `[data-sitekey]`), descendant
  and child combinators, `:not(...)`, `:has(...)` (`cascadia` supports `:has` — OpenSERP uses `div.tF2Cxc:not(:has(div.tF2Cxc))` with goquery, which
  uses cascadia underneath; verify chosen cascadia version supports `:has` in unit test before relying on it — golden test covers).
- Ordered selector fallback lists (`selectors` array tried in order, first non-empty match set wins — OpenSERP pattern): resilient to SERP DOM
  variants without branching code. Examples for spec data:
  - DDG result item candidates: `article[data-testid='result']:not([data-testid='ad'])` / `article[data-testid='result']`, then `.web-result` (for `/html`
    pages), then `li[data-layout='organic']` — **separate selectors per endpoint variant** rather than mixing incompatible layouts on one selector.
  - DDG link: `a[data-testid='result-title-a']`, `a.result__a`, `h2 a`, `h3 a`. Title: `h2`, `.result__title`. Description: `div[data-result='snippet']`,
    `.result__snippet`.
  - DDG captcha form landmarks: `form#challenge-form` (SearXNG), `form[action*='anomaly']` (OpenSERP), `input[name='challenge']` (OpenSERP), `[data-sitekey]`
    inside challenge form. Empty indicators: `div[data-testid='no-results']`, `div[class*='no-results']`, `div[data-result='no-results']`.
  - Bing items: `#b_results > li.b_algo` primary (scopes main column so carousels reusing `b_algo` excluded — OpenSERP pattern) and fallback `li.b_algo`;
    ads `#b_results > li.b_ad` / `li.b_ad`; title `h2 a`, fallback `h2` text / `a[aria-label]` attribute; description `div.b_caption p`, `div.b_caption div`.
  - Google items: `div.tF2Cxc` (or `div.tF2Cxc:not(:has(div.tF2Cxc))` if cascadia `:has` golden passes) and broad fallback `div[data-hveid][data-ved]` with
    required `h3` (`item:has(h3)` filtered in Go loop by checking `Find("h3").Length() > 0` — filtering in Go code is simpler and 100% independent
    of `:has` engine support). Title from `h3`, link from **`h3` `Closest("a")` (parent link)** falling back to `item.Find("a").First()` — fixes current
    `google.go:67` first-descendant-`a` bug.
- Form discovery and field semantics (`forms.go`): find `<form>` by selector or nearest ancestor of target link/button (`Selection` traversal up
  `Parent()` until tag `form`). Resolve `action` against **base URL of current document** (`docUrl` and `<base href>` element if present, per HTML
  base URL rules — `x/net/html` gives `<base href>` node; `url.Parse` + `ResolveReference`). Check resolved action origin against policy
  (`same_origin` or `allowed_registrable_domains`); never auto-submit a form to an unexpected external host.

What native static HTML **cannot** do (must be stated plainly in code and docs):

- No JS-rendered DOM mutations, no execution of inline event handlers (`onclick`), no CSS computed style resolution from external stylesheets (only
  inline `style` attribute inspection is available), no closed shadow DOM roots, no cross-origin iframe DOM interiors, no layout geometry
  (`getBoundingClientRect`, pixel positions for slider/click-puzzle coordinates), no `isTrusted` browser events.
- Therefore interactive visual puzzles (`go-captcha` style click-order/slide/rotate, reCAPTCHA image grids, hCaptcha visual grids, FunCaptcha 3D
  games) cannot be solved by L1 form code — and per O3 no external solver is called. Engine reports them with precise `class` (`challenge_interactive_visual`)
  and records them in BuntDB rather than returning confusing zero results or burning retries.

### 7.2 Native URL unwrapping and canonicalisation (pure stdlib + existing `x/net`)

Wrapped redirect URLs returned by search engines hurt deduplication, fetch usefulness, and look like bot traffic when passed raw. Native local
unwrapping rules (`unwrap.go`), adapted from verified OpenSERP `core/wrapped_url.go` and DDG markup patterns (implement fresh with tests):

1. **Bing `/ck/a` unwrapping:** parse URL (`url.Parse`); if path is `/ck/a` and host is `bing.com` or dot-suffix `.bing.com` (or relative URL resolved
   against `https://www.bing.com`): read `u` query param, require `a1` prefix (`strings.CutPrefix(uVal, "a1")`), `strings.TrimRight(rest, "=")`,
   `base64.RawURLEncoding.DecodeString`, trim whitespace, `url.Parse` result. Validate decoded URL: scheme `http` or `https` **only** (blocks
   `javascript:`/`data:` payloads inside base64), non-empty hostname, and not itself another wrapper loop. If validation fails, keep raw or drop
   per `response.drop_invalid_urls` (default drop non-HTTP URLs). Unwrapping **before dedupe** dedupes identical destinations with different click
   tokens (`bing/parse_html.go` does `url = core.BingResultURL(url)` before dedup — exact insight).
2. **DDG redirect and ad links:**
   - Ad links: parse relative or absolute URL resolved against page base; if host is `duckduckgo.com` or `*.duckduckgo.com` and path is `/y.js` ->
     drop as ad (fixes `web.go:105` only catching absolute prefix `https://duckduckgo.com/y.js?`). Also drop items matching `AdBadge` selectors
     (`article[data-testid='ad']`, `.result--ad`, `[data-testid='ad-badge']`) when `include_ads: false`.
   - Result redirect `/l/` links: DDG `/html` results often link `//duckduckgo.com/l/?uddg=<urlencoded-target>&rut=...` — resolve protocol-relative
     URL against `https:` (`ResolveReference`), verify host suffix `.duckduckgo.com` or `duckduckgo.com` and path `/l/`, read `u.Query().Get("uddg")`
     (already percent-decoded by `net/url`), validate scheme `http`/`https` and host, return target. If `uddg` absent and `Location` header would be
     needed, do **not** fetch ad/redirect URLs automatically during search — only unwrap deterministic parameters locally.
3. **Google wrappers:** local-only unwrap for `/url` path when query has `q` or `url` param (`url.Parse` + `Query().Get`); validate scheme and host.
   `/goto` opaque links and non-parameter wrappers: keep original link by default for search results (zero extra requests — friendly and avoids
   burning provider rate budget); optional spec-gated `resolve_redirects` feature with OpenSERP-style bounds (max 3 hops, concurrency <=2-4, total
   budget <=5s inside caller ctx, body cap 64 KiB, never resolve ad URLs, immediate cooldown on 403/429/interstitial) — default **off** under O8.
4. **Fragment and whitespace hygiene:** strip `#:~:text=` text fragment directives (`#` index and `:~:` substring after it — OpenSERP
   `stripTextFragmentDirective` logic: if directive immediately after `#` drop from `#`, else cut at `:~:`), trim spaces, drop empty or `#` or
   `javascript:` links. Normalize host casing and default port removal via `url.Parse` `.Hostname()` checks.

### 7.3 Native resolution catalog — creative methods that actually work without external solvers

Each method is a bounded, pure-Go handler implementing `ActionHandler` and selected by schema `action` type. Nothing here contacts an external
solver service, and nothing fabricates a vendor CAPTCHA token.

#### Method 1: Multi-source token acquisition and scoped token refresh (`token_refresh`)

- Uses `TokenSpec` (§6.3) to acquire VQD, CSRF tokens, and `d.js` flow URLs through ordinary requests within the current Persona Lane.
- Runs under `singleflight` keyed by full scope key (lane/profile + normalized query + locale + safesearch) so 20 concurrent identical image
  searches trigger **one** token fetch, not 20.
- On classified token-rejection outcomes (`json_html_mismatch`, `ddg_anomaly` after prior success, `status_403_challenge`, `status_401_block` where
  spec marks token-bound), calls `InvalidateTokens` for that lane+token scope, records passive token age/use-count stats in BuntDB, and permits
  **at most one** token re-acquisition per tool call (`refresh_attempts_max: 1` enforced by orchestrator counter, never inside a loop).
- Why it helps: many "CAPTCHA" failures on `i.js`/`news.js` are stale or mismatched VQD tokens (SearXNG issue #4824 user reports on UA/query
  mismatch). Refreshing a mismatched token cleanly once is legitimate session maintenance, not bypassing a fresh CAPTCHA. Hard rule: if token
  re-acquisition itself returns a challenge page, stop immediately — do not loop token fetches.

#### Method 2: Server-rendered form and pagination replay (`form_replay`)

- Implements WHATWG successful-controls semantics in pure Go:
  - Collect controls in tree order from the target `<form>`:
    - `input` types included: `hidden`, `text`, `search`, `email`, `url`, `tel`, `number` (if value present or spec-filled), `checkbox` and `radio`
      **only when `checked` attribute present** (value default `"on"` if no `value` attribute — HTML spec default), `submit`/`button` **only** if it
      is the chosen submitter (matched by `pagination.submit_selector` or `form.submit_selector`, include its `name` and `value`).
    - Exclude `disabled` controls, controls without `name` (or empty name per spec rule), `input[type=reset]`, `input[type=button]` non-submitter,
      and `select` options without `selected` (for `select`, include selected option's value or first option value per HTML rule — implement
      explicit simple rules and golden-test them).
    - `textarea` uses text content; `select` selected option value.
  - **Honeypot-aware rules (anti-spam decoys, not CAPTCHAs):** distinguish real `type="hidden"` CSRF/VQD inputs (always included) from bot-trap text
    fields. A text/email/url input is treated as a honeypot trap and **left empty (or omitted per spec `honeypot_mode: omit|empty`)** when:
    (a) its inline `style` attribute contains `display:none` or `visibility:hidden` (case-insensitive, parse declarations by splitting on `;` and
    trimming `:` — not regex over whole style string), or (b) its name matches explicit spec `honeypot_names` list (e.g. `website`, `homepage`,
    `url_confirm`, configured per form golden — never blanket-ban all fields named `url` because real search forms may use `url`). Never set random
    fake text into honeypot fields (filling honeypots is what traps naive bots).
  - Apply spec `field_values` template map for non-hidden editable inputs (`q` query, search box name from spec e.g. `q` or `s`) — fill by control
    `name` only if control exists in form (never invent unknown inputs).
  - Submit to resolved `form action` (validated same-origin/allowlisted domain), using form `method` (default `GET` if absent — HTML default! Using
    GET form method when `method` omitted is a classic native bug avoided by explicit rule) and `enctype` (`application/x-www-form-urlencoded`
    via `url.Values.Encode()` or `multipart/form-data` via stdlib `mime/multipart` with deterministic filename handling only if file inputs
    explicitly configured — default never upload local files from form pages!).
  - Hard budget: **maximum 1 automatic form resubmission per call** (`max_attempts: 1` const in `ActionSpec` via `maximum: 1` — generated `Validate`
    enforces `<=1`!). If resubmission returns the same challenge class again, stop and fail over/backoff.
- Uses:
  - Normal CSRF-protected search forms (hidden `_token`, `csrfmiddlewaretoken`, `authenticity_token`) — full legitimate support on MCP fetch/search
    flows that use plain HTML forms.
  - DDG `/html` pagination: replays next-page form containing server-issued `vqd` hidden input instead of computing `s`/`dc` from scratch.
  - Non-JS fallback bridges where server renders a tiny form with token fields.

#### Method 3: Meta-refresh and HTTP `Refresh` header following (`follow_refresh`)

- Pure-Go parser (`refresh.go`) reading both sources:
  1. **`Refresh` HTTP response header** (Anubis metarefresh explicitly sets this header in ~half its responses: `w.Header().Add("Refresh", fmt.Sprintf("%d; url=%s", ...))` in `metarefresh.go`).
  2. **`<meta http-equiv="refresh" content="...">`** in HTML head — streamed with `x/net/html.NewTokenizer` over `io.LimitReader(body, previewLimit)`
     so the parser **stops at the refresh tag** and never reads megabytes or stalls on tail bytes (OpenSERP `googleRefreshLocation` pattern).
- Content parser (`parseMetaRefresh(content string) (target string, delay time.Duration, ok bool)`): trim space; split on first `;` -> parse left
  integer or decimal seconds (bounded: reject negative or > `max_refresh_delay_s` e.g. 60 — invalid or huge delays do not become unbounded sleeps);
  trim right, case-insensitive `url=` prefix (also tolerate whitespace around `=`), strip matching outer single or double quotes, trim again.
  Validate target URL by `baseURL.ResolveReference` -> scheme `http`/`https`, public-IP/SSRF policy pass, and origin policy (`same_origin` required
  by default for challenge/refresh following — cross-origin meta refresh only allowed when explicitly permitted, e.g. Google result wrapper
  resolution restricted to public HTTP targets with hop limits).
- Delay handling (O8 friendly):
  - If `delay` is `0` (or header delay small, e.g. `<= min_call_wait_ms` default 3000ms): sleep with `select` on timer and `ctx.Done()` then GET
    target once (preserving current Persona Lane cookies and matching `Referer` = current page URL per `origin` policy).
  - If `delay` exceeds per-call wait budget: do **not** sleep for 60 seconds inside an MCP call and do **not** fetch early. Store `s2:refresh:<lane>`
    `{target_url, ready_at}` in BuntDB (TTL until `ready_at` + small grace, or 15m) and return typed status outcome with `retry_after = ready_at` so
    next call (or retry by client) follows immediately when ready. This handles timed challenges without busy-polling.
- Hops cap: at most **3** refresh hops per call (covers refresh chain like OpenSERP's max 3 Google wrapper hops); cycle detection by normalized URL
  seen-set — repeated identical refresh URL stops immediately (`refresh_loop_detected` logged with reason).
- Also applies naturally to DDG's `<meta http-equiv="refresh" content="0;URL=/html?q=...">` noscript fallback observed in §4.1.2 and to Anubis
  meta-refresh method below.

#### Method 4: Anubis SHA-256 proof-of-work (`pow_sha256`)

Fully verified from Anubis upstream source (MIT licence source, `lib/challenge/proofofwork/proofofwork.go` and `web/js/worker/sha256.ts`):

- Presentation docs (<https://anubis.techaro.lol/docs/design/how-anubis-works/>): triggers on UA containing `Mozilla` (non-excluded paths like
  `/robots.txt`, `/.well-known`, RSS excluded by Anubis policy), default difficulty **5** leading hex zeroes.
- Exact server algorithm in `proofofwork.go` `Validate`:
  - Reads form values `nonce` (must parse via `strconv.Atoi` — non-negative integer string), `elapsedTime` (parsed by `chall.ParseElapsedTime`),
    `response` (hex digest string).
  - Computes `SHA256([]byte(challenge) || []byte(nonceStr))` where `challenge = in.Challenge.RandomData` and `nonceStr` is decimal nonce string —
    no separator, no newline.
  - Compares supplied `response` with hex digest using `subtle.ConstantTimeCompare` (so `response` must be lowercase hex — `hex.Encode` output).
  - Checks `strings.HasPrefix(response, strings.Repeat("0", rule.Challenge.Difficulty))` — difficulty is count of leading **hex zero characters**.
  - Logs `elapsedTime` to debug and Prometheus histogram — `elapsedTime` is required and validated as parseable, **not** minimum-time checked in
    `proofofwork.go` (`elapsedTime` sent honestly as measured milliseconds string so values are truthful; outer `in.Valid()` and challenge
    signature/expiry checks still apply).
  - Pass-challenge endpoint path (verified in `metarefresh.go` path literal; `BasePrefix = ""` in root `anubis.go`): POST/GET to
    **`/.within.website/x/cmd/anubis/api/pass-challenge`** on **same origin** with `redir`, `challenge`, `id`, `nonce`, `response`, `elapsedTime`
    parameters (Go `r.FormValue` reads both query and form body; `FormFlow` submits to the page's exact `<form>` action or discovered
    pass-challenge URL with its declared method/inputs so `redir`/`id`/`challenge` names match server template — read actual form action from DOM
    rather than hardcoding alone, with this path as fallback default in spec). Server returns signed cookie and redirect on pass (`how-anubis-works`
    flow diagram: validate challenge -> return cookie -> backend).
- Native Go solver math and loop:
  - Precondition: `difficulty` integer `1..max_difficulty_hex` (default hard cap **4** in policy, allow **5** only when explicitly set in spec and
    `max_hashes` >= expected budget). Reject out-of-range difficulty before any hashing (`pow_difficulty_too_high`) — anti-self-DoS.
  - Expected hashes `E[hashes] = 16^d = 2^(4d)` (`d=4` -> ~65,536; `d=5` -> ~1,048,576; `d=8` -> ~4.3 billion — why cap is non-negotiable).
  - Zero-copy inner loop in pure Go (`crypto/sha256`, `encoding/hex`, `strconv`): precompute base hasher state via `sha256.Sum256` or reuse `hash.Hash`
    with `Reset()` and preallocated prefix `challengeBytes`, use `strconv.AppendInt(scratch[:0], nonce, 10)` to append decimal digits without heap
    string allocation, compute `sum := h.Sum(scratchSum[:0])`, check leading zero bytes/nibbles directly on `sum` (`full := difficulty/2` zero bytes;
    if `difficulty%2 == 1` check high nibble `sum[full]>>4 == 0` — exact logic from worker `sha256.ts`).
  - Parallel workers: `W = min(spec.workers, GOMAXPROCS(0), 8)` goroutines striding disjoint residues (`nonce = workerIndex, workerIndex+W, ...`),
    shared `context.WithTimeout` and `atomic.Int64` found flag. Measure real `elapsed` from `time.Since(start)` in milliseconds and format hex via
    `hex.EncodeToString(sum[:])` only once on winning nonce.
  - Hard budgets (`ActionSpec` enforced numerically by schema `maximum`): `max_hashes` (default `1_500_000`), `max_difficulty_hex` (default `4`,
    ceiling `5` by spec validation rule `max <= 5`), `timeout_ms` (default `5000`). Exceeding budget returns typed `pow_budget_exceeded` outcome
    (logged with difficulty and hashes attempted, zero network submission of unsolved result).

#### Method 5: Anubis timed meta-refresh challenge (`metarefresh_challenge`)

Verified from Anubis `lib/challenge/metarefresh/metarefresh.go`:

- Server builds pass URL `anubis.BasePrefix + "/.within.website/x/cmd/anubis/api/pass-challenge"` with query params `redir` (original URL string),
  `challenge` (`RandomData`), `id` (`Challenge.ID`). Sends either HTTP `Refresh: <difficulty+1>; url=<passURL>` header (when `RandomData[0]%2 != 0`)
  or renders page containing meta refresh with URL (when even — note **difficulty here is delay seconds in URL/header**, whereas in PoW mode
  difficulty is SHA-256 zero hex count — algorithm-specific spec blocks prevent conflating them).
- `Validate` on server enforces minimum wait: `wantTime = IssuedAt.Add(time.Duration(Difficulty) * 800 * time.Millisecond)` and rejects early visits
  with error `insufficient time` (`time.Now().Before(wantTime)` -> fail). Also compares `challenge` value via `subtle.ConstantTimeCompare`.
- Native handling: parse pass URL from `Refresh` header or page link/meta/form (do not need to recompute `redir`/`challenge`/`id` — server already put
  them in URL); compute earliest allowed retry time = `IssuedAt + difficulty*800ms` when `IssuedAt` is present in page challenge JSON (if only URL
  known, use `now + RefreshHeaderDelay` or `now + max(0.8s, difficulty*0.8s - elapsedAlready)` — never visit before delay). If remaining wait fits
  inside small budget (default `<= 5s` and inside caller `ctx`), sleep context-aware and issue **one** GET to pass URL with session cookies; else
  persist `ready_at` in BuntDB and return `retry_after` typed outcome. On success, carry Set-Cookie into lane jar and GET `redir` (same origin check)
  or follow server `Location` via normal bounded redirect rules. Record outcome in BuntDB.

#### Method 6: Consent, cookie-preference, and locale flows (`consent_flow`)

- Many search "blocks" are consent interstitials or locale redirects, not CAPTCHAs:
  - Google redirects to `consent.google.com` (detected by final URL host prefix `consent.` + registrable Google domain — OpenSERP `isGoogleInterstitial`)
    with an HTML consent form.
  - Bing shows cookie banner with `button#bnp_btn_accept` selector (OpenSERP `bing/selectors.go` `CookieBtn` — in browser mode; in static HTML the
    consent form/button may or may not be present — detect form selector in spec).
- Native handling (`consent_flow` action, separate from CAPTCHA): if classifier detects `consent_interstitial` class via spec selector/form action
  allowlist (`consent.google.<tld>` domain verified via publicsuffix `google.`+ICANN suffix — OpenSERP `isGoogleHost` pattern so `google.evil.com`
  never matches!), extract the **accept consent form** (explicit selector in spec, never just any first form on page which might be decline/custom
  settings), submit its real fields once via `form_replay` (same-origin / allowed consent domain), store resulting preference cookies in that
  Lane's jar, and **re-run original search request once** within call budget. Alternative `cookie_preference` sets spec-declared ordinary
  preference cookie (like `kp` or locale `kl`) via jar `SetCookies` on matching origin — never clearance or CAPTCHA tokens.

#### Method 7: Inline SVG `<text>` CAPTCHA and arithmetic forms (`svg_text_challenge`)

- Simple self-hosted / legacy form CAPTCHAs render arithmetic questions or short text either in page HTML (`<label>` next to `input[name*=captcha]`),
  or inline `<svg><text ...>...</text></svg>` (common in lightweight Go/Python captcha widgets), or `<img>` data URIs.
- Inline SVG text extraction is **pure string/XML parsing — no OCR needed**: unmarshal SVG with stdlib `encoding/xml` into nested elements collecting
  all `,chardata` text under `<text>` and `<tspan>` (or walk `x/net/html` DOM for `<text>` descendants), join `<tspan>` fragments in document order
  (verify attribute-ordered fragments — `x` positions if scrambled are hard; only accept in-order contiguous text), collapse whitespace.
- Safe arithmetic evaluator (`evalArithmetic(s string) (int64, bool)`): hand-written recursive-descent parser over runes supporting integer
  literals (bounded `0..1_000_000`), `+`, `-`, `*`, `/` (integer division only when exact or per spec `division_mode`), parentheses, unary minus,
  optional English word numbers (`zero`..`twenty`, `thirty`..`ninety`, `hundred` via small fixed map). **Never pass arithmetic strings to `goja` or
  shell or `expr` eval** — parser guarantees linear time O(len), max input length `200` runes, max nesting depth `8` (`maxDepth` constant prevents
  stack exhaustion), overflow-checked multiplication/addition (`math/bits` or pre-check bounds). Only matches strings matching strict grammar —
  refuses arbitrary prompt-like text.
- Submit via `form_replay` (max 1 resubmission). Image PNG text CAPTCHAs without SVG text are **not** solved natively at L1 (no OCR model and O3 forbids
  external solver; `gosseract` needs cgo/system Tesseract which violates O1).

#### Method 8: Sandboxed pure-JS computation runner (`js_computation_sandbox`, optional `L1-js` MADR)

For challenges that run a **self-contained arithmetic/string/hash JavaScript function** (custom JS PoW puzzles that return a computed value with
no DOM/browser fingerprint attestation) — not Turnstile/reCAPTCHA:

- Execute via `goja` with the security profile from §5.3: fresh `Runtime` per run, `goja.Compile` source (strict mode), `SetMaxCallStackSize(64)`,
  `time.AfterFunc(timeout)` calling `vm.Interrupt("js_sandbox_timeout")` with `defer timer.Stop()` and `defer vm.ClearInterrupt()`, recover from
  Go panics into typed `js_challenge_error` (never let JS exception or runtime panic crash MCP server goroutine — wrap in `defer func(){ if r := recover(); ... }()`).
- Register only pure host helpers explicitly listed in spec action parameters (e.g. `sha256Hex(string)` implemented with stdlib `crypto/sha256` so
  slow JS hashing loops can be replaced by native SHA-256 — **creative hybrid**: extract challenge parameters from page and run the tiny compute
  callback natively, which is both faster and avoids long JS loops!). Cap input string length <= 64 KiB.
- Explicit non-goals: no fake `navigator`/`window.chrome`/canvas/WebGL spoofing, no running reCAPTCHA/Turnstile/Kasada/Akamai scripts inside fake DOM.
  Pure-JS VM anti-bot scripts inspect host object shapes and produce signed low-score telemetry — not worth complexity and outside honest L1
  native reliability.

### 7.4 Native resolution coverage matrix (honest ceiling with O3 no external solver)

"Pass expectation" below is engineering judgement from documented protocols (labelled assessment, not benchmark results — goldens and `live`
opt-in measurements would verify on owner's targets).

| Challenge / gate class | Best native L1 method | Can pass natively? | What happens on failure |
| :--- | :--- | :--- | :--- |
| Stale/mismatched VQD on `i.js`/`news.js`/`v.js` | `token_refresh` scoped by lane/profile, DOM+link+strict regex extraction | High when no IP-level block and token binding is the issue | Invalidate + one refresh; if challenge again -> lane cooldown, pivot endpoint within policy or fail over |
| CSRF hidden-token forms / ordinary HTML search forms | `form_replay` (successful controls + CSRF preservation + honeypot skip) | High on server-rendered non-JS forms | One resubmission max; report original status/reason |
| DDG noscript meta-refresh `/html?q=...` or page meta refresh bridges | `follow_refresh` | High when target returns HTML results | Up to 3 hops, cycle detection; fallback to HTML endpoint directly via O6 pivot |
| Anubis SHA-256 PoW (`difficulty <= 4` or budgeted `5`) | `pow_sha256` (pure `crypto/sha256`) | High for deterministic SHA-256 PoW where server validates PoW + session | Bounded abort (`pow_budget_exceeded`) or backoff on challenge rejection |
| Anubis meta-refresh timed challenge | `metarefresh_challenge` respecting `difficulty*800ms` min wait | High if not rate-limited at IP level | Persist `ready_at` if delay > call budget; return `retry_after` |
| Cookie consent pages / locale preference cookies | `consent_flow` (accept form once) or `preferences` cookie | High on plain consent forms | Record cookies and retry original once; stop on repeat |
| Inline SVG `<text>` or text arithmetic CAPTCHA on forms | `svg_text_challenge` + recursive-descent evaluator | High where answer is plain arithmetic text in markup | One attempt; never guess-loop answers (guessing CAPTCHA answers is abusive and triggers bans) |
| Self-contained pure-JS compute puzzle (no fingerprint check) | `js_computation_sandbox` (optional `goja` MADR) + native hash helper | Medium–high for pure math/hash scripts, context-dependent | Interrupt/stack budget abort -> typed failure, backoff/failover |
| DDG anomaly modal / IP-level block / 202 anomaly | Block-scope attribution -> lane strategy switch or endpoint pivot (if not `Retry-After`/IP block) -> provider backoff + failover | Situational — depends on whether block is profile/endpoint-local or IP-wide. Browser removal (O5) removes the old Playwright fallback | Open backoff in BuntDB (`until`), try alternate provider chain (honest limits), return clear `isError` with `retry_after` |
| Google `/sorry/` CAPTCHA, Bing interactive captcha | Detection via final URL/DOM + status -> profile mode policy / endpoint pivot (only if non-IP scope) -> provider backoff & failover | Low–none for solving token natively without external solver/browser | Never retry CAPTCHA page in loop; record `CaptchaCount`, persist backoff, failover |
| Cloudflare Challenge Pages (`cf-mitigated: challenge`) / interactive Turnstile managed checkbox | Detect with certainty (`cf-mitigated`, markers) -> native methods **cannot** produce attestation token -> provider backoff + failover (or use provider's official API key spec if configured) | Very low–none at L1 without browser/external solver | Never retry on 403 challenge; open breaker/backoff, surface `challenged` with evidence signals |
| reCAPTCHA v2 checkbox/image grids, v3 score tokens, hCaptcha visual/passive scores | Native detection of sitekey/widget presence and challenge page; **no native token fabrication** | None (score tokens need vendor JS risk pass; v2 images need perception solver which O3 forbids) | Mark `challenge_recaptcha` / `challenge_hcaptcha`, backoff and failover |
| Arkose FunCaptcha games, GeeTest slider/signatures | Detection + classification | None at L1 | Failover / report unsupported native resolution with class label |
| DataDome, Akamai `_abck` sensor, PerimeterX `_px`, Kasada KPSDK VM, Imperva, AWS WAF JS integration | Detection via markers/cookies/headers/status; no external solver per O3 | Very low at L1 (requires obfuscated JS runtime telemetry and often IP/proxy-bound sessions) | Do not run blind replay of captured sensor strings (instant invalid); back off, failover to alternate provider |

This matrix is honest about why O6 (endpoint pivot), O4 (lane-isolated profile strategies), Method 1–6 native protocol fidelity, and friendly rate
control carry the reliability load. They reduce how often requests hit challenges in the first place and recover cleanly on non-attestation gates.

## 8. Profile identity and adaptive rotation engine (O4)

### 8.1 Browser User-Agent and Client Hints facts for catalog construction

Before building profiles, verified rules per browser family (sources read 2026-12-26):

- **Chromium / Google Chrome:** reduced UA template
  `Mozilla/5.0 (<OS token>) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<major>.0.0.0 Safari/537.36`. OS tokens: Windows
  `Windows NT 10.0; Win64; x64`, macOS `Macintosh; Intel Mac OS X 10_15_7`, Linux `X11; Linux x86_64`, Android mobile
  `Linux; Android 10; K` plus `Mobile` token before `Safari` (`Mozilla/5.0 (Linux; Android 10; K) ... Chrome/<major>.0.0.0 Mobile Safari/537.36` —
  Brave wiki table shows exact mobile pattern).
- **Microsoft Edge:** Chromium template plus `Edg/<major>.0.0.0` suffix
  (`Mozilla/5.0 (...) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<major>.0.0.0 Safari/537.36 Edg/<major>.0.0.0`). `Sec-CH-UA` brand list for Edge includes
  `"Microsoft Edge"` brand (full build list only if catalog has verified versions and policy emits full hints — standard Chromium low-entropy `Sec-CH-UA` carries `Chromium`
  brand too).
- **Firefox (Gecko):** `Mozilla/5.0 (<platform>; rv:<major>.0) Gecko/20100101 Firefox/<major>.0` (Windows: `Windows NT 10.0; Win64; x64; rv:<major>.0`; macOS:
  `Macintosh; Intel Mac OS X 10.15; rv:<major>.0` — macOS token frozen at 10.15 in Firefox UA; Linux: `X11; Linux x86_64; rv:<major>.0`). `Gecko/20100101` frozen date
  token. Firefox does **not** send `Sec-CH-UA` Chromium brand hints (Firefox supports Client Hints differently — do not attach Chrome `Sec-CH-UA` to Firefox UA). Safari
  (WebKit): `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/<ver> Safari/605.1.15` — also no Chromium `Sec-CH-UA`.
- **"Mozilla" as a pool entry:** `Mozilla/5.0` is the shared compatibility prefix of Chrome, Firefox, Safari, Edge, Brave, and Thorium — there is no
  meaningful standalone modern browser called "Mozilla" with a bare Mozilla UA. In profiles catalog, `family` values should be `chrome`, `edge`,
  `firefox`, `safari` (with Safari profile careful on `Sec-Fetch`/`Sec-CH` differences), and `Mozilla/5.0 (...)` is part of every string's prefix.
- **Brave (verified Brave wiki `User-Agents`):** desktop/Android Brave sends a **Chrome `User-Agent` without `Brave` in it** (`Chrome/<major>.0.0.0`)
  and brand appears in `Sec-CH-UA` — except Brave wiki explicitly notes Brave **omits `Brave` from `Sec-CH-UA` sent to websites that discriminate
  against Brave users**, and applies GREASE brand permutations. So catalog `ProfileSpec` for Brave must have `ua` identical to Chrome template and
  `sec_ch_ua` list containing Chromium/Brave/GREASE brands (or Chromium-only anti-discrimination variant flagged), never invent `Brave/x` desktop
  UA suffix. Brave iOS is separate (`... Version/26.5 Mobile/15E148 Safari/604.1 Brave` in wiki table; notes say 1.78 adds `Brave/1`) — include only
  if iOS profiles ever added, with exact verified template.
- **Thorium (verified Thorium issue #887):** closed as `not_planned`. Issue states Thorium's User-Agent is the **default Chromium UA without any
  self-identification**; the `Thorium/128...` string in the issue body was the feature request's *proposal*, never shipped. Therefore do **not**
  create a `Thorium/...` UA string. If owner wants Thorium represented, represent it as `family: chromium_fork` with plain Chromium UA (`Chrome/<major>.0.0.0`)
  and standard Chromium `Sec-CH-UA` — technically indistinguishable from Chromium in UA headers (its distinction is binary build flags, not UA).
- **Client Hints GREASE and full versions:** low-entropy `Sec-CH-UA` carries brand/version triple with a GREASE brand (e.g. `"Not_A Brand";v="8"` or
  `"Not(A:Brand";v="24"` — exact GREASE string varies by Chromium version, e.g. Chrome 131 `retrieval-go` used `"Not_A Brand";v="8"` and Chrome 133
  used `"Not(A:Brand";v="24"`). Full `Sec-CH-UA-Full-Version-List` contains real full build numbers (`131.0.6778.x` etc.) and is a **high-entropy**
  hint gated by server `Accept-CH` in real Chromium (§6.1 standards): do not send made-up build numbers. Recommendation: catalog profiles carry
  verified `sec_ch_ua_full_version_list` recorded from real builds with `source_url`/`read_on` metadata, and `emit_full_version_list` defaults
  `false` except when spec models `Accept-CH` negotiation (server sends `Accept-CH` -> store accepted hints per origin in BuntDB and emit matching
  header on subsequent requests). Low-entropy `Sec-CH-UA`, `Sec-CH-UA-Mobile`, `Sec-CH-UA-Platform` stay coherent with UA at all times.

### 8.2 `ProfileSpec` atomic record and coherence validator

Stored in embedded `internal/engine/spec/profiles.json` and validated at startup and by test (each profile carries provenance, never arbitrary
per-field random mixing):

| Field | Type | Invariant enforced by `ValidateProfiles()` and unit tests |
| :--- | :--- | :--- |
| `id` | string unique (`chrome-win-143`, `firefox-linux-148`, etc.) | Duplicate IDs rejected. |
| `family` | enum `chrome`, `edge`, `firefox`, `safari`, `brave`, `chromium_fork` | `brave` requires Chromium UA string without `Brave/` suffix unless `ios: true`. `chromium_fork` UA must parse as Chromium UA. |
| `browser_major` | int (`minimum: 100`, `maximum: 250`) | UA `Chrome/` or `Firefox/` or `Edg/` major number (parsed with regex `Chrome/([0-9]+)\.` or `Firefox/([0-9]+)\.`) must equal `browser_major` (`Firefox` `rv:` also equals major). |
| `user_agent` | string (`minLength: 20`) | No `Go-http-client`, `curl/`, `Python-urllib` strings in browser profiles; must start with `Mozilla/5.0 (` (for browser pool). |
| `sec_ch_ua` | string (structured header string built from profile `brand_version` slice rather than free text — schema can hold `sec_ch_brands` array of `{brand, version}` items plus `grease_brand` object so version numbers are typed ints and serialization builds exact `"Brand";v="N"` list) | When `family` in `chrome/edge/brave/chromium_fork`, every brand `version` equals `browser_major`; GREASE brand entry has its own fixed GREASE version string (e.g. `8`, `24`, `99` per template). For `firefox`/`safari`, `sec_ch_brands` must be empty. |
| `platform_hint` | string enum (`Windows`, `macOS`, `Linux`, `Android`, `iOS`) | Must match OS token in UA: `Windows NT` in UA <=> `Windows`; `Macintosh` in UA <=> `macOS` (except Android UA also contains `Mobile` not Macintosh); `Linux; Android` => `Android` and `mobile: true`; `X11; Linux` => `Linux` and `mobile: false`. |
| `mobile` | bool | Must agree with `Mobile` token in UA and `sec_ch_mobile` (`?1` vs `?0`). |
| `sec_ch_platform`, `sec_ch_mobile` | derived strings serialized by Go from above fields (not independently editable strings — computed method `ClientHints() map[string]string` on `ProfileSpec` so mismatch is impossible by construction!) | **Design choice:** don't store redundant serialised `Sec-CH-*` strings in JSON at all — generate them in Go from `sec_ch_brands`, `platform_hint`, `mobile`, `browser_major`. Eliminates an entire class of profile drift bugs. |
| `accept_language` | string (e.g. `en-US,en;q=0.9`) and `locale_lang` (`en-US`), `default_kl` (`us-en`), `default_country` (`US`) | `Accept-Language` first tag language matches `locale_lang` language; maps to `kl`/`l` via `locale_map` in provider spec (OpenSERP `ddgKLByLocale` pattern). |
| `tls_profile_id` | string optional (`""` default = stdlib transport) | Empty unless L1-tls-profile transport configured; if set, must reference a registered transport profile whose Chrome major equals `browser_major`. |
| `weight` | int (`minimum: 1`, `maximum: 1000`, default 1 via hand validation if pointer default not used) | Relative selection weight in initial catalog order (shuffle bag can weight by repeating ID `weight` times in bag — bounded max total bag entries <= 256). |
| `provenance` | object `{template_source_url, read_on, verified_version}` | Documentation/audit — ensures catalog versions refreshed deliberately by MADR rather than stale for years like Colly's 2022 pool. |

Header assembly helper (`ProfileSpec.HeadersFor(ctx ContextKind, url *url.URL, prev *PrevRequestContext)`) derives from profile + context:

- Always sets `User-Agent: profile.UserAgent` and `Accept-Language: profile.AcceptLanguage`.
- For Chromium-family profiles emits `sec-ch-ua`, `sec-ch-ua-mobile`, `sec-ch-ua-platform` (computed fields above) — Firefox/Safari omit them.
- `Sec-Fetch-*` per context (only when `emit_sec_fetch` true and profile is Chromium/modern family — configurable per family):
  - `html_navigation` (top-level GET): `Sec-Fetch-Dest: document`, `Sec-Fetch-Mode: navigate`, `Sec-Fetch-Site: same-origin` or `none` on cold
    start (`none` with no `Referer` on first visit, `same-origin` when following an internal DDG link — compute `same-origin` vs `same-site` vs
    `none` from previous URL vs target URL via host comparison, **never hardcode `same-origin` with no Referer on a cold landing page** — browsers
    send `Sec-Fetch-Site: none` for typed/cold navigation with no referrer!). Good subtle consistency rule.
  - `html_form_post`: `Sec-Fetch-Dest: document`, `Sec-Fetch-Mode: navigate`, `Sec-Fetch-Site: same-origin` (when form action origin matches
    referring page origin, else computed cross-site rule), `Sec-Fetch-User: ?1` (user-initiated form submit).
  - `xhr_json` (`i.js`, `news.js`): `Sec-Fetch-Dest: empty`, `Sec-Fetch-Mode: cors`, `Sec-Fetch-Site: same-origin` (or `cross-site` if cross-host
    from referrer — compute from actual referrer URL!), and **never** `Sec-Fetch-User` on `xhr_json`.
- `Accept`: per context map (e.g. `xhr_json` `*/*` or `application/json` per endpoint, `html_navigation` HTML Accept string — store full string in
  profile context table from real browser capture so Chrome vs Firefox navigation Accept strings aren't conflated).
- `Referer`: derived from `prev.ReferrerPolicy` (learned from `<meta name=referrer>` or `Referrer-Policy` response header, stored per page/session)
  applied to `prev.URL` via origin-only rule when policy is `origin` or `strict-origin-when-cross-origin` cross-origin case. Never fabricate a
  Referer for an unrelated path not visited.

### 8.3 Persona Lanes: why rotation must move a bundle, not just a header

A **Persona Lane** (`lane_id` UUID or deterministic `<session_id>:<slot>`) is an isolated bundle persisted in BuntDB:

```text
PersonaLane {
  lane_id:            string
  session_id:         string          # MCP session_id or server-scoped anonymous session bucket
  provider:           string
  profile_id:         string          # exact ProfileSpec ID (never mutated while cookies/tokens attached unless lane reset)
  jar_id:             string          # cookie jar namespace: "lane:" + lane_id
  mode:               string          # sticky_session | per_search
  state:              string          # active | cooling_down | retired
  consecutive_blocks: int
  searches_served:    int
  assigned_at:        time.Time
  last_used_at:       time.Time
  cooldown_until:     time.Time       # lane-specific penalty box (0 when active)
}
```

Rules that make O4 rotation safe rather than self-sabotaging:

- Every VQD token cache key includes `profile_id` (and optionally `lane_id` — `profile_id` shares VQD across lanes with same profile when safe,
  `lane_id` gives strictest isolation; spec `TokenSpec.cache.key_fields` chooses — default for DDG VQD recommended `[query_norm, locale, safesearch, profile_id]`).
  Rotating lane profile **never** sends a VQD cached under profile A to profile B.
- Cookies live under `jar_id = lane_id` namespace (`s2:cookie:<jar_id>:...`) so profile A's cookies are never sent on a request whose `User-Agent`
  is profile B. This directly solves today's blacklisted-UA-keeping-old-cookies defect.
- Lane switch is chosen **before** token acquisition (`TokenSpec.from_step` runs inside the chosen lane), so a rotated search fetches fresh VQD
  with the **new** profile and new jar. Extra request cost: one token-source fetch on lane miss (amortised across multiple media calls sharing
  profile scope and mitigated by singleflight). Note O8 friendliness trade-off: per-search rotation on cold VQD can double DDG request count
  (1 token fetch + 1 media fetch per search). That is a concrete operational cost of per-search rotation on VQD endpoints — measured and visible
  in `s2:metrics` (`token_fetches_per_search`), and why sticky session mode is cheaper. State this trade-off explicitly for owner awareness.

### 8.4 Profile selection algorithms and O4 state machine

**Selection primitive — non-repeating shuffle bag with atomic lease:**

- Avoid naive `rand.Shuffle` + `pool[0]` per draw (today's `useragent.go:131-138` method can pick the same UA twice in a row, and all-blacklist
  fallback picks blacklisted UA).
- Build bag of eligible profile IDs (excluding lanes currently `cooling_down` or profile-blacklisted for this provider, excluding profiles whose
  `tls_profile_id` unavailable), expanded by `weight` (cap bag size <= 256), shuffled once with injected RNG, store remaining bag slice and
  cursor in BuntDB `s2:profilebag:<provider>:<session_or_lanekey>` with TTL = session TTL.
- Pop next ID inside a **single BuntDB `db.Update` transaction** (or guarded in-memory mutex around BuntDB read+write — BuntDB `Update` itself is
  atomic single-writer so doing read-modify-write inside `Update` is safe for concurrent goroutines in this process) and save bag state. Parallel
  concurrent searches therefore cannot draw the exact same bag slot.

**Two base modes (both implemented per O4):**

1. `session_sticky_profile`:
   - Session has one active Persona Lane per `(provider, session_id)` (`s2:lane:active:<session_id>:<provider>`). Reused across consecutive searches
     in that session (same UA, jar, cookies, profile-scoped VQD scope).
   - Across different MCP sessions, sticky profile is chosen via weighted shuffle bag without immediate repeat of the session's previous
     `last_sticky_profile_id` (so consecutive sessions get varied profiles — "session-sticky profiles across sessions" from O4).
2. `per_search_rotation`:
   - Each search request allocates or advances to the next persona lane from shuffle bag (atomic transaction reserves bag slot and increments
     round-robin lane index). Lanes are a small ring per session (default ring size = `min(len(pool), 8)` lanes) so lane N gets reused only after
     N other lanes — keeping some continuity per lane jar while varying UA per search (hybrid compromise that avoids 100% fresh-cookie coldness on
     every search). Also support pure fresh-jar mode `per_search_fresh_jar` as spec option if owner wants stricter rotation.

**Adaptive policy `adaptive_sticky_then_per_search` (owner default per O4: "try sticky-session profiles, and fall back to per-search if we are
getting blocked") — exact transition rules (defaults are proposals in `rotation_policy`):**

| Current mode state | Trigger (evaluated only on real user calls, never background probes) | Transition and actions |
| :--- | :--- | :--- |
| `sticky_normal` (initial) | Clean non-challenge success (`err == nil` and class `ok` even with legitimate 0 results) | Stay `sticky_normal`. Increment lane `consecutive_successes`, reset lane `consecutive_blocks` after first success (or decay by 1). Update EWMAs. |
| `sticky_normal` | Profile-scoped challenge or refusal: `ddg_anomaly` (`#challenge-form`/`form[action*='anomaly']`), `cf-turnstile` interstitial marker, `status_403_challenge`, `status_401_block` **when no explicit service-wide `Retry-After`** | Increment lane `consecutive_blocks`, record profile penalty stats for `profile_id` (`s2:profile_stats` 24h TTL). Cooldown current lane for `lane_cooldown_ms` (proposal 10m, growing on repeat 10m -> 30m -> 1h capped). If `lane.consecutive_blocks < sticky_max_consecutive_blocks` (default 2) **or** only one block observed so far: switch sticky lane to **a fresh sticky lane with a different profile** (`sticky_normal` retry once on same search within request budget — bounded by `max_pivots`/`max_persona_switches` per call) or keep next search on new sticky lane. If consecutive blocks on fresh sticky profiles reach `sticky_max_consecutive_blocks` -> transition to `per_search_trial`. |
| `sticky_normal` (block) | Strong egress-wide evidence: explicit `429` with `Retry-After` (or `Retry-After` on 503), or >= `distinct_fresh_lanes_threshold` (2) distinct **fresh-jar, fresh-VQD** profiles challenged on consecutive real requests within `window_s` (60s) | **Do not enter per-search rotation** (would only burn identities on an IP-level block). Set egress/provider `backoff` and breaker open until server `until` / backoff step; failover to next provider in chain. Record block scope `egress_or_provider`. |
| `per_search_trial` | Active per-search mode | On each real search call, rotate persona lane per-search (respecting limiter `min_interval_ms` and concurrency 1 for DDG default). Count successes vs blocks. Transition to `per_search_rest` when `searches_in_mode >= per_search_min_searches` (3) and either block rate in trial >= 50% over at least 4 searches, or `searches_in_mode >= per_search_max_searches` (12) reached (bounded trial window — prevents endless rotation forever). |
| `per_search_trial` | Any single request succeeds cleanly | Record success attributed to `per_search_trial` strategy (`policy_stats` outcome counters updated for strategy comparison); continue trial until evaluation window (`per_search_min_searches` or consecutive clean streak `clean_streak_to_sticky` default 3 — spec choice: return to `sticky_normal` with a fresh sticky profile after 3 consecutive clean successes so we settle back into cheap sticky sessions rather than rotating forever). Recommended hysteresis: **return to `sticky_normal` after 3 consecutive clean successes in per-search mode** — bounds churn and rewards recovery. |
| `per_search_rest` | Evaluation cooldown finished (`now >= retry_sticky_at`) | Re-enter `sticky_normal` with a fresh profile not recently challenged (from shuffle bag). If immediately challenged again (1 fresh lane block right after trial failed), set `strategy_cooldown_until = now + 30m` and stay sticky single-lane with normal backoff/failover (no flip-flopping between modes more than once per 30m). |

Anti-oscillation invariants:

- Minimum time in `per_search_trial` before forced return (`per_search_min_searches` or clean-streak exit), and `strategy_cooldown_until` prevents
  sticky->per-search->sticky rapid toggling on every request.
- Per-call hard cap `max_persona_switches_per_call` (default **1**) — a single tool call cannot try 10 UAs in a loop. Subsequent persona switches
  happen across real calls as state evolves in BuntDB. This is the single most important guard against turning adaptive rotation into a retry storm.

**Block-scope attribution heuristic (how engine "learns" whether profile rotation is helping):**

Maintain passive counters in BuntDB `s2:scope_diag:<provider>` (TTL 24h, updated on every real response — no extra network requests):

- `blocks_by_lane` map of last up to 16 lane IDs -> `{count, window_start}` and `distinct_fresh_lanes_blocked` count in current window.
- If lane A gets challenged and lane B (fresh jar + fresh VQD + different profile) succeeds on the **same endpoint** within 2 minutes -> evidence
  consistent with profile-local or session-local discrimination: increment `profile_scope_evidence`, which raises prior probability of lane/profile
  switch on subsequent blocks (adaptive threshold: in favourable context switch lane after 1 block instead of 2 — contextual heuristic, bounded
  by `max_persona_switches_per_call = 1`).
- If lane A and lane B (different profiles) both fail with challenge within 60s -> evidence consistent with IP/egress/network discrimination
  (matches SearXNG IP-blocking observations): increment `egress_scope_evidence`, **stop rotating profiles for that provider** until cooldown ends
  (set `block_scope = egress_suspected` in session provider state, lane switching suppressed, normal backoff + provider failover used instead).
- If failures occur only on one endpoint (e.g. `i.js` challenged while `html_sub` clean) -> `endpoint_scope_evidence` high -> O6 **endpoint pivot**
  is preferred over profile rotation.

That three-way attribution (`endpoint` vs `profile` vs `egress`) is the "brain" connecting O4 and O6 and preventing strategies from working at cross-purposes.

## 9. Endpoint discovery, optimal ranking, and pivoting (O6)

### 9.1 Endpoint facts and discovery sources

Every `EndpointSpec` starts in spec data and is enriched with runtime facts persisted in BuntDB (`s2:endpoint` 24h TTL, session preferences in
session-scoped `s2:session_ep` session TTL):

Discovery signals (all observed from real responses, zero synthetic discovery probes):

1. **Final canonical URL after redirects:** `resp.Request.URL` — store `canonical_url` and `redirect_hops` per endpoint. If POST redirected and
   changed to GET on 301/302 (`net/http` stdlib redirect rules turn POST into GET on 301/302/303 unless method is GET/HEAD), record `method_effective`
   and flag `post_downgraded_by_redirect: true` — next calls for that endpoint go directly to final URL with appropriate method from spec variant
   or flag endpoint needs trailing slash fix (MADR/golden update).
2. **DOM-discovered flow endpoints:** `<link id="deep_preload_link" ... href="...d.js?...">` from root SERP pages yields live `d.js` base URL
   (`scheme://host/path`) — persist as candidate flow base under `s2:endpoint_flow` with TTL 24h (not storing token-bearing full URL long term —
   store URL template with query keys minus `vqd`/tokens or store in session-scoped key with session TTL and redact before any logging; recommend
   storing **path + non-token params map** (`t`, `l`, `ct`, etc.) and leaving `vqd` to TokenSpec, so BuntDB doesn't accumulate stale token-bearing
   URLs for 24h. For session-scoped flow template use session TTL and include `vqd` only via TokenSpec reference).
3. **Fallback URLs from `<meta http-equiv="refresh">`:** e.g. DDG `<meta http-equiv="refresh" content="0;URL=/html?q=api">` reveals official HTML
   fallback path (`/html`) — resolve URL path (`url.Parse` -> `.Path`) and record discovered fallback path in `s2:endpoint` metadata. Compare
   against spec-declared endpoint URLs and link to matching spec endpoint ID (`ddg_html_root`) if host/path matches.
4. **Response capability observations:** `Content-Type` base media type, charset (`mime.ParseMediaType` params — handle `charset=iso-8859-1` or
   Windows-1252 HTML bodies? Go `x/net/html` expects UTF-8; stdlib `golang.org/x/net/html/charset` subpackage in `x/net` already present module
   provides `charset.NewReaderLabel` to convert non-UTF-8 charsets to UTF-8 pure Go! `x/net/html/charset` uses `x/text` which is already in module
   graph (`go.mod` has `golang.org/x/text` indirect) — L1 pure-Go solution for non-UTF-8 pages without new module, worth noting), cookie names set
   (names only — not values — in logs/discovery facts), Referrer-Policy header value, `Accept-CH` header value, server header CDN family label.

### 9.2 Endpoint state machine and utility score

Per `(provider, endpoint_id)` state:

| State | Meaning | How entered | How exited |
| :--- | :--- | :--- | :--- |
| `candidate` | Enabled in spec, no strong data yet | Spec load or cooldown expiry | Chosen by ranker or scored |
| `preferred` | High recent utility and healthy | Ranker top score | Drops on failures or outranked |
| `degraded` | Elevated failure/challenge/parse-drift rate | Consecutive failures >=2 on endpoint, or endpoint-specific 404/406/415 | Recovery after cooldown window or clean half-open probe |
| `cooldown` | Temporarily skipped for duration `until` | Endpoint-scoped 404/410/405 format/path drift, or endpoint-local challenge without provider-wide backoff | `now >= until` -> `candidate` (real user call only) |
| `disabled_session` | Session avoids endpoint for rest of session / session TTL | Repeated format drift on this session, unsupported locale (e.g. SearXNG noted certain `zh` locales 403 on next-page -> disable page 2+ on that locale for session) | Next session or session reset; discovery facts retained in `s2:endpoint` 24h |

Endpoint metrics stored per endpoint (§11): `success_ewma` (alpha 0.25), `challenge_ewma` (alpha 0.2), `latency_ewma_ms` (alpha 0.2), `last_status`,
`consecutive_endpoint_failures`, `last_ok_at`, `cooldown_until`, `observed_format` (`"html_v1"` tag if multiple layouts), `spec_version`.

**Utility score formula (pure deterministic function for easy golden tests):**

For endpoint `e` and request context `c` (tool, locale, freshness, safesearch, page number):

1. Compute eligibility boolean:
   - `enabled == true`, `spec_version` matches current spec, state not `cooldown`/`disabled_session` with `cooldown_until > now`, breaker for endpoint not open,
     no active endpoint backoff `until > now`.
   - Parameter capability match: endpoint supports requested tool, page>1 capability if `page > 1`, freshness filter if requested (or spec marks
     client-side post-filter fallback capability with lower `param_fit`), locale supported.
   - Required `token_refs` have cached tokens in lane **or** their `from_step` is executable and not currently backing off.
   - If ineligible -> do not select (score not even used).
2. Score for eligible endpoints (range roughly 0–100):

   `score(e) = 50*success_ewma + 30*(1 - challenge_ewma) + 15*latency_factor + param_fit_bonus + prior_rank_bonus - cooldown_penalty`

   - `success_ewma` in `[0,1]` initial prior `0.7` for untried endpoints (optimistic prior prevents starvation of new endpoints).
   - `challenge_ewma` in `[0,1]` initial prior `0.0`.
   - `latency_factor = max(0, 1 - latency_ewma_ms / latency_norm_ms)` where `latency_norm_ms` spec parameter (default `4000`ms), initial prior
     `latency_ewma_ms = 1000`.
   - `param_fit_bonus` = `5` if native `df`/locale/safesearch exact parameter support for requested options, `0` if approximate, `-20` if unsupported
     and needs post-filter.
   - `prior_rank_bonus` = small static preference `+5` for first preferred order slot, `+2` second (so among untried equal endpoints, spec's
     editorial preferred endpoint — e.g. `ddg_html_sub` with official `robots` allow on its host vs disallowed `/html` — leads). Editorially:
     set `ddg_html_sub` (`html.duckduckgo.com/html/` — allowed by its `robots.txt` and returns server-rendered `.web-result` HTML without needing VQD
     for page 1!) as highest initial preferred for web, or `ddg_js_root` -> `i.js` only for images (images have no HTML endpoint equivalent).
   - `cooldown_penalty` = `20` when recovering from `degraded` within last 10m (soft hysteresis so score doesn't oscillate every call).
3. Tie-breaking deterministic by `prior_rank` then `endpoint_id` lexical order.

**Exploration (bounded, never bypasses politeness):** pure exploitation can lock out a fixed endpoint forever even after upstream fixes markup.
Use epsilon-greedy with small probability `epsilon = 0.05` (spec data) **only** when: at least one alternate eligible endpoint exists, the user
call is not already in degraded retry, no endpoint breaker is open, and rate limiter `Wait(ctx)` still governs request. Exploration never
increases total requests per call beyond `max_requests_per_call` — exploration replaces which endpoint serves the call, it is not an extra
parallel probe. Store last-explored timestamp per provider in BuntDB (`s2:explore:<provider>` TTL session/24h) to guarantee at most e.g. 1
exploration choice per minute per provider regardless of `epsilon` on high-rate bursts.

### 9.3 Pivot rules — switching complete EndpointSpec variants

Pivoting selects a different `EndpointSpec` for the same tool (`tool: "web"` candidates ordered by utility rank) and executes **its** `params`,
`context` headers, `token_refs`, and `response` parser. Examples:

- DDG `web` candidate EndpointSpec chain (ordered initially by spec prior rank, then dynamic utility score):
  - `ddg_html_sub` (`POST https://html.duckduckgo.com/html/`) — first choice initially (server-rendered HTML parser and allowed by host `robots.txt`);
  - `ddg_html_root` (`GET` or `POST https://duckduckgo.com/html`, using canonical URL discovered from redirects);
  - `ddg_lite_sub` (`POST https://lite.duckduckgo.com/lite/`) and `ddg_lite_root` (`https://duckduckgo.com/lite`) — each with Lite selectors;
  - `ddg_djs_flow` — enabled as a result endpoint only after its extracted `d.js` response format and media type pass parser goldens.
  - If an HTML endpoint returns an unexpected non-HTML media type (classified via `expect_media_types` media-type rule, e.g. `media_type_unexpected`),
    mark that endpoint `degraded` for the call and try the next ranked eligible EndpointSpec variant within the call budget. On JSON endpoints
    such as `i.js`, `text/html` responses are classified as challenge per the challenge classifier rules.
  - If `ddg_html_sub` returns HTTP 404 (endpoint path removed/redirect changed) or persistent DOM `format_drift` (200 HTML non-challenge, 0 items, no `empty_indicator` and
    no known result containers) -> mark `ddg_html_sub` `cooldown`/`degraded` in BuntDB and pivot to next ranked web EndpointSpec within `max_endpoint_pivots_per_call`
    (default 2, plus hard `max_requests_per_call` budget). All variants that were tried are recorded in `tried_endpoints` for the call so loop cannot revisit same endpoint
    twice in one call.

Pivot trigger table (integrates with §10 status engine):

| Trigger / condition | Block scope | Endpoint pivot allowed? | Persona switch allowed? | Backoff / breaker effect |
| :--- | :--- | :--- | :--- | :--- |
| HTTP `404` with non-result/error body on endpoint template URL | Usually endpoint path/template drift (or locale unsupported pagination) | **Yes** — mark endpoint `cooldown` (session or 24h TTL per persistence rule) and pivot next eligible EndpointSpec | Not first choice (404 is rarely profile-specific) | No provider-wide breaker failure (endpoint-local); count endpoint failure only |
| HTTP `405` Method Not Allowed | Method mismatch on endpoint | **Yes** to pre-declared method variant of endpoint (e.g. `GET` variant vs `POST` variant in spec — never blind random methods) | No | Endpoint-local note |
| HTTP `406` Not Acceptable | `Accept` header mismatch | **Yes** to `accept` variant or switch `context` header profile variant pre-declared in spec | No | None |
| HTTP `415` Unsupported Media Type | Body `Content-Type` or `enctype` mismatch | **Yes** after spec declares correct `Content-Type` fix variant (e.g. form vs multipart, or JSON API endpoint `content-type: application/json` — Web IQ official 415 meaning) | No | None (retry fixed request once within call budget) |
| HTTP `410` Gone | Endpoint retired permanently (or plain HTTP on Web IQ where `410` means HTTPS required — use HTTPS URL fix!) | **Yes** — mark endpoint `disabled_session` / long `cooldown` (24h), and pivot. For Web IQ `410` switch scheme `http`->`https` first (endpoint URLs always https by validation anyway) | No | Endpoint-local, log reason `gone` |
| HTTP `501` / `505` | Protocol or version unsupported | Protocol variant: `505` -> **pin HTTP/1.1 transport variant for host** and retry once (§10.2); `501` -> alternate declared endpoint implementation | No | Record `transport_pin` in BuntDB (24h TTL) |
| HTTP `403` plain refusal without challenge markers | Access policy / header filter | **Yes** to alternate endpoint on different host/path (`html.duckduckgo.com` vs root) **only if** no provider-wide `Retry-After` | Yes via adaptive O4 lane policy (at most 1 switch per call) | Count toward provider breaker only on repeated refusals |
| Confirmed challenge (`cf-mitigated`, `form#challenge-form`, DDG `anomaly-modal`, Google `/sorry/`) | Depends on block-scope attribution (§8.4) | **Only if** `block_scope` evidence points to endpoint-local (other endpoints healthy) and no explicit `Retry-After` | Yes per O4 policy (subject to egress-suspected suppression) | Challenge count + breaker/backoff policy; if egress-suspected, provider backoff instead of pivot storm |
| HTTP `429` or explicit `Retry-After` header | Rate limit | **Never use endpoint pivot to circumvent explicit `Retry-After`** — honour `Retry-After` on origin/provider scope. Fail over to a **different provider** in chain (or serve cache if allowed) | **No** during active backoff window | Store `backoff.until` in BuntDB; AIMD decrease limiter rate/concurrency |
| HTTP `503` with `Retry-After` | Service overload/unavailable | Fail over to different provider in chain; path pivot on same host not allowed to bypass service backoff | No | Backoff until `Retry-After` |
| HTTP `401` | Provider-dependent: bad API key on keyed API (`Web IQ` official meaning) vs DDG community-observed block | Keyed API `401`: never pivot/rotate — report `auth_failed` config error immediately (non-retryable). DDG HTML `401` community block: treat like `403` block scope | Keyed API: No. Unkeyed HTML: per block policy | Keyed API: breaker does not open (config error reported clearly). DDG: backoff per policy |
| HTTP `500`/`502`/`504` transient without `Retry-After` | Server/upstream transient | Optional one retry after short jitter backoff if budget permits, else pivot/failover | No | Exponential backoff with full jitter on repeated failures |

## 10. HTTP status intelligence and friendly dynamic response (O8)

### 10.1 Principle: status code is an input, not the whole diagnosis

The same status code means different things depending on endpoint spec, content type, headers, final URL, and structured body error fields:

- `202` on DDG HTML (`text/html` + `anomaly-modal`/`form[action*='anomaly']`) = bot challenge/rate block (`TestDDGWebSearch202Challenge` comment cites live probe
  2026-11-29). `202` on Web IQ Browse = **success-pending** live crawl (`liveCrawl: "fallback"`, official error-handling docs: "202 Accepted responses ... are not error
  responses"). `202` on `getVQD` homepage = can still contain valid `vqd` token (`client.go:158-159` live probe note — keep fallback extraction when token found and page is
  not challenge form!).
- `403` on Web IQ = API permission error (`403` table) or `AuthContentFormatForbidden` (wrong `contentFormat`) or Browse policy filter — **never** a CAPTCHA, and
  `errorCategory` tells `UserError` vs `SystemError`. `403` on Cloudflare with `cf-mitigated: challenge` = challenge page; `403` with
  `<span class="cf-error-code">1020</span>` = Cloudflare firewall Access Denied rule (SearXNG `raise_for_httperror.py` `is_cloudflare_firewall`); `403` bare without markers
  = plain refusal.
- `404` on Web IQ non-Browse = path misspelled/unsupported endpoint path (spec bug or retired path -> endpoint cooldown/pivot). `404` on Web IQ Browse = target document URL
  not found (caller URL issue, do not pivot Web IQ endpoint!). `404` on DDG page-2 form in specific locale = locale pagination unsupported (SearXNG `duckduckgo.py:415-419`
  notes `zh` locales 403 on unsupported page — generalise to `endpoint_unsupported_for_params` when correlated with locale/pagination).
- `520` on Web IQ Browse = content processing failed (page retrieved, no usable content — `520` granular Browse code). `520` on Cloudflare = edge couldn't get valid
  response from origin. Provider-scoped rules mandatory.

### 10.2 Core RFC status intelligence table (defaults when no provider override)

Every row maps to `StatusDecision` fields defined below. Log column shows `reason_code` emitted in structured logs.

`StatusDecision` struct (pure value returned by `StatusInterpreter` — testable without network):

```go
type StatusDecision struct {
    Class                 string        // ok, rate_limited, auth_failed, refused, challenge, endpoint_drift,
                                        // protocol_mismatch, client_param_error, retryable_transient,
                                        // service_unavailable, pending_async, gone, precondition_failed,
                                        // too_large, unsupported_media, legal_block, format_drift
    RetryMode             string        // none, after_server_retry_after, after_local_backoff, once_immediate_budget, retry_fresh_connection, after_refresh_ready_at
    BackoffScope          string        // none, endpoint, provider, profile_lane, origin_host
    HonourRetryAfter      bool
    CountForBreaker       bool          // increments provider/endpoint failure counter
    AdjustLimiter         string        // none, multiplicative_decrease, additive_increase
    InvalidateTokenIDs    []string      // token specs to invalidate for current lane
    AllowPersonaSwitch    bool          // O4 eligibility (still capped per call)
    AllowEndpointPivot    bool          // O6 eligibility (still respects Retry-After scope)
    FixAction             string        // none, set_https, use_http1_transport, set_content_type_json, use_passage_format,
                                        // prune_optional_headers_once, follow_meta_refresh, resubmit_form_once
    ReasonCode            string        // short stable snake_case code for logs/BuntDB
}
```

Global default table (RFC 9110 / RFC 6585 semantics plus Go `net/http` behaviour):

| Status | Default classification (`Class`) | Retry / backoff (`RetryMode`, timing) | Breaker / limiter | Pivot / persona / fix | Reason / notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `100` Continue / `102` Processing / `103` Early Hints | Handled inside `net/http` (`1xx` informational — `103` hints not final response) | No engine retry | None | None | Stdlib HTTP client skips interim responses before final response returned. |
| `200` OK | `ok` unless classifier finds challenge/soft-block/empty check | None | Limiter success; breaker reset on clean non-challenge | None | Body still goes through DOM/content challenge check (`200` anomaly pages exist). |
| `201` Created | `ok` (for POST flows accepting resource creation) | None | Success | None | Rarely search GET — if endpoint expects HTML search and gets 201 with odd body, classify body normally. |
| `202` Accepted (global default) | `ambiguous_accepted` -> inspect `content_type` and body | Only if provider spec override says async-pending (Web IQ Browse) or token extraction found VQD; otherwise treat DDG/HTML 202 with anomaly markers as challenge (`challenge` class via marker rules) | If classified challenge -> open breaker/backoff; if pending async -> no breaker penalty | No immediate retry on DDG challenge; async pending follows its `retry_after` once within budget or returns pending state | Never blanket-treat 202 as rate limit like Djarvur does — inspect body/header (`anomaly-modal`, `#challenge-form`, `cf-mitigated`). |
| `204` No Content | `ok_empty` for endpoints whose spec allows 204, else `format_drift` | None | No failure if spec `allow_204: true` | Pivot only if unexpected on search endpoint after endpoint failure threshold | Search endpoints returning empty 204 -> treat per spec, never parse empty body as JSON syntax error silently. |
| `206` Partial Content | `ok` only when spec requested Range (`fetch` ranged image/file); unexpected on normal search -> `format_drift` warning | None | No breaker penalty | None | Track content-range header for ranged fetch. |
| `300` Multiple Choices | `redirect` manual policy: pick canonical or follow Link/first location only if policy allows | Bounded redirect follow within `max_redirects` | None | Same-origin check for header/cookie safety | Go `http.Client` does not auto-follow 300. |
| `301` / `302` Found/Moved Permanently | `redirect` (handled by `http.Client` up to limit; note **POST becomes GET** on 301/302 in Go stdlib) | Handled in transport redirects; record final URL | If loop exceeds redirects -> `redirect_error` | Record `canonical_url` in BuntDB so future POSTs use non-redirecting URL | Go `redirectBehavior` changes method for 301/302/303 (`client.go` in stdlib) — preserve `GetBody` note. |
| `303` See Other | `redirect` (always GET after 303 per HTTP semantics; SearXNG `duckduckgo.py:458-460` returns empty result on 303) | Follow within redirect budget | None | Strip sensitive cross-origin headers (Go stdlib does for non-subdomain domains) | Useful after form POST/PRG pattern — FormFlow GETs final URL. |
| `304` Not Modified | `ok_cached` **only** when request had conditional headers and cached copy exists | None | Success (cheap) | Serve cached body from BuntDB cache (only when storage terms allow) | `http.Client` returns 304 as normal response; without cached body -> `format_drift` error. |
| `307` / `308` Temporary/Permanent Redirect | `redirect` — **method and body preserved** (Go uses `req.GetBody`) | Follow within redirect budget (default max 10 stdlib, spec `max_redirects` default 5) | None | Cross-origin auth header stripping preserved | Must validate redirect destination URL (SSRF private-IP guard per hop via `CheckRedirect` AND `DialContext` IP check — `CheckRedirect` alone races DNS rebinding unless dialer also checks IP!). |
| `400` Bad Request | `client_param_error` (`errorCategory` body check may override) | **Never retry unchanged** (`none`) | Do **not** count toward breaker as provider outage (counts as spec/client bug metric separately) | Check body error code: Web IQ `HandlerInvalidInput` scope missing -> action `drop_or_fix_scope_once` (if scope auto-derived from spec — only if explicit param fallback pre-approved, else report config error). General `400` -> report with param summary (no query secret leak) | Retrying malformed params wastes requests and worsens IP reputation. Log field/param name from `technicalDetails` (sanitised, no secret values). |
| `401` Unauthorized | Provider override first: keyed API `auth_failed` (missing/expired API key or bad token) — non-retryable; DDG/HTML unkeyed `401` (`401` community block observed by SearXNG `return42` for Lynx) -> `refused_or_blocked` (`class: refused`, backoff like refusal) | Keyed API: **never retry**. HTML unkeyed: backoff (`challenge_base_backoff_ms` policy, e.g. 5m initial, no tight loop) | Keyed API: no breaker (config error reported to user); HTML `401`: count as block/refusal backoff signal | Keyed API: no rotation/pivot to bypass auth; HTML `401`: block-scope heuristic (no persona hammering on egress block) | Distinguish `auth_missing_or_invalid_key` vs `http_401_block_or_refusal` in logs. |
| `402` Payment Required | `refused` / quota-payment state | Never auto-retry | SearXNG `raise_for_httperror.py` groups **402 and 403** into `SearxEngineAccessDeniedException` — adopt that grouping (`access_denied`) | Failover to provider that doesn't require payment; no UA rotation workaround | Log `reason_code: payment_or_quota_required`. |
| `403` Forbidden (global default) | Sub-classify in order: (1) `cf-mitigated: challenge` or Cloudflare challenge body markers -> `challenge` (`cloudflare_challenge`); (2) CF error `1020` span or `Server: cloudflare` firewall code -> `access_denied` (`cloudflare_firewall_1020`); (3) provider challenge DOM markers (`#challenge-form`, Google `form#captcha-form` / `/sorry/` final URL, Bing `div.captcha`) -> `challenge`; (4) plain body no markers -> `refused` | None inside call for 403 (`RetryMode: none`); store cross-call `backoff` for provider/endpoint on challenge (e.g. 5m initial) or refusal cooldown (endpoint refusal cooldown e.g. 15m configurable) | Open breaker on confirmed challenge (immediate) or count refusal failure toward threshold; limiter `multiplicative_decrease` on challenge | Challenge: `AllowPersonaSwitch` per O4 policy (not if egress-suspected), `AllowEndpointPivot` only when `block_scope == endpoint`; plain refusal: small cooldown + endpoint pivot allowed once within budget; **never** browser fallback (O5 removed) | Log which sub-signal fired (`cf_mitigated_header`, `cf_error_1020`, `dom_selector`, `bare_403`). |
| `404` Not Found | `endpoint_drift` when on known endpoint template with non-SERP 404; `ok_not_found` caller resource miss for `fetch_url` specific URL (not provider failure!); provider override for Web IQ Browse (`404` = target document not found -> caller URL issue) | **Never** retry same 404 endpoint in loop | Endpoint failure counter only (not provider breaker for a single 404); `fetch_url` 404 is caller outcome not provider health failure | `AllowEndpointPivot: true` for search endpoint 404 -> mark endpoint `cooldown` in BuntDB and try next EndpointSpec variant within budget | Log `404_not_found` with `endpoint_id` and URL path (query string redacted — path helps debug `/html` vs `/html/`). |
| `405` Method Not Allowed | `method_mismatch` | No blind retry; only pre-declared method variant once | Endpoint-local | `AllowEndpointPivot: true` to pre-declared alternate-method EndpointSpec (or `headers/fix` method variant from spec `alternate_methods` list) | Check `Allow` response header — log its allowed methods (`Allow: GET, POST`) to choose declared variant! Reading `Allow` header is native standards-driven fix. |
| `408` Request Timeout | `retryable_transient` | Retry once after short jittered backoff within budget | Limiter no harsh penalty; count soft failure | None | Server says client request took too long — reduce form/body size if our body caused it, else single retry. |
| `409` Conflict | `state_conflict` (`retryable_limited`) | For form state/token version conflict: **one** fresh token/form fetch + resubmit max 1; for generic resource conflict: no retry | None | Refresh CSRF form token once (normal CSRF version race) | Distinguish CSRF race vs hard conflict via spec. |
| `410` Gone | `gone` (`endpoint_retired` for endpoint path; Web IQ override for HTTP -> `use_https` fix) | Never retry unchanged path | Mark endpoint long cooldown (24h), not provider breaker | `AllowEndpointPivot: true` for endpoint retirement | `reason_code: gone`. |
| `412` Precondition Failed | `precondition_failed` (often stale `If-Match`/ETag or conditional check) | Drop conditional header and fetch fresh once (for `fetch_url` conditional cache fetch) | None | Re-read fresh state; for CSRF precondition page, re-fetch form once | Do not loop conditional revalidations >1. |
| `413` Content Too Large | `payload_too_large` | Never retry same body size | None | Reduce params/page size only if spec has smaller page variant | Log body byte size. |
| `414` URI Too Long | `uri_too_long` | Never retry same long URL | None | For GET endpoints with POST variant declared in spec (`POST` form body keeps URL short — DDG `/html` supports POST): pivot once to POST variant; else return input validation error (also enforce max query length per spec like 499 chars for DDG upstream observation or Web IQ official 1000-char max **before** request) | Client-side max query length prevents many 414s and DDG >499 issues before network. |
| `415` Unsupported Media Type | `unsupported_media` | Retry once **after** fixing `Content-Type` per endpoint spec (`application/json` for JSON APIs — Web IQ official 415 cause is missing/incorrect `content-type` — or form `application/x-www-form-urlencoded`) | None | `FixAction` sets declared Content-Type/enctype; pivot only if still failing after fix | Spec always sets explicit Content-Type on POST so 415 should be rare and immediately diagnosable. |
| `416` Range Not Satisfiable | `range_invalid` (ranged fetch only) | Adjust range or fetch full once if within body cap | None | Read `Content-Range: bytes */<total>` header to size full request or drop Range header | Only applies to ranged `fetch`. |
| `418` I'm a teapot (non-standard use) | `refused` / block signal when served by WAF as joke/anti-bot code | No immediate retry | Treat like refusal cooldown (not infinite loop) | Failover provider | Rare but real anti-bot custom status code. |
| `421` Misdirected Request | `misdirected` (HTTP/2 connection coalesced to wrong origin server — RFC 9110 §15.5.20) | `retry_fresh_connection` once (retry request on a connection not coalesced for that authority — Go transport may or may not expose fresh-dial knob; bounded: disable keep-alive for that single retry request via `req.Close = true` / fresh client without sharing H2 conn, or back off 1s and retry once) | None | None | RFC 9110 §15.5.20 says user agent **MAY** retry with new connection. Bound to 1 retry max. |
| `422` Unprocessable Content | `client_param_error` | Never retry unchanged | None (client error metric) | Report validation error code if present | Semantic invalid params (e.g. invalid date filter values). |
| `425` Too Early | `too_early` | Retry once after short backoff (TLS replay protection — Go stdlib doesn't enable 0-RTT early data, so rare; safe 1 retry on non-idempotent? Only for GET/search idempotent reads!) | None | None | Only idempotent GETs eligible for automatic retry. |
| `426` Upgrade Required | `protocol_mismatch` | No blind retry; read `Upgrade` header | None | Log `Upgrade` header; transport protocol pin variant if spec has HTTP/1.1 vs HTTP/2 alternative | Log header value. |
| `428` Precondition Required | `precondition_required` (CSRF/session token missing!) | Re-fetch form/token once and resubmit | None | `token_refresh` once on form's CSRF token | 428 often explicitly signals missing CSRF/precondition — native handler target. |
| `429` Too Many Requests | `rate_limited` | `after_server_retry_after` — persist absolute `backoff.until` (derived from `Retry-After` header, RateLimit/reset headers, or JSON `retryAfter`, else local backoff). **Zero** retries inside same call after 429 by default; failover to another provider allowed. Never cache 429 response (RFC 6585 §4 MUST NOT be stored by cache). | `multiplicative_decrease` on limiter rate and concurrency; open provider/endpoint rate backoff until `until` (breaker `open` state or dedicated backoff key — do not count as generic code failure so half-open after full Retry-After) | `AllowPersonaSwitch: false` during backoff; `AllowEndpointPivot: false` on same host/origin when `Retry-After` present — different provider failover only | Log `retry_after_seconds` computed, `source: header_retry_after/rate_header/body_retry_after/local_backoff`, vendor remaining/reset values, status `429`. |
| `431` Request Header Fields Too Large | `headers_too_large` | Retry once **after** bounded cookie/header reduction | None | `prune_optional_headers_once`: drop spec-optional cookies on that origin jar (keep essential session/auth cookies allowlisted in spec; for search scrape no auth cookies needed so drop accumulated jar cookies for that origin once) and omit nonessential headers (`Sec-CH-UA-Full-Version-List` high entropy list etc.) | Log header byte size estimate before/after. |
| `451` Unavailable For Legal Reasons | `legal_block` | Never retry or rotate identity to evade geo/legal block | None (or endpoint availability note) | Failover to another provider only (different provider, not circumvention of legal restriction on target host) | Log `legal_block`, report clearly to caller. |
| `500` Internal Server Error | `retryable_transient` unless body error schema says non-retryable (Web IQ `ScopeFailedToApply` -> scope config handling after `retryAfter`) | Retry at most once after jittered exponential backoff **only** within `max_requests_per_call` budget and only for idempotent GET; otherwise failover | Counts toward breaker (threshold K=3); on half-open probe failure reopens | Failover provider after local retry budget | Never hammer 500 loops. |
| `501` Not Implemented | `protocol_or_method_unsupported` | Retry once on alternate declared protocol/endpoint variant (e.g. HTTP/1.1 variant or alternate endpoint path) | Endpoint-local | Pivot to compatible endpoint variant once | Log server `Server` header if non-sensitive. |
| `502` Bad Gateway | `retryable_transient` | At most 1 retry after jitter backoff within budget for GET, else failover | Counts toward breaker threshold; limiter `multiplicative_decrease` optional on repeated 502 | Failover to another provider | Origin gateway error — switching UA rarely fixes 502; do not rotate identity for 502. |
| `503` Service Unavailable | `service_unavailable` | If `Retry-After` present: store `backoff.until`, **no sleep-and-retry inside call** (fail over to other provider). Without `Retry-After`: at most 1 retry after exponential jitter backoff within budget, else failover | Opens provider backoff on `Retry-After`; breaker failure counter on repeated 503; limiter decrease | Failover to other provider; never path-pivot around service `Retry-After` | Log `retry_after` parsed form and chosen action. |
| `504` Gateway Timeout | `retryable_transient` | At most 1 retry after jitter backoff for GET within budget, else failover | Counts toward breaker; limiter decrease on repeated 504 | Failover to other provider | Distinguish server 504 from our own local `context.DeadlineExceeded` (our timeout logs `client_timeout` separately and is not server fault). |
| `505` HTTP Version Not Supported | `protocol_mismatch` (`http_version_unsupported`) | `once_immediate_budget` **after** switching transport to HTTP/1.1 pin for this origin host (store `s2:transport_pin:<origin>` `{protocol: "http1"}` with **24h TTL**) — then retry same endpoint request once via prebuilt HTTP/1.1-only `http.Transport` | No breaker failure for one corrected retry (count only if HTTP/1.1 retry also fails) | Subsequent requests to that origin read pin from BuntDB and use HTTP/1 transport directly (`Transport.Protocols` with only HTTP1 enabled on dedicated pinned pool) | Directly implements user's `505` example with meaningful adaptive action instead of generic error. |
| `506` Variant Also Negotiates / `507` Insufficient Storage / `508` Loop Detected / `510` Not Extended | Server-side / config specific errors | No retry (except `507` transient disk pressure -> long backoff if retrying later from fresh user call, no in-call retry) | Endpoint-local failure note | Failover to other provider | Rare codes handled deterministically without generic retry storm. |
| `511` Network Authentication Required | `network_captive_portal` (local egress captive portal intercepting network!) | Never retry | No target provider breaker penalty (failure is local network captive portal, not provider!) | Report distinct `network_captive_portal` error to caller with `Location` redirect host logged (sanitised) so operator knows their own network requires login | Big win for diagnostics: a captive portal 511 or captive-portal redirect shouldn't poison DuckDuckGo's breaker! |

Non-standard CDN/provider error codes table (applied only when scope matches — never globally):

| Code | Scope | Meaning (source) | Action |
| :--- | :--- | :--- | :--- |
| `520`–`524` | Cloudflare edge responses (`Server` header contains `cloudflare` or `cf-ray` header present and body is CF error template) | Non-standard Cloudflare origin connectivity/timeout codes (502/503/504-style origin reachability classes; 521 origin refused, 522 origin connection timed out, 523 origin unreachable, 524 origin response timed out) — treat as `retryable_transient` at provider/edge scope (not CAPTCHA) | Backoff with jitter and failover to another search provider; do not count as CAPTCHA challenge or rotate UAs to solve. |
| `520`, `523`, `524` | **Web IQ Browse only** | Official Web IQ error-handling page: `520` Content Processing Failed (no usable content), `523` Crawl Canceled (source host crawl quota), `524` Crawl Timeout (remote host timeout). Granular codes enabled by default. | Parse JSON `errorCode` and `errorCategory` and `retryAfter`: `UserError` -> report target URL failed extraction (not engine rate limit); `SystemError`/`TooManyOnDemandCrawls` -> backoff per `retryAfter` timestamp. Never cache failed body as result. |
| `430` | **Web IQ Browse only (legacy)** | Official error table: `430` Browse Server Error — too many on-demand crawls (legacy error codes). | Treat like rate limit (`rate_limited`), honour `retryAfter` field or header, throttle live-crawl demand. |
| `999` | Non-standard vendor codes occasionally observed in scraping folklore | Do not invent behaviour without observed evidence; default unknown >=400 code -> `unknown_http_error` bucket with safe policy (`no immediate retry`, log status + content-type + bounded marker rule IDs, count breaker only after threshold). | Extensible `status_rules` in provider spec handle any non-standard code explicitly. |

### 10.3 Web IQ error-body override rules (concrete spec example of body-aware status intelligence)

Given the response JSON decoded with a 1 MiB body limit into this stdlib struct:

```go
type errorEnvelope struct {
    ErrorCode     string `json:"errorCode"`
    ErrorCategory string `json:"errorCategory"`
    UserMessage   string `json:"userMessage"`
    RetryAfter    string `json:"retryAfter"`
    RequestID     string `json:"requestId"`
    TraceID       string `json:"traceId"`
}
```

- If `ErrorCategory` equals (case-insensitive per Web IQ docs "All string enum values are case-insensitive") `UserError` -> default `RetryMode: none` unless a specific
  `FixAction` applies (see `AuthContentFormatForbidden`).
- Specific `errorCode` mappings (spec data in `webiq.json` `status_rules`):
  - `AuthUserThrottled` (or `errorCategory` throttle on `429`): `rate_limited`, backoff from JSON `retryAfter` duration `"60s"` (parse format below) -> `backoff:<provider>` persisted.
  - `AuthUserDailyUsageExceeded`: `rate_limited` with daily quota scope (`quota_exhausted_daily` reason code — backoff for retryAfter if given, and mark provider
    unavailable until window/reset; do not retry in-call).
  - `AuthContentFormatForbidden` (HTTP 403): `FixAction: use_passage_format` — rewrite request body `contentFormat` to `"passage"` and ensure `query` present if Browse
    (content-formats doc: Browse passage requires `query`) -> retry **at most once** within call budget. If still 403 -> `refused` config/permission error reported clearly,
    zero further retries.
  - `TooManyOnDemandCrawls` (HTTP 429 or legacy 430): `rate_limited`, parse `retryAfter` **as ISO 8601 UTC timestamp** (format detection handles both anyway), apply
    backoff, no in-call immediate retry.
  - `HandlerInvalidInput` (HTTP 400): `client_param_error` — if message/scope params indicate `scopeName` missing and spec configured a `scopeName`, drop `scopeName`
    fallback only if `allow_unscoped_fallback: true` explicitly set in spec (note `failOnMissingScope` default true exists to protect callers from silent unscoped results —
    so fallback to unscoped must be an explicit spec bool, default **false** for Web IQ!).
  - `ScopeFailedToApply` (HTTP 500 per Web IQ reference): `retryable_transient` with `HonourRetryAfter: true` (docs list `ScopeFailedToApply` among duration `retryAfter`
    codes) — retry once after given `retryAfter` within budget if scope configured, else report scope configuration error.
  - `InternalServerError` (HTTP 500): `SystemError` transient with `retryAfter: "60s"` — store provider backoff 60s, do not sleep 60s inside call, failover to other provider.
  - Log `requestId` and `traceId` in `slog` (they are non-secret support IDs) — do not log `x-apikey` or `Authorization`.

### 10.4 Retry-After and backoff parser — all formats in one function

One stdlib function `ParseServerRetry(headers http.Header, bodyErrorRetryAfter string, now time.Time, cfg BackoffSpec) (until time.Time, source string)`:

1. **HTTP `Retry-After` header** (RFC 9110 §10.2.3): trim space; if all digits -> `strconv.ParseInt` seconds >=0 (`math.MaxInt64` overflow guard) ->
   `until = now + secs*time.Second` (`source: retry_after_seconds`). Else `http.ParseTime(v)` (handles RFC 1123 `time.RFC1123`, RFC 850, ANSI C `time.ANSIC` formats per
   stdlib `http.ParseTime` — fixes today's `http_helpers.go:33` only parsing `strconv.Atoi`) -> `until = parsed` floored at `now` (`source: retry_after_http_date`).
2. **Vendor `X-RateLimit-*` headers (Brave style, verified docs):** parse comma-separated parallel arrays `X-RateLimit-Limit`, `X-RateLimit-Policy` (policy strings of
   the form `50;w=1` — parse the `w=` integer window seconds defensively), `X-RateLimit-Remaining`, `X-RateLimit-Reset` (seconds from now). Pair index-by-index.
   Skip windows with `limit == 0` (`0` = no monthly quota per Brave docs). For any window with `remaining == 0` (or status 429), compute reset deadline
   `now + resetSecs[i]*time.Second` — choose **max** of reset deadlines for exhausted windows so all depleted windows are respected. Also store optional organization 3rd
   values (docs: org shared limit can appear as third value). Persist windows to `s2:limitsnap:<provider>` TTL until `now + maxWindowResetSeconds` (+ grace, capped 32d for
   monthly window).
3. **IETF RateLimit draft fields:** parse `RateLimit` list parameters `a` (available) and `w` (window seconds) defensively (string/token parse, reject malformed); when
   available `a == 0`, reset window `w` gives minimum backoff; prefer `Retry-After` when both exist (draft rule cited in `0023-REPORT-self-contained-provider-engine.md`).
   `RateLimit-Policy` `q` sets observed policy ceiling hint (`min(published, configured)` hard cap still enforced).
4. **Web IQ JSON body `retryAfter` string** (or generic spec-declared JSON pointer `retry_after_json_path`): detect format:
   - If parses via `time.Parse(time.RFC3339, strings.TrimSpace(s))` (also `time.RFC3339Nano` handled by RFC3339 parser in Go) -> absolute `until` timestamp (`source: body_retry_after_iso8601`).
   - Else if matches strict duration pattern `^[0-9]+(\.[0-9]+)?(ms|s|m|h)$` -> `time.ParseDuration` -> `until = now + d` (`source: body_retry_after_duration`). Validate
     `d >= 0` and cap at `max_backoff_cap` (reject negative or absurd durations like `999999h` beyond owner max cap by clamping to cap and logging `backoff_clamped: true`).
5. **Precedence and interaction with call budget (O8):**
   - Precedence: explicit HTTP `Retry-After` header > Web IQ JSON `retryAfter` (server-provided retry guidance) > depleted vendor rate-limit window reset > local exponential backoff computation.
   - **Never** truncate stored `backoff.until` to current request context deadline as `http_helpers.go:38-42` does today. Compute full `until` and write `backoff` key to
     BuntDB with `TTL = until.Sub(now) + 1m` (so key survives until deadline). Then inside the current call: if `until` is far (> remaining call budget or >
     `inline_sleep_max_ms` default 2000ms), do **not** sleep — return `isError` / failover to another provider immediately with `retry_after` timestamp for caller. Only
     short local backoff sleeps (`<= inline_sleep_max_ms`) happen in-call with `select` on timer and `ctx.Done()`. This is the difference between friendly cross-call
     throttling and today's in-call retry eating the timeout.

Exponential backoff formula with **full jitter** (O8 exponential backoffs, no lockstep retries):

- Deterministic base cap: compute capped exponential without float overflow:
  `cap := float64(base_ms)`; repeat `attempt` times: `next := cap * factor; if next >= float64(max_ms) { cap = float64(max_ms); break }; cap = next`.
  Also cap loop iterations at 32 (`attempt` clamped to <=32 so even huge attempt number O(1) cost).
- Full jitter sample: `sleepMs = randFloat64() * cap` uniformly in `[0, cap)` (full jitter). For cross-call `backoff.until` without sleep, store deterministic
  `until = now + jitteredWindow` where jitteredWindow is sampled once per open event (e.g. uniform in `[0.5*cap, cap]` — so workers don't all wake at exact millisecond
  while backoff isn't shorter than half the server signal; if `Retry-After` came from server, use exact server `until` with at most +5% positive jitter on scheduled retry
  floor — **never jitter earlier than server Retry-After**).
- Injectable `Clock` (`Now() time.Time`) and `Rand` (`Float64() float64` interface) in engine constructor so unit tests assert exact deadlines with fixed seed/fake clock.

Upstream reference numbers (SearXNG `settings.yml` read 2026-12-26 — **context only, not provider limits and not recommended verbatim**):
SearXNG's default `suspended_times` are `SearxEngineAccessDenied: 180` (3m), `SearxEngineCaptcha: 3600` (1h), `SearxEngineTooManyRequests: 180` (3m),
`cf_SearxEngineCaptcha: 1296000` (15 days — note comment above it says "suspend for 2 weeks" in Python source while numeric default is 1,296,000s = 15
days), `cf_SearxEngineAccessDenied: 86400` (24h), `recaptcha_SearxEngineCaptcha: 604800` (7 days). Those long Cloudflare/reCAPTCHA suspensions are
for multi-user public SearXNG instances protecting shared server IPs from weeks-long bans. For a user-directed MCP server, store server
`Retry-After` faithfully, use shorter configurable backoff for transient refusals (proposal 3m initial rate-limit local backoff when no
`Retry-After`, 5m initial challenge backoff escalating 5m -> 15m -> 1h cap) and expose `retry_after` to caller so operator controls retry timing.
Also SearXNG `outgoing` defaults: `request_timeout: 3.0` seconds, `pool_connections: 100`, `enable_http2: true` — aggressive short 3s timeout is
for metasearch fan-out across dozens of engines; our 15s client budget (`config.DefaultTimeout`) is appropriate, with `ResponseHeaderTimeout` ~10s added.

### 10.5 Friendly concurrency, retry budgets, and failure logging (O8)

Single per-call `Budget` object (passed by pointer/context through orchestrator, tokens, FormFlow, pivots — every HTTP request consumes 1 token **atomically before sending**):

| Budget field | Proposed default | What it prevents |
| :--- | :--- | :--- |
| `MaxRequestsTotal` | `6` HTTP requests per tool call (including VQD fetch, token refresh, refresh hops, endpoint pivots, form resubmits — VQD normal search = 2 requests so 6 leaves room for bounded recovery without runaway loops) | Kills nested-retry multiplication (Djarvur O(N^2) bug). When budget exhausted -> stop network calls immediately and return best typed outcome or failover error naming budget exhausted. |
| `MaxRetriesSameEndpoint` | `1` (and only for classes marked retryable: transport EOF/reset, 408, 421 fresh connection once, 500/502/504 without `Retry-After` once, 505 after HTTP/1.1 pin, 415 after Content-Type fix, 403 `AuthContentFormatForbidden` after passage fix) | Zero retries on ordinary 400/401/403/404/410/422/451/429/challenge inside call. |
| `MaxTokenRefreshes` | `1` per token ID per call | Token acquisition cannot loop. |
| `MaxFormResubmits` | `1` | Form CAPTCHA/CSRF cannot guess-loop. |
| `MaxPersonaSwitches` | `1` per call | O4 rotation cannot try many UAs inside one call. |
| `MaxEndpointPivots` | `2` per call (and each pivot consumes from `MaxRequestsTotal = 6`) | O6 pivot bounded and deterministic. |
| `MaxRefreshHops` | `3` (also counted inside `MaxRequestsTotal`) | Meta-refresh loops impossible. |

Concurrency and friendliness controls:

- **Process-wide upstream semaphore** (in-memory buffered channel, fixed capacity e.g. `16`, never resized channel under load — weight/permits
  acquired via mutex+count or fixed channel semaphores sized at startup from max config): bounds total in-flight HTTP requests from all concurrent
  MCP tool calls combined, protecting both upstreams and host sockets. Separate from per-provider concurrency semaphores.
- **Per limiter-group token bucket + minimum spacing + interval jitter:** before dispatch, limiter enforces `rate`/`per` window and minimum
  inter-request spacing `min_interval_ms` plus `interval_jitter_ms` polite jitter (Colly `Delay` + `RandomDelay` precedent — pure polite scheduling
  to avoid lockstep bursts from simultaneous MCP calls; does not claim to mimic human timing for bypass). Concurrency cap per limiter-group
  is enforced by the dynamic `active`/`target`/`notify` gate defined below (never resize a buffered semaphore channel under load).
  Verified `golang.org/x/sync@v0.25.0/semaphore` (module `golang.org/x/sync` already direct at `go.mod:18`) provides `NewWeighted`, `Acquire`,
  `TryAcquire`, and `Release` but **no `SetLimit` method** — which is why the mutex plus broadcast-channel gate below is used for adjustable
  concurrency. `Transport.MaxConnsPerHost` also caps live connections per host at the transport layer (today `client.go` leaves it `0`).
- **In-flight request singleflight (request deduplication):** key =
  `SHA256(tool | normalized_query | locale | safesearch | freshness | maxResultsBucket | strategy/laneScopeHash)`. Concurrent identical tool calls within the same scope
  share one underlying search execution via existing `singleflight.Group` (already direct dep). Result returned to all callers. Different callers with different
  `session_id`s get different scopes (cookie/session isolation), avoiding cross-session data mixing while still coalescing bursts from one session.
- **Result cache before limiter and before network:** for providers whose `policy.result_storage == "ttl_cache"` and `result_cache_ttl_ms > 0`, check
  BuntDB `s2:cache:` first — check cache **before** backoff/breaker so a cached answer can serve even while a
  provider is cooling down (friendly to user and provider). Never serve expired entries; BuntDB TTL handles expiry. Serve larger cached page for
  smaller `max_results` requests when `max_results` bucket key stores actual cached count and slice length <= cached count. Never cache 403/429/503/
  challenge responses (429 explicitly forbidden by RFC 6585 §4). For Open Library set explicit result TTL per its storage terms/docs (terms silent on
  short cache — proposal 10m placeholder, `1 req/s` unidentified or `3 req/s` identified ceiling always enforced). For Web IQ (`memory_call_only`)
  and Brave (terms transient-only per `0023-REPORT-self-contained-provider-engine.md`) `result_storage` forbids BuntDB result cache — cache only in local call variable.

Structured failure and decision logging (where O8 "log the failures and reasons" lands):

- Use `slog.WarnContext(ctx, "engine_request_decision", ...)` (or `slog.ErrorContext` for hard errors, `Info` for normal challenge/backoff events,
  `Debug` for verbose candidate scores). `serve.go:70` JSON handler writes to `io.MultiWriter(os.Stderr, logBuffer)` — stderr for operator logs and
  `logBuffer` for `get_internal_logs`. Warn logs never go to stdout.
- Standard field set (bounded, privacy-safe, secret-free):
  - Identity/context: `provider`, `endpoint_id`, `tool`, `session_id` (if non-empty; or hash), `lane_id` (opaque random ID, fine), `profile_id`, `strategy_mode`, `limiter_group`.
  - Outcome: `http_status` (int, or `0` for transport error), `media_type` (base media type only, e.g. `text/html` — not full charset parameters needed), `class` (our
    `Class`), `challenge_class` (specific like `cloudflare_turnstile`, `ddg_anomaly`, or `""`), `reason_code` (stable enum from `StatusDecision` — never free-form unbounded
    body text), `error_code` (Web IQ `errorCode` if present, else `""`), `error_category` (`UserError`/`SystemError`), `rule_id` (matched classifier rule ID).
  - Timing/limits: `latency_ms`, `attempt`, `budget_remaining`, `backoff_ms` (jittered local sleep chosen), `backoff_until` (RFC3339 UTC string, `""` if none),
    `retry_after_source` (`retry_after_seconds`, `retry_after_http_date`, `rate_header`, `body_retry_after_duration`, `body_retry_after_iso8601`, `local_backoff`, `""`).
  - Decision taken: `decision_action` (`retry_same`, `rotate_persona`, `pivot_endpoint`, `refresh_token`, `follow_refresh`, `resubmit_form`, `pow_solve`, `backoff_wait`,
    `failover_provider`, `fail`, `serve_cache`), `decision_reason` (stable snake_case code e.g. `status_404_endpoint_drift`, `cf_mitigated_challenge`,
    `sticky_blocks_threshold_reached`, `explicit_retry_after_respect`, `http_505_pinned_http1`, `pow_difficulty_over_cap`, `budget_exhausted`).
  - Support IDs: `request_id` / `trace_id` when returned by API (Web IQ fields) or `cf-ray` header (Cloudflare support ray ID — safe, helps operator support).
  - **Redaction (tested by unit tests on captured log output):** never log `Cookie`, `Set-Cookie`, `Authorization`, `x-apikey`, proxy URLs with userinfo, token values
    (`vqd`, CSRF tokens, CAPTCHA tokens), or full request URLs with query strings. Log `url_host` and `url_path` (path may contain tokens on rare REST routes — apply path
    segment redaction or log only route template `endpoint_id`; safest log `url_host` + `endpoint_id` and `query_hash` = first 12 hex of SHA-256 of normalized query +
    `query_len` instead of raw query text. For `fetch_url` target URLs, log scheme + host + sanitized path without query, or hash URL). Also log `body_bytes_read` (int)
    instead of body snippets. Never put raw exception strings containing URLs with query tokens into logs — wrap/redact error strings with helper
    `redactURLStrings(err.Error())` replacing query values of sensitive keys.
- Rate-limit noisy logs: a backoff storm of 100 callers hitting `Open` breaker should not emit 100 Warn lines per second into `logBuffer` (would
  evict useful earlier logs from fixed-size ring). Log state transitions at `Warn`/`Info` (Closed->Open with reason, Open->HalfOpen, HalfOpen->Closed/Open), and log
  suppressed-call hits at `Debug` with per-provider counter summary (or rate-limit summary log once per minute via last-logged timestamp in memory). Counts themselves are
  always persisted in BuntDB metrics.

### 10.6 Heuristic feedback loops from status statistics (closed-loop adaptation)

Engine computes rolling statistics from real responses in BuntDB (`s2:statushist:<provider>` 24h TTL + in-memory hot cache) and adjusts behaviour
via bounded, deterministic rules (every rule has golden tests):

1. **Endpoint 404 surge:** last 20 responses on an endpoint have >=3 HTTP 404s while earlier window had 0 -> transition endpoint to `degraded`,
   run spec conformance sanity (if known markup selectors now find 0 items on non-challenge 200 pages too -> mark `format_drift` flag in endpoint
   health record) and prefer alternate EndpointSpec in ranking for next real calls. Never auto-rewrite selectors by guessing — surface diagnostic
   `format_drift_suspected` so a MADR/spec update fixes selectors with goldens.
2. **Header-driven rate ceiling tracking:** on keyed APIs emitting `X-RateLimit-Limit` / `RateLimit` limits, set effective limiter `rate` =
   `min(publishedCeiling, observedWindowLimit/windowSeconds, configuredCeiling)` — automatically slow down if Brave subscription/organization
   shared limit is lower than static spec `50/s` (Brave docs explicitly warn limits shared across all keys of subscription and optional org limit).
3. **IP-scope saturation detector:** `block_scope` state machine from §8.4 — when `egress_scope_evidence` dominates `profile_scope_evidence` in
   current 60s window, set session `persona_rotation_suppressed_until = now + providerBackoff` so O4 adaptive rotation doesn't waste fresh profiles
   against an IP block. Clear suppression automatically once backoff expires and a real user request succeeds cleanly on a fresh lane.
4. **Locale/parameter capability memory:** when a specific `(endpoint_id, locale, page > 1)` returns `403`/`404` repeatedly (2 times on real user
   requests) while same endpoint `page == 1` works, store `s2:endpoint_cap:<hash>` `{page_gt_1_supported: false}` (TTL 24h) so future page>1 requests
   on that locale use pagination `form_replay` or return honest unsupported/limit message instead of re-triggering 403s (SearXNG `zh` pagination
   403 lesson generalised to data).
5. **Transport pin memory:** `505` pins HTTP/1.1 for `(origin scheme://host)` for 24h in BuntDB (`s2:transport_pin:<hash>`). Any subsequent request
   to that origin in that window uses pinned `Protocols` HTTP/1 transport automatically. Successful HTTP/1 requests never clear pin until TTL expiry
   (or after 24h TTL expires and one normal request on default transport — if 505 again, re-pin for 24h). Persist pin survives process restart.
6. **Strategy bandit (conservative, contextual, bounded):** for policy choices among safe candidates — `{stay_sticky, switch_sticky_profile_once, rotate_per_search_mode}`
   and `{candidate EndpointSpec IDs}` — track outcome utility per context bucket
   `(provider, contextBucket)` where context bucket is coarse (`default`, `post_block_window`, `high_challenge_period`) — never bucket by query
   text (avoid unbounded key cardinality!). Utility of action `a` over rolling window (stats stored with 24h TTL and exponential decay):
   `U(a) = meanReward(a) + explorationBonus * sqrt(ln(totalPulls + 2) / (pulls(a) + 1))` (UCB1-style exploration term, `meanReward` =
   `successReward 1.0` minus `challengePenalty 1.0` minus `latencyPenalty min(0.5, avgLatencyMs/20000)`). Bounds on action space:
   - Contextual bandit **never** chooses an action that violates rate limits, `Retry-After`, `MaxRequestsTotal`, or policy `challenge_policy`.
   - Exploration forced minimum pulls are tiny (`minPullsBeforeExploit = 3` per action in window) and all pulls happen on real user calls.
   - Sticky-first initial prior set via initial pseudo-counts (`pseudoPulls` higher on `stay_sticky` so it genuinely tries sticky first per O4).
This gives the engine a principled, testable "heuristic + algorithm" way to pick between sticky and per-search strategies and endpoint ordering
using outcomes stored in BuntDB — better than ad-hoc `if` spaghetti, while keeping rules auditable via persisted counters (`s2:policy_stats` TTL 24h).

**Dynamic concurrency gate (`limiter.go`) without `SetLimit`:** verified local `golang.org/x/sync@v0.25.0/semaphore/semaphore.go` has `NewWeighted`,
`Acquire`, `TryAcquire`, `Release` and **no `SetLimit` method** (`x/sync` module itself is already direct at `go.mod:18`). To change target concurrency
safely at runtime without Colly's orphaned-channel deadlock, use a ~30-line stdlib gate:

- State under `mu sync.Mutex`: `active int`, `target int` (always >=1), `notify chan struct{}` (initially `make(chan struct{})`).
- `Acquire(ctx)`: loop: lock `mu`; if `active < target` then `active++`, unlock and return nil; else capture `ch := notify`, unlock `mu`, and
  `select { case <-ctx.Done(): return ctx.Err(); case <-ch: }` then re-loop.
- `Release()`: lock `mu`; `active--`; `close(notify)`; `notify = make(chan struct{})`; unlock. Closing old channel broadcasts to all waiters; each
  wakes, re-checks `active < target` under lock, and exactly `target` permits succeed — held permits are never orphaned and changing `target` via
  `SetTarget(n)` (`target = max(1, n)`, same close-and-replace broadcast) never touches in-flight permits.

## 11. BuntDB data model: every type, role, item, and TTL (O4, O6, O8)

### 11.1 What "life of the session" means for BuntDB TTLs (MCP reality)

This MCP server speaks stdio JSON-RPC and registers tool handlers with an optional `session_id` string from the shared base input
(`internal/util/mcp_helpers.go` — `UniversalBaseInput = diagnostics.BaseInput`, used by all search tools). **There is no `session/close` MCP tool**
in this server. Therefore "saved for the life of the session" cannot rely on a client sending a close message.

Define session lifetime precisely (proposed and encoded in spec/constants):

- **Session key identity:** `sessionKey = callerSessionID` when non-empty, else a per-process anonymous default bucket `"default"` (or derived from
  explicit caller identity when configured — never derive session identity from raw UA string).
- **Session TTL = sliding idle expiry:** default `SessionIdleTTL = 24h` (`24 * time.Hour`) on all `s2:sess:` and session-scoped lane/jar keys.
  Every time a session record or its lanes/jars are touched for a real tool call, refresh TTL (`Set` with `Expires: true, TTL: SessionIdleTTL`)
  inside the update transaction. So active sessions keep their state for their whole active life; idle sessions expire after 24h without activity.
- **Optional hard session ceiling:** session record stores `created_at` and `hard_expires_at = created_at + SessionMaxLife` (proposal
  `SessionMaxLife = 7 * 24h`, spec constant configurable). Even if idle TTL keeps being refreshed, once `now >= hard_expires_at` on read the
  session is treated as expired and rotated/reset cleanly — prevents a multi-week `session_id` from pinning a profile forever.
- **Session-scoped cookies:** stored under prefix `s2:cookie:s:<bootID>:<jarID>:...` with `bootID` a per-process random identifier and BuntDB TTL =
  `SessionIdleTTL` (24h) refreshed with session activity. On `Store.Open`, startup cleanup deletes all keys matching `s2:cookie:s:*` whose
  `<bootID>` segment differs from the current process's `bootID`, in bounded batches inside `db.Update`, followed by `db.Shrink()` so expired
  bytes are physically removed from the AOF file. Session cookie lifetime within a process therefore follows session life (24h idle TTL, hard
  session cap from session root `hard_exp_ms`) and never resurrects after process restart.
- **Persistent-capable cookies** (cookies with explicit `Expires` or positive `Max-Age`) go to prefix `s2:cookie:p:<jarID>:...` with BuntDB TTL =
  `min(effective cookie lifetime, 24h max_cookie_ttl)` (`Fixed` — never extended on read). Never write result bodies from `memory_call_only`
  providers to BuntDB at all. Option R7 in §17 offers memory-only session cookies instead of writing them to BuntDB's on-disk AOF file.
- **24h fixed-TTL items** (explicit owner choice): endpoint discovery facts, endpoint stats, status histograms, profile stats, policy outcome
  stats, robots cache, transport pins, header negotiation cache, and diagnostic decision ledger. Fixed 24h (`now + 24h` on write — for rolling
  windows store `window_start` inside value so statistical window slides even if TTL refreshes, and use `Expiry` reset policy explicitly noted in
  table below — mark which TTLs are **sliding on write** vs **fixed from creation**! BuntDB `tx.Set` with `Expires:true` resets TTL on each update;
  to keep a true 24h fixed window without extending forever, store `expires_at` inside value and check on read, or only set TTL when creating key.
  We specify both `ttl` and `refresh_on_write` per row below so there is no ambiguity).

### 11.2 Namespace overview and key rules

- All new keys start with **`s2:`** (schema version 2 state namespace). Existing legacy keys `vqd:`, `cookie:`, `ua:`, `health:` are never read by
  new engine. Migration policy: let legacy `vqd:` (5m TTL) and `health:` (1h TTL, refreshed on update) lapse; delete `ua:*` keys in a bounded
  startup cleanup transaction when O4 profile store replaces them (and remove `SeedUAPool()` call at `serve.go:116`); legacy `cookie:` entries
  expire within max 24h naturally, or clean in bounded batch startup job. Bounded startup cleanup loops over keys via `AscendKeys(prefix+"*")`
  collecting keys to a slice of at most e.g. 1000 per transaction so cleanup never runs one giant unbounded write transaction.
- **Hash keys with unbounded input:** query strings, URLs, cookies domains? Domains bounded, URLs/queries unbounded — key segments derived from
  query or URL use `b64.RawURLEncoding.EncodeToString(sha256.Sum256(...)[:16])` (16-byte/128-bit hash truncated — collision probability negligible
  for <= millions of keys, 22-char compact key segment). Never embed raw query or full URL in a key (today's `ua:current:<full URL>` shows why).
- **Value envelope:** every JSON value struct has a version integer field with json tag `v` (always value `2`) and timestamps in RFC3339Nano UTC strings or Unix
  milliseconds (`int64`) — choose Unix milliseconds `int64` consistently inside JSON values (`*_at_ms`, `*_until_ms`) for compact values and easy
  numeric comparisons without string time parsing, and `time.Duration` fields stored as integer ms (`*_ms`).
- **Sensitive value classes:** token values (VQD, CSRF) and cookie values are **bearer/session secrets** — stored in BuntDB only inside namespaced
  records, never written to logs, never included in diagnostic ledger values, and file permissions `0600` enforced. API keys (`x-apikey` etc.)
  **never stored in BuntDB at all** — read from environment/config per call and held in memory only.

### 11.3 Exhaustive BuntDB item catalog

Legend for **TTL refresh column**: `Sliding` = each `Set` resets BuntDB TTL (state persists while touched); `Fixed` = value carries `exp` deadline
and code checks `now < exp` on read (BuntDB TTL set to `exp - now` only on insert or updated to remaining lifetime, not extended past `exp`).
All default numbers in this table are **proposed defaults** subject to MADR confirmation.

#### A. Session root, session provider state, and persona lanes

| Key pattern | Role and JSON item fields (names abbreviated for readability; all types concrete Go fields in struct) | Value size bound | TTL (`buntdb.SetOptions`) and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:sess:<b64(sessionHash)>` | Session root record: `v`, `session_key_hash`, `created_at_ms`, `last_seen_ms`, `hard_exp_ms` (created+SessionMaxLife), `active_mode` (`sticky_normal`, `per_search_trial`, `per_search_rest`), `mode_switches_count`, `strategy_cooldown_until_ms`, `last_sticky_profile_id` per provider map (bounded to known provider IDs <=16), `strategy_history` small summary counters. | <= 4 KiB | `SessionIdleTTL` = 24h, **Sliding**; `hard_exp_ms` checked in code (`Fixed` hard cap 7d) | Read at start of session-bound call; updated on mode transitions and session activity |
| `s2:sessprov:<b64(sessionHash)>:<provider>` | Per-session per-provider state: `v`, `provider`, `active_lane_id`, `persona_mode`, `persona_switches_this_hour` (window reset in value), `persona_rotation_suppressed_until_ms`, `block_scope` (`unknown`, `profile_suspected`, `endpoint_suspected`, `egress_suspected`), `block_scope_scores` (`profile_evidence`, `endpoint_evidence`, `egress_evidence` floats), `last_endpoint_id_by_tool` map (`web`->endpoint ID, bounded <=8 keys), `http1_pinned_origins` list (bounded <=32 origins) | <= 4 KiB | `SessionIdleTTL` = 24h, **Sliding** (hard cap `hard_exp_ms` inherited from session) | Read before choosing lane/endpoint; updated after every response on session/provider |
| `s2:lane:<laneID>` | Persona Lane record (§8.3): `v`, `lane_id` (UUID string), `session_id_hash`, `provider`, `profile_id`, `jar_id`, `mode`, `state` (`active`, `cooling_down`, `retired`), `consecutive_blocks`, `consecutive_successes`, `searches_served`, `assigned_at_ms`, `last_used_ms`, `cooldown_until_ms` | <= 1 KiB | `SessionIdleTTL` = 24h, **Sliding** whenever lane used (lane belongs to session; idle >24h lane naturally expires) | Read/written on lane allocation, assignment, block/success outcome inside `db.Update` |
| `s2:lanelease:<b64(sessionHash)>:<provider>:<b64(scopeHash)>` | Active lane index for per-search ring: `{ring_index int, ring_size int, generation int}` — updated atomically in same `db.Update` that reserves next lane so parallel calls don't all pick same lane | <= 256 B | `SessionIdleTTL` = 24h, **Sliding** | Per-search allocation (`db.Update` read-modify-write of `ring_index = (ring_index+1)%ring_size`) |
| `s2:profilebag:<provider>:<b64(sessionHash)>` | Shuffle-bag cursor for non-repeating profile picks: `{bag: []string of profile IDs (<=256 entries), pos int, generation uint64}` | <= 4 KiB | `SessionIdleTTL` = 24h, **Sliding** on draw | Drawn atomically in `db.Update` when assigning fresh sticky profile or per-search lane |

#### B. Cookies and client state (cookies per lane/jar)

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:cookie:p:<jarID>:<domain>:<b64(path)>:<name>` | **Persistent-capable cookie v2 record** (`StoredCookieV2`): `v`, `name`, `value` (secret at rest), `domain` (lowercase no leading dot), `path` (non-empty normalized default path `/` or dir), `host_only` bool, `secure` bool, `http_only` bool, `same_site` (`Default`/`Lax`/`Strict`/`None` string enum — store raw enum label or int, never rewrite 0 to Lax on restore), `expires_at_ms` (computed from `Max-Age` or `Expires` and 24h cap; `0` only in session bucket), `max_age` int, `created_at_ms` (for RFC sort tie-break), `last_used_ms`, `bound_profile_id`, `bound_ua_hash` (`sha256` first 8 bytes hex), `spec_version` | <= 8 KiB per cookie | `min(Expires, spec max_cookie_ttl 24h)` -> BuntDB TTL = that remaining duration, **Fixed** (expires at cookie's own expiry; sliding only if server re-sets cookie — correct HTTP semantics!). Jar `max_cookie_ttl` cap 24h enforced even if server sets year-long cookie. | `http.CookieJar.SetCookies` from responses (on every `Set-Cookie` response); read in `Cookies(u)` filtered by domain-match, host-only flag, default path-match, secure scheme, not expired, and (if `bind_profile: true` on jar policy) profile match |
| `s2:cookie:s:<bootID>:<jarID>:<domain>:<b64(path)>:<name>` | Session cookie record (server sent neither `Expires` nor positive `Max-Age`) with the same `StoredCookieV2` fields plus `session_only: true` and `expires_at_ms: 0` | <= 8 KiB | `SessionIdleTTL` 24h **Sliding** on session activity (checked against session `hard_exp_ms`); prior-boot `<bootID>` keys deleted and shrunk at startup | `SetCookies` when session cookie received; read via `Cookies(u)` after expiry and session-cap checks |
| `s2:jarmeta:<jarID>` | Jar metadata: `{v, jar_id, lane_id, profile_id, created_at_ms, last_used_ms, cookie_count_estimate (int), refresh_counter}` | <= 512 B | Session cookie -> `SessionIdleTTL` 24h Sliding; persistent jar -> 7d Fixed checked via `last_used_ms` | Read/written when jar created or accessed for jar-level metadata (`profile_id` binding check before sending cookies) |
| `s2:cookiestats:<provider>` | Aggregate cookie health (no values): `{total_set, total_deleted, refused_domain_count, expired_on_set_count, eviction_over_cap_count, max_cookie_bytes_seen, updated_at_ms}` | <= 1 KiB | 24h Sliding on update (window reset if `now - window_start > 24h` stored in value `window_start_ms` so rolling day window resets — mark `window_start_ms` in value) | Updated inside `SetCookies` transaction periodically (or in-memory atomic counters checkpointed every 60s to avoid BuntDB write on every Set-Cookie — **recommended: in-memory counters + 60s checkpoint** to keep HTTP response handling fast) |

**Cookie jar hard rules (`BuntDBJarV2` fixing §3.3 bugs):**

- **Cookie key and uniqueness:** key suffix is `<domain>:<b64url(path)>:<name>` — includes `path` (base64 RawURLEncoding avoids delimiter
  collisions) and omits `host_only` from the key because stdlib `cookiejar` entry `id()` is `domain;path;name` (`jar.go:117-120` verified).
  `host_only` is stored as a boolean field inside `StoredCookieV2` and enforced in `Cookies(u)` domain matching. An incoming domain cookie and a
  host-only cookie with the same normalised domain, path, and name overwrite each other exactly as in stdlib `cookiejar`.
- Default path computed on `SetCookies` when `c.Path == ""` or `!strings.HasPrefix(c.Path, "/")` using stdlib `defaultPath` logic (RFC 6265 §5.1.4: directory of request URL
  path up to last `/`, `/` root edge cases; copy stdlib algorithm from `jar.go:411-422` behavior reimplemented and differential-fuzzed).
- **`Max-Age` precedence and TTL bug fixed:** stdlib `cookie.go:36-39` documents `MaxAge=0` = attribute absent and `MaxAge<0` = delete now
  (equivalent to `Max-Age: 0`), and parser lines `193-195` map `0` or negative header values to `c.MaxAge = -1`. So deletion condition is exactly
  `c.MaxAge < 0` (plus `Expires` already in the past when `Max-Age` is absent). Today's `BuntDBJar` also has a **ninth bug**: for positive
  `Max-Age` (say `Max-Age=30`) without `Expires`, `c.Expires` stays zero in Go and `cookies.go:187-193` assigns `cookieMaxTTL` (24h) instead of
  30 seconds. In `BuntDBJarV2`, compute effective expiry once on store: if `c.MaxAge > 0`, lifetime = `time.Duration(c.MaxAge) * time.Second`
  (takes precedence over `Expires` per RFC 6265 §4.1.2.2); else if `c.Expires` non-zero, lifetime = `time.Until(c.Expires)`; else session cookie.
  Clamp persistent lifetime to `min(lifetime, 24h max_cookie_ttl)` (guard `c.MaxAge` overflow before multiplying: clamp values above 86400 seconds
  to the 24h cap before multiplying `time.Duration`), store `expires_at_ms = nowMS + lifetimeMS` and BuntDB TTL = lifetime, and check
  `expires_at_ms > nowMS` on every `Cookies(u)` read.
- Session cookie with `Expires` zero: TTL follows session policy (above), never `cookieMaxTTL` arbitrary 24h disk persistence across reboots.
- Outgoing `Cookies(u)` collects matching cookies across domain buckets and sorts in Go `sort.SliceStable` by (1) longer `Path` first (`len(path)` descending), (2) smaller
  `created_at_ms` earlier — RFC 6265 §5.4. Return `[]*http.Cookie` with `Raw`/`Unparsed` zeroed and `SameSite` preserved as stored.
- `Domain` acceptance: keep existing `publicsuffix.List` public-suffix rejection and `domainMatch` — do not weaken.

#### C. Tokens, VQD, and flow state

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:token:<provider>:<b64(scopeHash16)>` | Cached flow token record: `{v, token_id (e.g. "vqd"), value (secret string), created_at_ms, profile_id, lane_id, jar_id, query_norm_hash, locale, safesearch, source_endpoint_id, use_count int, max_uses int}` | <= 2 KiB | `min(TokenSpec.ttl_ms, spec max cap)` (VQD default proposal 5 min = `300000` ms), **Fixed** (TTL set once at acquisition; each use increments `use_count` in `Update` **preserving original TTL** — BuntDB `Set` resets TTL by default! To increment `use_count` without extending token life, pass remaining TTL computed from `created_at_ms + ttl_ms - now` — crucial detail so token cache TTL doesn't become immortal under use!). | Token lookup before acquisition; `use_count` update after request; explicit `tx.Delete` on `invalidate_on` outcome |
| `s2:tokenstats:<provider>:<token_id>` | Passive token lifetime/use statistics (no token value!): `{window_start_ms, issued, cache_hits, cache_misses, invalidated_total, invalidated_by_reason map[string]int (bounded keys <=16), age_bucket_counts map[string]int (fixed buckets "lt30s","30_120s","120_300s","gt300s"), use_bucket_counts map[string]int (buckets "u1","u2","u3","u4_10","u10plus")}` | <= 2 KiB | **24h Fixed window** (`window_start_ms` + 24h in value; BuntDB TTL = `min(24h, exp-now)` reset on write to remaining time — after window rolls, reset counters and start new 24h window) | Incremented in memory atomically and flushed/checkpointed to BuntDB on token invalidation and every 60s — tells us true VQD lifetime/usage patterns without probing |
| `s2:flowurl:<lane_or_session>:<token_id>` | Discovered flow URL template for `url_flow` tokens (`d.js` base URL path+host and safe non-token param map `{"t":"D","l":"us-en","ct":"US"}`, `discovered_at_ms`, `source_page_url_hash`) — **never stores `vqd` in this record** (token stays in `s2:token` with proper TTL) | <= 2 KiB | `SessionIdleTTL` = 24h **Sliding** with session (or Fixed 24h — choose SessionIdleTTL 24h Sliding since bound to lane/session cookies) | Read when endpoint uses `url_from_dom` / flow template; written on `deep_preload_link` discovery |

#### D. Backoff, circuit breakers, rate-limit windows, quotas, and limiters

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:backoff:<scope>:<provider>[:<endpointID>]` | Authoritative backoff-until record: `{v, scope (`provider`/`endpoint`/`origin`), provider, endpoint_id, until_ms (absolute epoch ms), reason_code, class, http_status, error_code, source (`retry_after_seconds`/`retry_after_http_date`/`rate_header`/`body_retry_after_duration`/`body_retry_after_iso8601`/`local_backoff`), step int, created_at_ms}` | <= 1 KiB | BuntDB TTL = `(until_ms - now_ms) + 5m grace` capped at `max_open_backoff` (e.g. 24h cap for extreme server Retry-After, owner-configurable), **Fixed** to `until_ms` (code checks `now < until_ms` — grace period exists only so key isn't evicted a few ms early by clock rounding; code never honours past `until_ms`) | Written on 429/503 Retry-After, challenge open, repeated transient failure backoff; read on every dispatch (fast single `tx.Get`, hot cached in memory map invalidated by local updates for sub-microsecond check) |
| `s2:breaker:<scope>:<id>` | Circuit breaker state: `{v, scope, id, state (`closed`/`open`/`half_open`), consecutive_fails, consecutive_ok, opened_at_ms, open_until_ms, step int, last_failure_reason, last_change_ms}` | <= 1 KiB | TTL = `open_until_ms - now + 1h` when open (or 24h for closed half-healthy counters? Use TTL `24h` Sliding on state transition only — state transitions happen at most a few times per outage, not per request — in-memory mutex authoritative per request) | State transitions only (never write BuntDB per Allowed check — keep in-memory breaker object loaded from BuntDB at startup) |
| `s2:limitsnap:<provider>` | Observed rate-limit response headers snapshot (Brave `X-RateLimit-*`, IETF `RateLimit`, etc. — **numbers and timestamps only, no secrets**): `{v, provider, windows: []{limit, remaining, reset_at_ms, window_s, kind (`second`/`month`/`org`/string), source_header}, org_present bool, updated_at_ms}` | <= 4 KiB | `min(30d, now + maxWindowSeconds)` BuntDB TTL **Fixed to last reset window horizon** (set on response headers receipt — refreshed on response from server like headers themselves, which is legitimate server-driven freshness) | Updated on any response carrying limit headers; read to set effective limiter ceiling and compute early pacing |
| `s2:quota:<provider>:<yyyy-mm>` | Local monthly successful-request quota counter for providers with monthly budgets (e.g. Brave monthly quota tracking where headers show monthly window `w=2592000` and `limit > 0`): `{v, month_utc (`YYYY-MM`), successful_requests int, admitted_requests int, server_reported_remaining int64 (-1 if unknown), month_reset_at_ms, updated_at_ms}` | <= 512 B | BuntDB TTL = `month_reset_at_ms - now_ms + 24h` (expires 24h after UTC calendar month reset — cleans old months automatically), **Fixed** to month boundary; value `month_utc` checked in code | Updated on admitted requests and settled on success per Brave rule (`successful requests` count toward monthly billing/quota while all admitted count per-second — `successful_requests` incremented only on 2xx non-challenge, `admitted_requests` on every admitted). Caveat documented: local counter is best-effort because other apps sharing key also consume quota — server `X-RateLimit-Remaining` header always reconciles `server_reported_remaining` |
| `s2:limiter:<limiterGroup>` | Checkpoint of adaptive limiter state: `{v, limiter_group, adaptive_rps (float64), adaptive_concurrency int, consecutive_successes int, updated_at_ms}` | <= 512 B | `24h` **Fixed** (`exp` = `updated_at_ms` + 24h checked on load — don't apply stale limiter state older than 24h after process down) | Checkpointed from in-memory limiter every 60s and on major AIMD change (concurrency halve), never per request; read once at process start (if fresh and spec_version unchanged, else spec defaults) |

#### E. Endpoints, discovery, capabilities, and robots (O6)

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:endpoint:<provider>:<endpointID>` | Endpoint discovery & performance facts (provider-global across sessions for this egress): `{v, provider, endpoint_id, spec_version, state (candidate/preferred/degraded/cooldown), canonical_origin, canonical_path, canonical_params (non-secret allowlisted params only), method_effective, post_downgraded_by_redirect, success_ewma, challenge_ewma, latency_ewma_ms, consecutive_fails, last_status, last_ok_at_ms, last_fail_at_ms, cooldown_until_ms}` | <= 2 KiB | `24h` **Sliding** BuntDB TTL on metric checkpoint updates; embedded `cooldown_until_ms` is an absolute **Fixed** deadline checked in code on read | Updated after response classification for endpoint; read by endpoint ranker |
| `s2:session_ep:<b64(sessionHash)>:<provider>` | Session-specific endpoint preference & disabled endpoints (O6 session facts): `{v, session_hash, provider, preferred_by_tool map[string]string (tool->endpointID, <=8), disabled_for_session map[string]string (endpointID->reason code, <=16), endpoint_rank_overrides map[string]int (bounded), updated_at_ms}` | <= 4 KiB | `SessionIdleTTL` = **24h Sliding** (tied to session TTL and `hard_exp_ms` of session) | Updated when session marks endpoint disabled for session or learns preferred endpoint; read on endpoint selection for session |
| `s2:endpoint_cap:<b64(capHash16)>` | Runtime parameter-capability discovery facts (e.g. pagination unsupported for `(endpoint, locale)`, custom `df` filter unsupported): `{v, endpoint_id, capability_key (enum string like "page_gt_1" or "df_custom"), locale, supported bool, evidence_status int, evidence_count int, first_seen_ms, last_seen_ms}` | <= 1 KiB | `24h` **Fixed** from `first_seen_ms` (BuntDB TTL set to `first_seen_ms + 24h - now` on each write so observation updates never extend expiry; fact expires 24h after discovery for re-verification on real traffic) | Written after repeated (>=2) real observations of parameter failure while baseline works; read in endpoint eligibility check |
| `s2:robots:<host>` | Parsed robots rules cache (RFC 9309): `{v, host, rules_json (parsed rules for our product token only), fetch_status_class (enum: ok_200 / no_rules_4xx / disallow_all_5xx_or_network), fetched_at_ms, ttl_seconds (<=24h per RFC 9309 cache rules)}` | <= 64 KiB (bounded robots parser input >=500 KiB read cap per RFC 9309; serialized matched group rules for our product token only — storing only our matching group's parsed rules cuts size dramatically) | `min(24h, server Cache-Control max-age if smaller/valid)` — **Fixed** TTL = that duration, no refresh on read | Read before requests whose spec `robots_policy` says `respect` (never fetch `robots.txt` per search query — cache once per 24h); fetched via dedicated robots fetch with public-IP validation |
| `s2:originmeta:<host>` | Origin metadata learned from headers/DOM: `{v, host, meta_referrer_policy, referrer_policy_header, accept_ch (slice of hint names, max 16), accept_ch_updated_ms, transport_proto_pin (`"http1"` or `""`), transport_pin_until_ms, last_content_type, last_charset, server_cdn_family (informational only, never proof), updated_at_ms}` | <= 2 KiB | **24h Sliding** BuntDB TTL on updates; `transport_pin_until_ms` absolute fixed deadline inside value checked in code | Updated when responses carry `Referrer-Policy`, `Accept-CH`, or meta referrer tags, or `505` transport pin set |

#### F. Health, status-code intelligence, adaptive policy statistics, and diagnostic ledger (O8)

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:health:<provider>` (new v2 value format replacing legacy `health:` keys under `s2:` namespace) | Provider health EWMA: `{v, provider, ewma_success float64, ewma_latency_ms float64, challenge_count int, rate_limit_count int, timeout_count int, transport_error_count int, consecutive_provider_fails int, last_success_ms, last_failure_ms, window_start_ms}` | <= 1 KiB | `24h` **Sliding** BuntDB TTL on 60s checkpoints; counter fields reset when `window_start_ms` + 24h is reached, while EWMA fields carry over continuously | In-memory atomics updated per outcome; checkpointed to BuntDB every 30–60s and on breaker transitions (never `db.Update` per search request!) |
| `s2:statushist:<provider>` | Rolling HTTP status-code and error-code histograms for O8 status intelligence: `{v, provider, window_start_ms, window_s (3600s rolling window with cur and prev sub-maps), status_counts map[string]int (max 64 keys), error_code_counts map[string]int (max 32 keys, overflow into other key), class_counts map[string]int (enum classes, max 25), last_updated_ms}` | <= 8 KiB | **24h Fixed** BuntDB TTL refreshed to remaining window lifetime (`now + 24h` on checkpoint so active stats don't vanish mid-day; `cur`/`prev` hourly windows roll by timestamp arithmetic in code so ratios like "404 rate this hour vs prior hour" are exact) | In-memory counters updated per response; checkpoint every 60s to BuntDB; read by heuristic feedback rules (§10.6) and diagnostics |
| `s2:profile_stats:<provider>:<profileIDHash>` | Per-profile outcome statistics (supports O4 selection avoiding chronically bad profiles): `{v, provider, profile_id, window_start_ms, attempts, successes, challenges, blocks_403_401, rate_limits, consecutive_challenge_rate float64 (EWMA), last_challenged_ms}` | <= 1 KiB | 24h Sliding checkpoint on outcome (checkpointed periodically; `window_start_ms` rolls counters every 24h) | In-memory per-profile stats updated per response on that profile; checkpoint every 60s and on lane block decision; read by shuffle-bag eligibility filter (skip profiles with challenge EWMA > threshold e.g. 0.7 until cooldown) |
| `s2:policy_stats:<provider>:<contextBucket>:<actionID>` | Action/policy outcome statistics for UCB1-style bounded strategy selection (§10.6 #6): `{v, provider, context_bucket (fixed enum: default / post_block / high_challenge), action_id (allowlisted ID, max 8), pulls, successes, challenges, sum_latency_ms, reward_ewma, updated_at_ms}` | <= 1 KiB | 24h **Sliding** on checkpoint (or 24h window via `window_start_ms` — use 24h Sliding on checkpoint so learning across a busy day persists, and `reward_ewma` decay handles non-stationarity) | Updated in memory on real call outcome; checkpoint every 60s and on mode transition; read when policy selects mode/action |
| `s2:challengeobs:<provider>:<challengeClass>` | Observation counters per challenge family (pure counts, zero bodies): `{v, provider, class, count, first_seen_ms, last_seen_ms, last_http_status, outcomes map[string]int (outcome key -> count, bounded to max 10 allowlisted action/outcome IDs)}` | <= 2 KiB | 24h Sliding checkpoint on new observation (at most once per minute per key write to avoid hot BuntDB write per challenge — keep hot counters in memory and checkpoint) | Updated on classifier match and action outcome; read for passive reports and diagnostics (`challenge_observed` summary) |
| `s2:decision:<b64(sessionOrProviderHash)>:<tsMillis>-<randSuffix>` | **Diagnostic decision ledger ring** (O8: "save state discovery and session facts" and "log failures and reasons"): compact decision event `{v, ts_ms, provider, endpoint_id, profile_id, lane_id (last 8 chars only optional), session_hash_short, http_status, class, challenge_class, error_code, reason_code, decision_action, decision_reason, retry_after_ms, latency_ms, budget_remaining}`. **Never** stores query text, URL query, token, cookie, headers with secrets, or body text. Key begins with zero-padded 13-digit millisecond timestamp (`fmt.Sprintf("%013d", tsMs)`) so keys are lexicographically ordered by time! | <= 512 B per event | **24h Fixed** TTL = 24h (set at insert; BuntDB expires automatically) **plus** count-cap pruning: on periodic maintenance (every 5 minutes or every 200 inserts) run one `db.Update` scanning `AscendKeys("s2:decision:" + scopePrefix + "*")` and deleting the oldest keys if count > `MaxDecisionEvents` (proposal `2000` per provider, `5000` total) | Written asynchronously/in-memory ring flushed in small batched `Update` (e.g. batch up to 20 events per transaction every 2s or on process shutdown — avoids one BuntDB write per failed request while keeping state fresh); read for offline/operator diagnostics |

#### G. Result and page caches (strictly bounded by terms and storage policy)

| Key pattern | Role and item fields | Value size bound | TTL and refresh | Written / read on |
| :--- | :--- | :--- | :--- | :--- |
| `s2:cache:<tool>:<b64(cacheKeyHash16)>` | Cached normalized search results **only** for specs with `result_storage == "ttl_cache"`: `{v, tool, provider, endpoint_id, spec_version, fetched_at_ms, results []models.SearchResult (already unwrapped URLs and truncated descriptions <= snippet cap), query_norm_hash}` | <= 512 KiB hard cap per cached value (skip caching if marshalled size > cap) | `min(spec.result_cache_ttl_ms, policy.result_cache_max_ttl_ms)` (proposal DDG 10m = 600,000 ms placeholder subject to owner confirmation; Open Library 10m placeholder — `0` disables caching; Brave/Web IQ transient policies set `0` / `memory_call_only` and never write this key), **Fixed** TTL = duration at fetch time (never extend on cache hit — hits do not touch key so BuntDB TTL naturally expires at original fetch+TTL) | Read on every call **before** backoff/breaker/network (cached results served without network); written after clean `ok` result parse (never for 403/429/503/challenge/format_drift responses) |
| `s2:condcache:<hash>` | Conditional HTTP cache for `fetch_url` / robots (ETag, Last-Modified) — optional L1 feature for `fetch_url` GET caching: `{v, url_hash (key), final_url (origin + path only, query stripped), status, headers_subset (only Content-Type, ETag, Last-Modified, Cache-Control fields — never Set-Cookie), body, fetched_at_ms}` | <= 2 MiB hard cap | `min(spec.fetch_cache_max_ttl 24h, max(60s, Cache-Control max-age))` — **Fixed** | Read to send `If-None-Match` / `If-Modified-Since`; `304` serves cached body (and refreshes cache headers per RFC 9110 §13.1.4) |

Notes on table key choices (cleanups before implementation):

- Section 11.3 defines **30 key patterns** across groups A–G (`Accept-CH` negotiation fields live inside `s2:originmeta`). A unit test enumerates
  every key-builder function's constant prefix and asserts it belongs to this documented set and every `map` field respects its cardinality cap.
- All `map[string]int` or `map[string]string` fields inside persisted JSON values have **hard cardinality caps** enforced in code (drop rare new keys
  into `"other"` once map reaches cap — e.g. 32 error codes, 64 status codes, 16 endpoints) so a malicious or chaotic server returning novel error
  strings cannot make BuntDB values grow without bound. BuntDB itself holds the whole dataset in memory — bounding value sizes protects host RAM.
- Values never include API keys, proxy passwords (`url.User` credentials stripped before any URL stored), or raw query strings. URLs stored in
  `canonical_url` have sensitive query keys removed (`vqd`, `token`, `key`, `api_key`, `auth`, `session`, `sid`, `csrf` — case-insensitive key match)
  or only scheme+host+path stored (`https://html.duckduckgo.com/html/` — path only is enough for canonical endpoint URL and contains **no query
  secrets at all**: recommend storing `canonical_origin` and `canonical_path` separately, plus `canonical_extra_params` allowlisted non-secret
  params only — cleanest!).

### 11.4 Sample Go record structs (illustrative types, JSON tags, TTL handling)

```go
type TokenRecordV2 struct {
    V               int    `json:"v"`                  // always 2
    TokenID         string `json:"token_id"`            // "vqd", "csrf", ...
    Value           string `json:"value"`               // secret in store; never logged
    CreatedAtMS     int64  `json:"created_at_ms"`
    TTLMS           int64  `json:"ttl_ms"`              // original acquisition TTL
    ProfileID       string `json:"profile_id"`
    LaneID          string `json:"lane_id"`
    JarID           string `json:"jar_id"`
    QueryNormHash   string `json:"query_norm_hash"`
    Locale          string `json:"locale"`
    Safesearch      string `json:"safesearch"`
    UseCount        int64  `json:"use_count"`
    MaxUses         int64  `json:"max_uses"`            // 0 = unlimited until TTL
}

func (r *TokenRecordV2) RemainingTTL(nowMS int64) time.Duration {
    exp := r.CreatedAtMS + r.TTLMS
    if nowMS >= exp {
        return 0
    }
    return time.Duration(exp-nowMS) * time.Millisecond
}

// In BuntDB Update when incrementing UseCount: pass RemainingTTL(nowMS), never r.TTLMS,
// so reading/updating a token never extends its lifetime.

type BackoffRecordV2 struct {
    V         int    `json:"v"`
    Scope     string `json:"scope"`      // provider / endpoint / origin
    Provider  string `json:"provider"`
    Endpoint  string `json:"endpoint_id,omitempty"`
    UntilMS   int64  `json:"until_ms"`
    Reason    string `json:"reason_code"`
    Class     string `json:"class"`
    Status    int    `json:"http_status"`
    ErrorCode string `json:"error_code,omitempty"`
    Source    string `json:"source"`
    Step      int    `json:"step"`
}

type EndpointFactV2 struct {
    V                     int     `json:"v"`
    Provider              string  `json:"provider"`
    EndpointID            string  `json:"endpoint_id"`
    SpecVersion           int     `json:"spec_version"`
    State                 string  `json:"state"`
    CanonicalOrigin       string  `json:"canonical_origin"`       // e.g. "https://html.duckduckgo.com"
    CanonicalPath         string  `json:"canonical_path"`         // e.g. "/html/" — no query tokens
    CanonicalParams       map[string]string `json:"canonical_params,omitempty"` // allowlisted non-secret params only
    MethodEffective       string  `json:"method_effective"`
    SuccessEWMA           float64 `json:"success_ewma"`
    ChallengeEWMA         float64 `json:"challenge_ewma"`
    LatencyEWMS           float64 `json:"latency_ewma_ms"`
    ConsecutiveFails      int     `json:"consecutive_fails"`
    LastStatus            int     `json:"last_status"`
    CooldownUntilMS       int64   `json:"cooldown_until_ms"`      // absolute fixed deadline
    UpdatedAtMS           int64   `json:"updated_at_ms"`
}
```

### 11.5 BuntDB operational invariants and safeguards

1. **Single-writer transactions are short CPU-only functions:** never call `HTTPDoer.Do`, `time.Sleep`, `singleflight.Do` (which itself performs
   network fetch!), or `regexp.Compile`/`cascadia.Compile` inside `db.View` or `db.Update`. Precompile matchers at spec load outside transactions;
   pass already-marshalled `[]byte`/`string` values into `Update` where possible (marshal JSON **before** `db.Update` closure when value doesn't
   depend on prior state — reduces lock hold time to map writes). BuntDB serialises writers globally across all keys.
2. **Hot-path counters in memory + periodic BuntDB checkpoint:** per-request health, status histograms, and decision events update `sync/atomic` or
   small mutex-guarded maps in memory and flush every 30–60s (and on `Close`) to BuntDB. Stops BuntDB append-only file from growing gigabytes under
   high request rates and avoids an fsync queue on every search. BuntDB default `SyncPolicy` is `EverySecond` (upstream README "Durability and fsync" —
   up to ~1 second of committed writes can be lost on OS crash/power loss; process clean exit flushes). Acceptable for caches/limits/metrics —
   never treat BuntDB counters as exact financial billing ledgers.
3. **In-memory limiter/breaker authoritative for concurrency:** BuntDB stores restart snapshots; live admission decisions use in-memory mutex
   state (limiter tokens, `active` concurrency gate, breaker `half_open_inflight` flag) so concurrent goroutines never read stale BuntDB state and
   over-admit. Rehydrate in-memory state once on startup from fresh `s2:` snapshots (`backoff.until_ms > now`, `breaker` open until `open_until_ms`,
   limiter checkpoint <24h old). In-memory state and BuntDB both updated on state **transitions** (open/close/half-open) synchronously after network
   outcome so a restart immediately after breaker open still respects backoff.
4. **BuntDB TTL vs physical file cleanup:** expired keys stop matching `Get` immediately, but physical records remain in the append-only file until
   `Shrink`/auto-shrink. Existing `store.go` `shrinkLoop` runs every 6h (`store.go:22-25,107-120`) and config uses `AutoShrinkPercentage: 50`,
   `AutoShrinkMinSize: 25 MiB`. Keep that (or shorten shrink interval to e.g. 1h in MADR if cookie churn grows file) — and session-cookie purge on
   startup still runs `Shrink()` once after startup purge so old session cookie values are actually removed from file (per `0011-MADR-close-the-buntdb-lock-before-tempdir-cleanup.md`: `Close()`
   DB and release `mcp-buntdb` lock before `TempDir` cleanup in tests, never leave shrink goroutine running after `Close`).
5. **File permissions and lock:** `store.go:49` opens via `mcpbuntdb.OpenBuntDB` then chmods `0600` at `:57-59`. Future store hardening MADR can set
   restrictive `umask` around open (mutex-protected process-wide umask is global so do once at startup before goroutines spawn) or pre-create file
   with `os.OpenFile(dbPath, os.O_CREATE|os.O_RDWR, 0600)` and close before `OpenBuntDB` so file never exists with wider permissions. If `OpenBuntDB`
   fails and store falls back to `:memory:` (`store.go:50-54`), log `Warn` with reason — caller and diagnostics should know persistence is disabled.
6. **Multi-process boundary:** BuntDB allows one writer process; `mcp-buntdb` advisory lock and existing `run.lock` (`docs/architecture.md:16-17`)
   prevent two standalone processes sharing file. When lock fails and store falls back to `:memory:`, two processes do **not** share session state
   — document and expose `persistence: "memory_fallback"` in diagnostics so nobody assumes shared BuntDB state across processes.
7. **Value and key caps tested:** `ValidateSpec` and unit tests assert `json.Marshal` output size <= documented per-key cap before `tx.Set` (if value
   exceeds cap — e.g. cached results >512 KiB — skip write and increment `cache_write_skipped_size` metric rather than erroring the user search).
8. **Shutdown flush:** `Store.Close()` cancels shrink loop, stops limiter/metrics checkpoint ticker (via same cancel context + `WaitGroup` so no
   goroutine touches closed DB after close — race test `go test -race` covers close-under-load!), flushes final checkpoint best-effort, then calls
   `db.Close()` and `mcpbuntdb.ReleaseDBLock(dbPath)` (`store.go:90-94`).

## 12. Interim generator from `acp-go-sdk2` and migration to `go-schemagen` (O7)

Owner O7: base generator core on `acp-go-sdk2` for now; migrate to `go-schemagen` once it is in place. This section records exact source facts,
results from compiling and running a modified copy in `/tmp` (never touching either repository), and a concrete copy/adapt + migration design.

### 12.1 Source facts of `acp-go-sdk2` generator

- Location in that repo: `cmd/generate` (relative paths cited by repo + path, never real-machine absolute path). Its **own nested `go.mod`**:
  `module github.com/maccavelli/acp-go-sdk2/cmd/generate`, `go 1.27.5`, **no `require` lines**.
  `go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...` inside `cmd/generate` returned **only its own module's packages** — generator
  is **100% Go standard library** (zero external module dependencies). Adopting it does not add any dependency to this repo's `go.mod` when copied.
- Repo state inspected: `acp-go-sdk2` HEAD `a315363` (2026-12-23); last commit touching `cmd/generate` was `34ffa87` (`2026-12-21`
  `build(go): require Go 1.27.5 and drop the floor`). Local `git tag -l "cmd/generate/*"` returned **no tags** for the nested module.
- Licence: `acp-go-sdk2/LICENSE` is **Apache-2.0** (no root `NOTICE` file present in checkout). Copying source into this repository requires
  preserving Apache-2.0 copyright headers where present, including Apache-2.0 license text with copied files, stating changes, and adding attribution
  notice (`NOTICE` or provenance doc). Note also: **this repository (`mcp-server-duckduckgo`) currently has no root `LICENSE` file** (`ls LICENSE*`
  returned nothing and `README.md` has no licence section). Flag for owner: repository licensing clarity is needed for redistribution hygiene
  generally; regardless of project licence choice, Apache-2.0 notices and license text for copied generator files must be included (Apache-2.0
  permits use in larger works under different terms for those original parts if notices preserved — state factual compliance items in MADR).
- Entry structure:
  - `cmd/generate/main.go` is `package main` (Go forbids importing a `package main` program as a library — any Go program doing
    `import _ ".../cmd/generate"` fails compile with "is a program, not an importable package"). `main()` calls `run(os.Args[1:])`, which calls
    `runWith(args, &model.ACP)` (`main.go:32-34`). `runWith` is unexported. Its `internal/{load,model,emit,output,...}` packages are Go `internal`
    packages under `cmd/generate/internal/`, so Go's `internal` visibility rule **forbids importing them from `mcp-server-duckduckgo`** even if
    nested module were added to `go.mod`.
  - `model.Protocol` (`internal/model/protocol.go:17`) is an ACP-specific rules table (`Methods`, `Interfaces`, `CapabilityRules`, `PatchFields`,
    etc.), documented in its comment: "Build applies each rule only where the schema carries its subject, so a schema without the subject builds
    as if the rule were absent". Passing `&model.Protocol{}` is supported by `runWith` signature (already parameterised `main.go:39` for tests!).
  - `load` expects a **schema directory** with fixed file names `meta.json` and `schema.json` (`load.go:328` and `:344`). `parseSchema`
    (`load.go:295-307`) **already rejects duplicate keys in the schema file** (`duplicateKey(b)` at `:296`) and requires top-level object to have
    **only `$defs`** (`exactKeys` at `:305` on anonymous struct `{Defs ... json:"$defs"}` — so root `"$schema"`, `"$id"`, `"title"` keys are **rejected**;
    canonical schema file must have root object `{ "$defs": { ... } }` and put `$schema` reference nowhere at root, or only in docs).
  - `Definition.UnmarshalJSON` (`load.go` around `:124-146`) rejects unknown keywords via `decodeStrict` (`DisallowUnknownFields` + `exactKeys`
    case-exactness check) — so any JSON Schema keyword **not** in `Definition` struct **fails generation loudly** rather than being silently ignored.
    Boolean schemas `true`/`false` are accepted by JSON unmarshal but `boolSchema` comment says: *"We ignore the semantic difference in codegen and
    treat both as permissive/unknown shapes."*

### 12.2 Empirical scratch runs (copy in `/tmp/acpgen-probe`, stdlib-only)

We copied `cmd/generate` to `/tmp` and ran `go run .` against a small `ProviderSpec`/`Limits`/`TokenSpec` `$defs` schema with
`minimum`, `maximum`, `minLength`, `enum`, `default`, `format: int`/`int8`, `additionalProperties: false`, and `meta.json`
`{"version":1,"agentMethods":{},"clientMethods":{}}`. Results (all observed outputs):

| Step | Exact scratch change | Observed result |
| :--- | :--- | :--- |
| 1 | Only replace `runWith(args, &model.ACP)` with `runWith(args, &model.Protocol{})` in `main.go` | **Failed type-check**, zero output files written (good atomic `output.Check` before `output.Write` behaviour!). Errors: generated `agent_gen.go` and `client_gen.go` still emitted and reference ACP runtime symbols `undefined: Connection`, `ConnectionOption`, `buildConnection`, `AgentConnAware`, `RequestError`, `NewMethodNotFound`, `gateFunc`, `asc.handleWithExtensions` ("and 30 more"). |
| 2 | Also change `sdkPackage = "acp"` to `"spec"` in `internal/emit/file.go` and remove `agent_gen.go` / `client_gen.go` entries from `builds` | Still failed type-check: `undefined: validation`, `undefined: RuleMinimum`/`RuleMaximum`, `unknown field Value/Rule/msg in struct literal of type ValidationError` (note `msg` is **unexported** on `ValidationError` so shim must be **in the same Go package** as generated `types_gen.go`). |
| 3 | Add hand-written `errors.go` shim **in package `spec`** containing `validation{abs func(string) bool; closed bool}`, `ValidationRule string`, 9 `Rule*` constants (`RuleAbsolutePath`, `RuleMinLength`, `RuleMinimum`, `RuleMaximum`, `RuleOneVariant`, `RuleOneMember`, `RuleExcludedValue`, `RuleEnum`, `RuleMinItems`), and `ValidationError{Type, Field string; Value any; Rule ValidationRule; msg string}` with `Error()` | **`go run` exited 0.** Generated `constants_gen.go` (240 B), `types_gen.go` (10.6 KB), `helpers_gen.go` (66 B), `schema_gen_test.go` (4.2 KB). `go test` on output package **passed compilation** (`[no tests to run]` for generated files alone: `schema_gen_test.go` emits `schemaType` registry helper structs, not `Test*` functions). Generated types have exported `Validate() error` and unexported `validate(how validation) error`, custom `UnmarshalJSON`/`MarshalJSON` (on struct types with defaults/flattening). `Validate()` checks `minimum`, `maximum`, `minLength` (`utf8.RuneCountInString`), nested `Validate`, and closed enums with `RuleEnum`. |

Keyword facts (`internal/model/keywords.go` map — exact contents):

- Structural (`TreatStructure`): `$ref`, `allOf`, `anyOf`, `oneOf`, `discriminator`, `not`, `unevaluatedProperties`, `properties`, `items`, `title`.
- Type (`TreatType`): `type`, `format` (string `format` is **annotation only** per map comment: `integer and number; on a string, an annotation` — so
  `format: "duration"` or `"uri"` on strings generates no check!), `additionalProperties` (schema map values), `enum`, `const`.
- Decode/encode: `required`, `x-deserialize-default-on-error`, `x-deserialize-skip-invalid-items`, `x-deserialize-default-on-null`, `default`.
- Validation: `minimum`, `maximum` (both `TreatTypeOrValidate` — `json.Number` exact bounds retained), `minLength` (`TreatValidate` — character count),
  `minItems` (`TreatValidate` — **only `1` allowed**; model refuses other bounds per map comment), `if` and `then` (mapped `TreatValidate` in map but
  `keywords.go` comment explicitly says: *"`minItems` 1 only ... the model refuses any other bound, and if and then wherever it builds a type"* —
  **do not use `if`/`then`**!).
- Annotations/protocol: `description`, `deprecated` (bool, non-null), and ACP-only `x-method`, `x-side`, `x-docs-ignore` (avoid all `x-*` in our
  schema — go-schemagen profile only adds `x-open-enum` and we don't need it).
- **Not declared in `Definition` (so loader rejects them with error):** `pattern` (as JSON Schema keyword!), `maxLength`, `maxItems`,
  `exclusiveMinimum`, `exclusiveMaximum`, `minProperties`, `maxProperties`, `multipleOf`, `patternProperties`, `dependentSchemas`,
  `dependentRequired`, `$schema`, `$id`, `$anchor`, `examples`, `readOnly`, `writeOnly`, `default` **is** supported, `else`. Verify by test
  (`TestUnsupportedSchemaKeywordsFailGeneration`) asserting generation exits non-zero on each of them — ensures no silent schema drift.
- Uncommitted `go-schemagen/model/keywords.go` in local checkout has **the same list** plus `x-open-enum` (its `minimum`, `maximum`, `minLength`,
  `minItems`, `default` map entries match `acp-go-sdk2`; its MADR `0001-MADR-shared-go-stdlib-schema-generator.md` (in `go-schemagen`) target table intends `pattern`
  restricted later, line 181). Therefore
  **authoring `provider-spec.schema.json` inside the intersection above migrates with near-zero schema rewrites.**

Three concrete traps proven by running generated code in scratch:

1. **`default` + `required` together breaks defaults.** In our `Limits` with `required: ["max_concurrency", "max_difficulty_hex"]` and
   `max_difficulty_hex` `default: 3`, generated `decodeKeys` called `requireKeys(..., "max_concurrency", "max_difficulty_hex")` **before** the
   default block, so JSON `{"max_concurrency":2}` failed with:
   `ProviderSpec: Limits: missing required property "max_difficulty_hex"`.
   Removing `max_difficulty_hex` from `required` fixed it: generated struct field became pointer `*int8` with default block
   `a.MaxDifficultyHex = new(int8(3))` and decode succeeded. (My first scratch log printed pointer address with `%d` — verified with pointer
   assignment source and struct dump that default value is correct.) **Rule: never list a property with `default` in `required` in the schema** —
   add a schema-linter check `if _, hasDefault := prop.Default; hasDefault && slices.Contains(schema.Required, name)` -> specgen fails loudly with
   clear error.
2. **`additionalProperties: false` is NOT enforced by generated `UnmarshalJSON`.** Generated `decodeKeys` calls `foldKeys` on declared fields then
   `json.Unmarshal(b, &a)` into type `Alias` (plain struct unmarshal). Test with `{"limits":{"max_concurrency":2,"extra_unknown":true}, ..., "extra_top":1}`
   returned `err == nil` — unknown keys silently ignored. And `objectKeys` (`json.Unmarshal` into `map[string]json.RawMessage`) collapses duplicate
   JSON keys to the last value. For a numeric-budget spec engine, a typo like `"max_diffculty_hex": 5` would be silently ignored and the engine
   would run with the default budget — unacceptable.
   - Also `foldKeys` (`types_gen.go` generated helper, read lines 317–341) merges keys that match declared names under Unicode `strings.EqualFold`
     (e.g. `"Max_Concurrency"` folded to `"max_concurrency"` keeping last key in input order) to mirror `encoding/json` behaviour — so case-typos
     are silently accepted by generated unmarshal too.
   - **Clean fix in hand-written spec loader pre-pass (independent of generator internals, so it survives migration to go-schemagen unchanged):**
     - Step A — duplicate-key detector (~50 lines stdlib): scan input JSON bytes once with `json.NewDecoder` (`Token()` stream with explicit object-key
       stack / state tracking whether expecting key vs value): return error `duplicate JSON key %q at <path>` if any object contains same exact key
       twice (O(bytes) time, O(depth) memory; cap depth e.g. 64).
     - Step B — strict key schema validator (~90 lines stdlib): recursively validate `json.RawMessage` tree against embedded schema document's
       `$defs` (resolve internal `$ref` `#/$defs/Name` strings by map lookup): for `object` node compute `allowed` set from `properties` and check
       **every exact key in raw map** exists in `allowed` (case-sensitive — rejects `Max_Concurrency` and unknown keys), check `required` presence
       (generated `Validate`/`requireKeys` also checks required — belt and braces), recurse into each property value's schema and into array items;
       for `anyOf`/`oneOf` schema nodes try each branch on a copy of path context and accept if at least one branch validates strictly (and for
       `oneOf` optionally require exactly one branch to pass — matches `Validate` union semantics). Return first error naming **JSON path and
       offending key name only** (never log values, since spec values might contain sensitive strings in future). Run Step A+B in `LoadProviderSpec`
       **before** `json.Unmarshal` into generated struct, then call generated `spec.Validate()`, then `spec.ValidateSemantics()`.

### 12.3 Recommended interim integration: copy-with-provenance into `internal/specgen` (Option A)

Why not direct module import (Option B)? Direct import is impossible without upstream changes because entrypoint is `package main` with unexported
`runWith`, packages are under `cmd/generate/internal/` (Go internal visibility rule), `sdkPackage` is hardcoded, and nested module is untagged
(adding it to `go.mod` would require an untagged pseudo-version and still couldn't import `internal` packages or `package main`).

**Option A (recommended):** copy the stdlib-only generator core packages (`internal/load`, `internal/model`, `internal/emit`, `internal/output`,
`internal/util`, and their non-ACP test helpers where portable) from `acp-go-sdk2` pinned at commit **`a315363`** (file subtree last commit
`34ffa87`) into `internal/specgen/` in this repository, adapted to a data-only library + small CLI wrapper. Retain upstream copyright/license headers,
place full Apache-2.0 text at `internal/specgen/LICENSE` and attribution `internal/specgen/NOTICE` stating that portions derive from
`github.com/maccavelli/acp-go-sdk2/cmd/generate` at commit `a315363` licensed under Apache-2.0. Write `internal/specgen/PROVENANCE.json`:

```json
{
  "upstream_repo": "https://github.com/maccavelli/acp-go-sdk2",
  "module_subdir": "cmd/generate",
  "pinned_commit": "a315363",
  "subdir_last_commit": "34ffa87",
  "license": "Apache-2.0",
  "files": {
    "load/load.go": {"upstream_sha256": "<64 hex filled at generation/vendoring time>", "sha256": "<current local sha256>"}
  },
  "adaptations": [
    "Package import paths rewritten to mcp-server-duckduckgo/internal/specgen/...",
    "Added RenderWith(m, Options{PackageName, DataOnly}) so non-data-only Render retains upstream signature",
    "DataOnly builds omit agent_gen.go, client_gen.go, helpers_gen.go when empty, and omit empty RPC interfaces",
    "sdkPackage replaced by per-render package name (emit/file.go lines 27, 89-90, 92, 103)",
    "Added data-only LoadSingleSchema(path) reading one {\"$defs\": ...} file without meta.json (no ACP meta needed)",
    "Added schema linter rejecting default+required on same field and unused ACP rules"
  ]
}
```

What files from `builds` to emit in `DataOnly` mode:

- Verified `builds` at `internal/emit/file.go:162-169`:
  `{constants_gen.go, types_gen.go, agent_gen.go, client_gen.go, helpers_gen.go, schema_gen_test.go}`.
- Data-only emits `constants_gen.go` and `types_gen.go` (both keep — in our scratch `constants_gen.go` had enum constants and `types_gen.go`
  self-contained all unexported helpers `objectKeys`, `requireKeys`, `foldKeys`, `lastKey` at lines 293–350!).
- `helpers_gen.go` in scratch was 66 bytes (just header + `package spec` — empty file); omit it when rendered output has no declarations beyond
  package clause, or keep emitting it harmlessly — keeping `helpers_gen.go` (66 bytes) is simplest with minimal patch and keeps `output.Write`
  file list stable. Omit `agent_gen.go` and `client_gen.go` in `DataOnly`. Omit `schema_gen_test.go` in `DataOnly` (it emits only registry
  `schemaType` structs for ACP's hand-written schema tests — we write our own `spec_conformance_test.go` against embedded schema and goldens).
- `sdkPackage` usage points verified by grep: `internal/emit/file.go:27` (const), `:89-90` and `:92` (`rootName` alias for unstable root — unused
  in data-only no-unstable mode), `:103` (`&goFile{pkg: sdkPackage, ...}`). Clean minimal change: add `Package string` field to `goFile`/render
  options (`Options.PackageName` defaulting to `"acp"` when empty so existing `emit` tests keep compiling), thread through `RenderWith(m, opts)`
  -> `renderFiles(m, builds, opts)` -> file builders set `f.pkg = opts.PackageName`. Keep `func Render(m *model.Model) ([]File, error)` calling
  `RenderWith(m, Options{PackageName: "acp"})` so upstream `emit` unit tests that call `Render` and expect `package acp` continue to pass unchanged!
  That preserves upstream test suite value — run copied upstream non-ACP unit tests (`model`/`load` tests mostly portable once ACP-specific
  fixture paths adjusted; record how many ported/pass in PLAN phase — target: model keyword/schema tests and loader strictness tests ported).

Also adjust loader (`LoadSingleSchema`): small function in adapted `internal/specgen/load` (~25 lines) that reads given file path, calls the
existing `parseSchema` (so duplicate-key, `$defs`-only, and strict keyword checks all stay), builds
`meta := &Meta{Version: 1, AgentMethods: map[string]string{}, ClientMethods: map[string]string{}}` and default provenance. In the scratch run no
provenance file existed in the input directory and `load.Committed` plus `model.Build` succeeded (`exit=0`), proving provenance input is optional.
Pass `model.Build(model.Input{Meta: meta, Schema: schema, Provenance: prov, Protocol: &model.Protocol{}})` — zero ACP protocol rules.

`output.Check` and `output.Write` behaviour to preserve:

- `main.go` already ran `model.Build` -> `emit.Render` -> `output.Check` (type-checks generated Go with `go/types` against the package in `outDir` —
  requires `errors.go` shim file to exist in `outDir` **before** running `go generate` so `ValidationError` and `validation` resolve! We verified
  that in scratch: `errors.go` was present in `/tmp/acpgen-probe/out` and `output.Check` type-checked against it successfully) -> `output.Write`
  (stages changed files and removes stale files only if first line matches `GeneratedHeader`).
- `output/check.go` imports `internal/emit` (verified `cmd/generate/internal/output/check.go` imports `go/importer` and `internal/emit` types
  `emit.File`/`emit.UnstableDir`). The header string is part of both file-write and stale-file-removal rules, so keep
  `GeneratedHeader = "Code generated by acp-go-generator; DO NOT EDIT."` exactly unchanged to avoid stale-file removal bugs, and record derivation in
  `PROVENANCE.json`."Code generated by acp-go-generator; DO NOT EDIT."` **or** change header string carefully: `file.go:22-25` comment says

- `//go:generate` directive in `internal/engine/spec/doc.go`:
  `//go:generate go run ../../specgen/cmd/specgen -schema provider-spec.schema.json -out . -pkg spec` (relative paths run in `doc.go`'s directory
  `internal/engine/spec` during `go generate ./internal/engine/spec`; flags `-schema`, `-out`, `-pkg` explicit, no auto-discovery walking up
  directories — `-schema` and `-out` required so generator can never default to repo root!).
- Runtime shim `internal/engine/spec/runtime_validate.go` (hand-written, `package spec`, ~80 lines including license comment noting structure from
  `acp-go-sdk2/errors.go` and `connection.go:305-308` Apache-2.0): `validation` struct (`abs func(string) bool`, `closed bool`), `ValidationRule`
  type and the 9 constants, `ValidationError` struct with exact fields `Type`, `Field`, `Value`, `Rule`, unexported `msg` and `Error()`/`Unwrap()`
  method. Because generated `Validate()` calls `v.validate(validation{abs: filepath.IsAbs, closed: true})`, `Validate()` always uses `closed: true`
  (closed enums enforced on required fields — good).
- **Method naming collision avoided:** generated types already have method `Validate() error`. Hand-written semantic checks method must be named
  **`ValidateSemantics() error`** (called by loader after `Validate()`), not `Validate()` — declaring a second `Validate()` in hand-written file
  would not compile (duplicate method declaration).

### 12.4 `ValidateSemantics()` — semantic rules beyond JSON Schema keywords

Since JSON Schema `pattern` and string `format` checks are not generated by this engine profile, `ValidateSemantics()` on root `*ProviderSpec`
recursively checks every nested struct and returns joined errors (`errors.Join` stdlib Go 1.20+ — nice idiomatic error aggregation naming all
bad fields at once rather than failing one spec edit at a time):

1. **Regex fields (`TokenSpec.Extract[].pattern` etc.):** non-empty -> `regexp.Compile` (Go RE2 guarantees linear-time matching — no catastrophic
   backtracking!) -> check pattern has at least 1 capture group when `group > 0` (`re.NumSubexp() >= group` — default group 1 must exist!) -> check
   pattern does not use unbounded catch-all `.*` inside a token capture (lint warning/error if `.*` or `.+` appears in capture group without
   char-class bounds — heuristic guard against runaway captures; our strict token charset patterns pass).
2. **Selectors (`Selector` fields and arrays):** compile each with `cascadia.Compile` -> must return no error. Check selector strings non-empty.
3. **Durations and numeric bounds:** all `*_ms` fields >0 where positive required (`time.Duration` multiplication overflow check: `ms <= 86400000*7`
   = 7 days max for any TTL — prevents `time.Duration(ms)*time.Millisecond` overflow on int64 near MaxInt64!). Multiplication overflow guard:
   convert after checking `ms > 0 && ms <= maxAllowedMS`.
4. **URLs and hosts:** `url.Parse` -> scheme must be `https` for provider endpoint specs (`http` allowed only on loopback in tests via explicit
   `allow_http_loopback` test option, never production provider JSON) and hostname non-empty and in endpoint/provider allowed host set. For
   `script_or_iframe_host_suffixes` challenge rules, each suffix must start with letter/digit and be valid DNS-ish label suffix (e.g. `cloudflare.com`,
   `challenges.cloudflare.com`) and matcher code compares exact host equality or `strings.HasSuffix(host, "."+suffix)` on lowercased hostname — never
   bare substring `strings.Contains(host, suffix)` which matches `cloudflare.com.evil.example`.
5. **Banned false-positive markers:** reject literal marker `"Please try again"` (case-insensitive bare text marker in `body_prefix_contains`) —
   compile-time spec test fails if anyone re-adds it. Reject unanchored greedy `vqd=([^&]+)` pattern in spec. Require `snippet_char_limit` within
   `[0, config.MaxSnippetLength]` (or allow smaller values like Web IQ `200` and disallow larger than global config cap).
6. **Policy and limit invariants:**
   - If `limits.published != null` and `published.rps > 0` (or `rate`/`per` fields — define concrete numeric `rate` and `per_ms` pair: `rate` >=1
     integer, `per_ms` >=100 integer, effective rps = `rate*1000/per_ms`), require `default` effective rps <= published effective rps and
     `default.max_concurrency <= published.max_concurrency` when published max_concurrency >0.
   - `default.max_concurrency >= 1` and `<= 128`; `rotation_policy.sticky_max_consecutive_blocks` in `1..10`; `max_persona_switches_per_call` in `0..2`;
     `limits.default.burst` in `1..64`; backoff `factor` in `[1.0, 10.0]` (float `factor` number type supported); `max_open_backoff_ms` >=
     `challenge_base_backoff_ms`.
   - `TokenSpec.single_use == true` requires `single_use` token not cached beyond current call — enforce `single_use` tokens never read from or
     written to `s2:token` (code check and unit test; TTL irrelevant because never stored).
   - Every endpoint `token_refs` name exists in provider `tokens[].id`; every `from_step` on `TokenSpec` names an existing `endpoints[].id` (or
     internal token-source endpoint entry — model token-source steps as regular non-tool EndpointSpec entries in `steps[]` or `endpoints` with
     `tool: ""` and `internal_step: true` so endpoint graph validation can refer to them; cleanest: include `steps[]` separate from `endpoints[]`
     for internal acquisition steps like `ddg_js_root` and `from_step` resolves against `steps` then `endpoints` by ID, or let `endpoints[]` have
     optional `internal_only: true` and exclude `internal_only` endpoints from result-tool candidates. Recommend `internal_only: true` flag on
     `EndpointSpec` — one struct list, clear pivot eligibility filter `!e.InternalOnly` for tool result endpoints!).
   - Cycle detection on token acquisition graph: token `vqd` depends on internal step `ddg_js_root`; if an endpoint's `from_step` required another
     token that requires the first token (dependency cycle `A -> B -> A`), detect via DFS topological check in `ValidateSemantics` and fail spec
     load — prevents infinite token-dependency recursion at runtime.
7. **Classifier rule shadowing linter (pairwise subsumption on `status_rules` and `challenge.rules`):**
   - For ordered rules `R1` before `R2` where `R1` is not marked `catch_all: true` or where `R2` does not declare explicit override: check if every
     response matching `R2`'s predicates necessarily also matches `R1`'s predicates (`status_in` subset or `R1` empty status set; `media_type_in`
     subset or `R1` empty; each header predicate in `R2` implied by a predicate in `R1` for simple `equals` on same header name — conservative:
     only flag when provably implied by exact-set/equals predicates; don't overclaim complex implication proofs). If `R2` is shadowed, `ValidateSemantics`
     fails naming `rule R2 unreachable after rule R1`. Fix ordering so specific rules (headers/`errorCode` conditions like `cf-mitigated` or
     `AuthContentFormatForbidden`) come **before** broad status rules (`status_in: [403]`).
   - Default global status rules run **after** provider `status_rules` overrides for matching status codes — specify merge order explicitly:
     provider `status_rules` (already validated for internal shadowing) -> global `status_rules` (default table §10.2). Within global table,
     body/challenge marker classification for 200/202/403 runs in defined sequence documented and golden-tested.

### 12.5 Migration to `go-schemagen` once in place (O7 second half)

What "go-schemagen is in place" means concretely (objective readiness criteria, not a date guess):

1. `github.com/maccavelli/go-schemagen` has a **tagged release** (or exact commit explicitly approved by MADR) with clean committed `model`, `load`,
   `emit`, `output` packages — not untracked files in a dirty local checkout — and CI green on that release.
2. Its `load` schema reader and `emit` output profile support either our canonical `$defs` schema file directly or via a thin documented `load`
   adapter, with keyword profile allowing all keywords we use (`minimum`, `maximum`, `minLength`, `minItems` 1, `enum`, `const`, `default`, `anyOf`/
   `oneOf`, `additionalProperties` schema maps) — our common-subset schema already avoids `pattern`/`maxLength` keywords so even current keyword map
   covers it.
3. Its emitted Go structs support `Validate() error` (its MADR rows specify `Validate` generated on types — verify generated method name and
   `ValidationError` shape in actual release README/MADR at migration time; if go-schemagen emits a different validation API, adapt only our 10-line
   `ValidateSpec` call wrapper, never generated code by hand).
4. Package name is parameterized (`spec`), generated header deterministic, and generator supports a check/dry-run mode (`go-schemagen` has
   `output/check.go` and `output/check_test.go` in the uncommitted checkout — check mode is an explicit design goal per
   `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` row N30).

Migration procedure (one dedicated MADR/PLAN pair, no runtime change):

1. Pin `github.com/maccavelli/go-schemagen` at exact version via `go get` / `go.mod` `tool` directive (Go 1.24+ `tool` directive in `go.mod` for
   build-time generator binary keeps it out of server runtime binary dependency graph — `go.mod` still records module per dependency rule with MADR
   naming `go-schemagen`; lockfile updated in same commit). Note `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` row O1b
   (`TestSchemagenUsesSharedBase`) already expects `go.mod` to require
   `github.com/maccavelli/go-schemagen` at exact version with no `replace` — migration aligns us with O1b.
2. Run **both** generators in a scratch/temp directory in a migration test (`go test` invoking old `internal/specgen` and new `go-schemagen` command
   on same `provider-spec.schema.json`):
   - Compare exported type names, field names, JSON struct tags (`reflect` on compiled packages or `go/parser` AST comparison — `go/parser` and
     `go/ast` stdlib can compare AST exported declarations directly without reflection tricks!). Assert every exported struct field has identical
     JSON tag and compatible Go type.
   - **Differential validation parity:** run both sets of generated validators (in two separate temp packages imported under aliases in a temp
     module, or generate both into testdata packages once at migration branch) over a corpus of >=100 valid and invalid spec JSON documents:
     all valid spec goldens and `duckduckgo.json`/`google.json`/`bing.json`/`openlibrary.json` embedded specs plus mutated variants (each numeric
     bound perturbed just below min and just above max, missing each required key, wrong enum value, bad type, null values, empty string violating
     `minLength`). Assert both accept/reject identically on every input (except documented intentional differences listed in MADR).
   - Run full engine unit test suite against specs regenerated by `go-schemagen` with golden parse/classification outputs unchanged byte-for-byte.
3. Update `//go:generate` directive to run pinned `go-schemagen` (`go run github.com/maccavelli/go-schemagen/<cmd-path>@<pinned-version>` or
   `go tool schemagen` via `tool` directive — `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` `:736` specified exact
   `go run ...@<pinned version> -in ...` form; follow whichever `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` adopts
   when its PLAN lands, keeping one form repo-wide).
4. **Delete `internal/specgen/` interim copy and its `PROVENANCE.json`/NOTICE after parity passes** in the same migration commit — no leftover
   duplicate generator in repo. Our hand-written `LoadProviderSpec` pre-pass (duplicate-key + strict keys + `ValidateSemantics`) and runtime
   validation shim (only keep parts still referenced by new generated code — if go-schemagen emits self-contained validation errors, delete the
   acp `validation` shim too) stay clean and minimal.
5. Coordinate with phase 5 of `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` (row X5): do not change tool `inputSchema`/`outputSchema`
   generation in this migration — leave
   `internal/util/schema.go` and MCP tool schema tests untouched until the future PLAN paired with
   `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` executes them. If `TestSchemagenUsesSharedBase` from
   `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` lands
   before this migration and forbids `internal/specgen`, sequence tool-schema phase after O7 interim specgen removal or amend that test's scope in
   the MADR to tool schemas only.

## 13. Goldens, heuristics, algorithms, and verification strategy

### 13.1 Corpus layout, redaction, and provenance

Layout for embedded spec engine fixtures (paths relative to repo root):

```text
internal/engine/spec/testdata/
  profiles/
    profiles_catalog.golden.json
  <provider>/
    endpoints/<endpoint_id>/<case_name>/
      meta.json                  # request method/headers/body template, response status/headers (redacted), provenance note, read_on
      body.html | body.json | body.xml | body.svg   # response body or minimal synthetic body
      classify.golden.json       # expected class, challenge type, rule_id, status decision fields
      decision.golden.json       # expected action sequence types and backoff fields (no volatile exact jitter numbers unless fake clock/RNG)
      parse.golden.json          # expected []models.SearchResult for non-challenge OK cases
    status/<case_name>.json      # table of response inputs -> StatusDecision goldens
    tokens/<case_name>/          # VQD/CSRF extraction inputs and expected token value (synthetic fixture token like 4-FIXTURE-0001)
    limits/<case_name>.json      # rate-limit header scenarios -> limiter/backoff expectations
  state/
    cookie_conformance_vectors.json
    buntdb_ttl_and_invalidation.json
    lane_transition_sequences.json
```

Fixture recording and licensing rules:

- **Redact all live tokens and cookie values.** Our own research download caught a real VQD token in a `d.js` preload URL and inline script —
  real DDG VQDs look like `4-` followed by long digit strings (20+ digits) and dot/underscore segments. Add a stdlib test
  `TestGoldensContainNoLiveSecrets` that scans every file under `testdata/` for:
  - regex `4-[0-9]{15,}` or `vqd=[A-Za-z0-9._-]{30,}` matching non-allowlisted fixture placeholders (allowlist exact strings like `4-FIXTURE-0001`
    which don't match long digit run anyway),
  - non-empty `g-recaptcha-response`/`h-captcha-response`/`cf-turnstile-response` values not starting with `FIXTURE_`,
  - `cf_clearance=` or `_abck=` or `_px3=` followed by long non-fixture value (>20 chars not `FIXTURE`),
  - `Set-Cookie` header strings with real-looking session tokens (require `Set-Cookie` values in `meta.json` to be `FIXTURE_*`),
  - `x-apikey` or `Authorization` headers with non-redacted values (must be `"REDACTED"` placeholder in goldens — runtime test supplies fake key).
  Fail CI with file and line number, never printing the suspected secret value itself.
- **Terms-aware fixtures:** minimal synthetic HTML/JSON hand-authored from structural selectors (we write our own tiny HTML strings like
  `<div class="anomaly-modal"><form id="challenge-form">...</form></div>` — a few lines of markup, zero copyrighted bulk HTML copied, zero live
  cookies/tokens). For public specs where storage is allowed (Open Library JSON schema) hand-author representative JSON records. For Web IQ use
  official documented field names (`webResults` etc.) with synthetic placeholder URLs like `https://example.com/article-1` and synthetic passage
  text — never real Web IQ output stored in BuntDB or repo.
- OpenSERP has MIT testdata HTML fixtures (`duckduckgo/testdata/search_results.html`, `google/testdata/search_captcha.html`, `bing` fixtures etc.):
  prefer writing minimal synthetic equivalents so selectors are pinned by us; if reusing a small MIT-licensed fixture or snippet, include its MIT
  copyright notice in `internal/engine/spec/testdata/NOTICE` and note provenance in `meta.json` — MADR lists this choice.

### 13.2 Required golden and table test coverage (no gaps)

| Area | Required cases (each backed by golden/table test) |
| :--- | :--- |
| VQD extraction | `<input name="vqd" value="4-abc">` and `<input value="4-abc" name="vqd">`; `link#deep_preload_link` `d.js` URL with percent-encoded `vqd` value (verify `url.Query().Get` decodes `%` escapes once); inline `vqd="4-123.abc-_"` containing dot/hyphen/underscore; inline `let x=vqd=foo.bar; ...` with **no `&` in remaining 2 MiB body** -> must fail cleanly in <50ms and allocate bounded memory (proves old `vqd=([^&]+)` catastrophic capture removed); token >512 chars rejected; token containing `<script>` or quote rejected by charset check; empty value rejected; fallback order uses DOM input first when present even if stale script value also in body. |
| DDG HTML and layouts | `html.duckduckgo.com` classic `.web-result` fixture with relative ad `/y.js?...` dropped and absolute `https://duckduckgo.com/y.js?...` dropped; DDG `/l/?uddg=https%3A%2F%2Fexample.com%2Fa%3Fx%3D1` unwrapped to `https://example.com/a?x=1` before dedupe (two different `uddg` wrappers around same target dedupe to 1 result); modern JS SERP `article[data-testid='result']` vs ad `article[data-testid='ad']` markers excluded; legitimate no-results page (`data-testid='no-results'`) -> empty slice nil error and `ConsecFails` unchanged; JS shell HTML with `vqd` and zero `.web-result` and no `no-results` indicator -> `format_drift`/token-source-only classification, **not** "zero search results"; 202 anomaly modal -> `challenge` and Playwright **not** invoked (no seam exists after O5) and cached VQD deleted. |
| CSRF & form semantics | Form with `method` omitted defaults to `GET`; `method="post"` case-insensitive; `action` relative resolved with `<base href>` vs document URL; unchecked checkbox omitted, checked checkbox without value sends `on`, two same-name checkboxes preserve values; disabled input omitted; submit button A chosen includes only A's name/value and not button B; `type=hidden` with inline `display:none` **included** (CSRF hidden), `type=text` decoy with inline `display:none` skipped as honeypot; form `action="https://evil.example/collect"` rejected by same-origin/allowlist check (zero HTTP call made to evil host — test fake doer call count == 0). |
| Meta refresh & HTTP Refresh header | `<meta http-equiv="refresh" content="0;URL=/html?q=test">` -> GET target with origin Referer; quoted `url='...'` and spaces around `=` handled; `Refresh` HTTP header `5; url=https://example.test/.within.website/x/cmd/anubis/api/pass-challenge?...` parsed; delay `999` exceeds call budget -> stores `ready_at` in BuntDB and returns `retry_after` without sleeping or fetching early; cycle A->B->A stops at seen-set with `refresh_loop_detected`; meta tag after 1 MiB of filler in body not read past `preview_limit` cap (bounded read test). |
| Anubis PoW and metarefresh | Known test vectors `(challenge, difficulty, nonce, hexDigest)` verified against `sha256.Sum256([]byte(challenge+strconv.Itoa(nonce)))` independent oracle in test: difficulty `1`, `2`, `3` (odd nibble check), `4`; solver finds same hash property (prefix zeros count) and submits `nonce` decimal string parseable by `strconv.Atoi` and lowercase hex `response` equal to computed digest, `elapsedTime` non-negative integer string; `difficulty=8` rejected before hashing (assert hash counter function call count == 0 via injected counter or atomic count == 0); timeout case returns within ctx deadline; metarefresh minimum-wait logic never requests pass-challenge before `IssuedAt + difficulty*800ms` (fake clock set just before `wantTime` -> engine refuses early fetch or sleeps until `wantTime` with fake timer, fake clock advanced to `wantTime` -> exact 1 request). |
| SVG / arithmetic captcha | `<svg><text>12 + 7 = ?</text></svg>` -> 19; `<text><tspan>3 </tspan><tspan>* 5</tspan></text>` -> 15; word numbers `"seven plus five"` -> 12 (if word map enabled in spec); malformed expression `"12 + (3"`, huge depth `((((...` depth 100 -> parser returns error without stack overflow or panic; division by zero returns false; fuzz test `FuzzArithmeticNeverPanics` on random strings. Non-text PNG `<img>` fixture classified `captcha_image_ocr_unsupported` (no OCR attempt, no external solver call). |
| `goja` sandbox (if MADR adds `goja`) | Infinite loop `for(;;){}` interrupted within 250ms budget and returns `js_sandbox_timeout` error (no hang); infinite recursion blows `SetMaxCallStackSize(64)` returning error; `os`/`require`/`process` identifiers throw reference error (prove no host IO globals bound); JS exception and Go panic in registered `sha256Hex` wrapper recovered safely; next run on fresh runtime after previous interrupt succeeds cleanly; source string >128 KiB cap rejected before `Compile`. |
| Classifier per vendor | `cf-mitigated: challenge` + `text/html` -> Cloudflare challenge regardless of body shape; prose `<p>Please try again</p>` and `<code>.cf-turnstile</code>` without widget element -> **not** classified as challenge; `.cf-turnstile[data-sitekey]` on normal page -> `embedded_widget_observed` distinct from blocking interstitial; script `src="https://evil.example/challenges.cloudflare.com/x.js"` does **not** match `challenges.cloudflare.com` host-suffix rule (URL-host parser boundary test); Google final URL `https://www.google.com/sorry/index?...` after redirect classified challenge even if body lacks markers; Google `noscript` `/httpservice/retry/enablejs` soft block -> `soft_block`; Google `form[action*='/sorry/']`; hCaptcha `.h-captcha[data-sitekey]` + `h-captcha-response`; DataDome iframe host `geo.captcha-delivery.com` (exact host or `.captcha-delivery.com` suffix); PerimeterX cookie names observed (cookie header on response parsed names only); Kasada `x-kpsdk-ct` header present with `429` -> status 429 rate limit precedence per rule order golden! (Decide precedence explicitly: HTTP 429 with vendor `x-kpsdk` headers — rule `status_in: [429]` early vs Kasada challenge rule — if `Retry-After` on 429 Kasada wants backoff anyway so `rate_limited`/`challenge` both lead to backoff, pin expected single class in spec golden so no ambiguity.) |
| Status decisions and headers | 404 on `i.js` (JSON endpoint) -> check status rule precedence (endpoint not found -> pivot vs media type mismatch; pin exact expected order in goldens); 405 with `Allow: GET` -> picks declared GET variant; 406 -> alternate Accept variant; 410 -> long cooldown 24h + pivot; 415 Web IQ wrong content-type -> fixed `application/json` once; 431 -> optional cookie pruning once; 421 -> fresh connection retry once; 428 -> CSRF refresh once; 429 with `Retry-After: 120` -> `backoff.until_ms == now+120000` stored in BuntDB and zero immediate network retries, next call at `now+119s` gets 0 network calls and returns `backing_off` with `retry_after`, call at `now+121s` allowed as single half-open/real probe; `Retry-After` HTTP-date (`now.Add(90s).UTC().Format(http.TimeFormat)`) -> exact `until`; 429 RFC check: `s2:cache` has **zero** entries after 429 even when body is HTML; `505` -> `s2:originmeta` transport pin `http1` with 24h TTL stored, retry once via H1-pinned transport fake doer asserted used `http1` transport, next call in window uses H1 transport directly with zero re-pin needed. |
| Non-standard provider-scoped codes | Web IQ `202` with `liveCrawl` pending body -> `pending_async` (NOT challenge, NOT breaker failure) and follows `retryAfter` timestamp once if within budget; DDG `202` + anomaly -> `challenge` and breaker open; Web IQ `520` JSON `ContentProcessingFailed` (`UserError`) vs Cloudflare `520` HTML -> different decisions (Web IQ no origin retry, CF edge backoff); Web IQ `403` `AuthContentFormatForbidden` -> passage fix + 1 retry vs plain `403` permission (`UserError`) -> zero retry; Web IQ `429` `TooManyOnDemandCrawls` with JSON `retryAfter: "2026-12-27T01:00:00Z"` -> timestamp parsed to epoch; Web IQ `500` `AuthUserThrottled`? (docs list `AuthUserThrottled` in duration codes — synthetic test uses `AuthUserThrottled` with `retryAfter: "60s"` -> `time.ParseDuration` -> `now+60s`); invalid `retryAfter: "banana"` -> falls back to local jitter backoff and logs `retry_after_parse_failed` reason without failing call parser. |
| Per-call budget (O8 friendly) | Mock RoundTripper always returns 500 or 429 or challenge HTML with body errors; run search with default budget -> count total requests through mock `RoundTripper` <= `MaxRequestsTotal` (6 default) and `MaxPersonaSwitches` <=1, `MaxEndpointPivots` <=2, `MaxTokenRefreshes` <=1 — asserts no nested helper multiplies retries regardless of inner retry flags. Test caller cancellation mid-backoff -> immediate `context.Canceled` return (<50ms) and breaker `consecutive_fails` **not** incremented. |
| Profiles and lanes (O4) | `ValidateProfiles` rejects UA major 131 with `Sec-CH-UA` Chrome 132 brand version, Firefox UA with Chromium `sec_ch_brands`, Brave profile with `Brave/131` in desktop UA, `Thorium/128` UA string (test asserts our generator never emits `Thorium/`), platform `Windows` with Linux UA, `mobile: true` without `Mobile` UA token. Shuffle bag: drawing N bag slots never repeats until N exhausted, concurrent 20 goroutines drawing from same bag via `db.Update` produce no duplicate slot assignments in same cycle (race-safe under `-race`). Adaptive transitions golden sequences (`lane_transition_sequences.json`): sticky block 1 -> stays/switches sticky lane once; consecutive sticky blocks across 2 fresh lanes -> `per_search_trial` (unless `egress_suspected` flag set -> no per-search trial and provider backoff instead); per-search 3 consecutive clean successes -> returns to `sticky_normal` with fresh sticky lane; repeated oscillation scenario -> `strategy_cooldown_until` prevents second trial within 30m; each mode transition and profile rotation updates session records in BuntDB with refreshed 24h TTL and survives simulated `Store` close+reopen (session state recovered within TTL, non-session cookies policy respected). |
| Endpoint rank & pivot (O6) | High EWMA success/low latency endpoint ranked above failing endpoint; endpoint in `cooldown` never selected even with highest score; page 2 request never picks endpoint where `s2:endpoint_cap` says `page_gt_1` unsupported for that locale; endpoint pivot from `html_sub` to `lite_sub` uses **Lite parser selectors** from `lite_sub` spec (not `.web-result` HTML parser); `<link#deep_preload_link>` discovery updates `flowurl` non-secret params in BuntDB without storing raw `vqd` in flow URL record; `Accept-CH` header stored in `originmeta` for origin. |
| Cookie jar v2 (and fuzz oracle) | All 8 defects from §3.3 covered by goldens (including positive `Max-Age=30` without `Expires` expiring in 30s and `Max-Age` taking precedence over a later `Expires` date) plus stdlib `cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})` differential fuzz test comparing cookie sets and order (path length desc, creation order asc) on random Set-Cookie sequences and request URLs (setting test `Max-Age`/`Expires` under 24h so oracle and cap agree). `Max-Age=0` header deletion test asserts stdlib sets `MaxAge < 0` and deletion removes only the matching `(domain, path, name)` entry. Session cookie startup purge test: close store, reopen new store -> prior boot `s2:cookie:s:*` entries deleted and `Shrink` run, persistent cookie remains. |

### 13.3 Native fuzzing, property tests, and plant tests (mutations that must fail tests)

Go stdlib `testing` native fuzzing (`go test -fuzz=...` in dedicated CI fuzz step with bounded `-fuzztime`, plus corpus seeds run normally in
`go test ./...` with zero network):

- `FuzzCookieJarAgainstStdlib`: seed corpus from RFC 6265 examples (`Domain=.example.com`, `Domain=example.com`, `Path=/foo`, no Path on `/foo/bar`,
  `Max-Age=0`, `Max-Age=-5`, `Secure`, `Expires` past, public suffix `Domain=co.uk`). Property: for URLs probed after each step, `BuntDBJarV2.Cookies`
  equals stdlib jar's cookies as sets `(name, value, domain, path)` (order also checked for non-tie paths). Temp DB per fuzz run (close before
  `t.TempDir` cleanup per `0011-MADR-close-the-buntdb-lock-before-tempdir-cleanup.md`), bounded operations per input <= 50 so fuzz runs fast. In-memory variant or `:memory:` BuntDB
  (`buntdb.Open(":memory:")`) avoids filesystem I/O per fuzz iteration — expose constructor `newJarForDB(db *buntdb.DB)` so fuzz uses `:memory:`
  BuntDB (same BuntDB code paths without disk churn).
- `FuzzChallengeClassifierAndTokenExtractor`: arbitrary bytes + random headers + random status -> must never panic, output `ChallengeAssessment`
  JSON must unmarshal cleanly, evidence strings each <= 120 chars, classifier deterministic (`Classify(x) == Classify(x)` struct deep equal),
  extracted VQD if non-empty always matches `^[A-Za-z0-9._-]{4,512}$`. Body input truncated internally at `body_limit_bytes` so fuzz memory bounded.
- `FuzzURLUnwrap`: random `uddg`, `u`, `/ck/a` base64 strings -> never panic; every unwrapped output is either `""` (or original per policy) or
  parses with `url.Parse` to scheme `http`/`https` with non-empty host — **never** returns `javascript:`, `data:`, `file:`, `ftp:` URLs.
- `FuzzArithmeticEvaluator`: random unicode strings -> never panic, runtime per input bounded (fuzzer enforces timeout per input via Go fuzz
  framework timeout too), never allocates unbounded memory.
- **Plant tests (mutation checks proving tests actually catch regressions — `0023-REPORT-self-contained-provider-engine.md` recommended plants and `go-schemagen` has `testdata/plants.json` culture):**
  In tests run logic against deliberately mutated spec/config copies (in-memory, no repo writes):
  1. Set `limits.default` above `limits.published` in spec copy -> `ValidateSemantics` must fail.
  2. Add `default` field to `required` list -> `LoadSingleSchema`/schema linter must fail.
  3. Add unknown field `max_diffculty_hex` to a valid `duckduckgo.json` spec JSON -> strict pre-pass must fail (plant proves `additionalProperties:false`
     enforcement actually works!).
  4. Inject duplicate JSON key in spec bytes -> duplicate detector must fail.
  5. Reorder classifier rules putting broad `status_in:[403]` before `cf-mitigated` header rule -> shadow linter must flag.
  6. Break `Retry-After` parser to ignore HTTP-date -> golden test `Retry-After HTTP-date` fails.
  7. Break cookie default-path helper to return `/` -> differential fuzz/oracle golden fails.
  8. Re-add `playwright-go` import to a dummy test? Never add unused import to repo — write CI gate script/test that runs `go list -deps -f '{{.ImportPath}}'`
     on `./cmd/mcp-server-duckduckgo` and fails if output contains `playwright` or `go-rod` — and plant-test the gate's matcher function against fake
     import list containing `github.com/go-rod/rod` (tests matcher logic without touching build).
  9. Inject synthetic long-digit token `4-000000000000000000000001` into a temp copy of testdata -> redaction linter catches it
     (use a synthetic long-digit number that isn't a real token, e.g. `4-00000000000000000001` — redaction regex catches long digit pattern).

### 13.4 Wire-level tests and concurrency/race tests

- **HTTP/1.1 raw wire test:** stdlib `net.Listen("tcp", "127.0.0.1:0")` server in test reads request bytes until CRLF-CRLF (`\r\n\r\n` in escaped string form) and returns canned
  `HTTP/1.1 200 OK` response. Assert actual wire header casing/order/omissions: no `Connection` header sent by Go keep-alive transport, `Accept-Encoding: gzip`
  added automatically by transport when unset and `Content-Encoding: gzip` transparently decompressed on read, custom `User-Agent` appears exactly
  once, cookies sent sorted longest path first in single `Cookie` header on HTTP/1.1.

- **HTTP/2 and concurrency transport tests:** `httptest.NewUnstartedServer` with `EnableHTTP2 = true`, `StartTLS()` (localhost TLS test cert generated
  by `httptest` stdlib) — verify `ForceAttemptHTTP2` / `Protocols` works, `MaxConnsPerHost` caps simultaneous active handler count (server handler
  increments atomic counter, sleeps 50ms on barrier channel, decrements; launch 20 concurrent client calls with `MaxConnsPerHost = 2` and assert max
  observed concurrent handler counter <= 2; note HTTP/2 multiplexing vs connections: `MaxConnsPerHost` caps TCP connections not concurrent HTTP/2
  streams! Important accuracy note — on HTTP/2, `MaxConnsPerHost` limits connections while a single H2 connection can carry multiple streams;
  true in-flight request concurrency cap must be enforced by our `limiter` semaphore (`active < target` gate), not `MaxConnsPerHost` alone!
  Test both: limiter semaphore caps concurrent handlers at 1 for DDG default over H2 multiplexing, and transport connection count never explodes.
  Also set `MaxConcurrentStreams`? That's server-advertised SETTINGS from remote server — Go http2 client obeys server's max concurrent streams
  automatically. Our limiter gate is the authoritative request concurrency control — state that clearly in architecture).
- **Redirect semantics test:** local `httptest` server route `/start` returns `302 Location: /end`; POST to `/start` arrives at `/end` as **GET**
  (pin stdlib behaviour so spec canonical trailing-slash URL rule is enforced by test), `/perm307` returns `307` preserving POST body and form fields
  via `GetBody`. Cross-origin redirect to second `httptest` server (different host or port — Go `shouldCopyHeaderOnRedirect` checks host, same IP
  different port counts as different domain/port in Go's check) verifies `Authorization` header not forwarded and cookie jar domain rules applied.
- **SSRF redirect/Dial guard test:** custom `DialContext` wrapper resolves IP and rejects loopback/RFC1918/link-local (`169.254.169.254`) when guard
  enabled: local test server only reachable when `allow_private_dial` explicitly enabled in test config — prove default guard blocks `127.0.0.1`
  target and `302` redirect from public-mapped fake dial to `169.254.169.254`. (Note tests run loopback servers so guard unit tests call resolver/
  predicate functions directly with synthetic IPs `127.0.0.1`, `10.0.0.5`, `192.168.1.1`, `172.16.0.1`, `169.254.169.254`, `::1`, `fc00::1`,
  `fe80::1`, `0.0.0.0` and public `93.184.216.34` example IP — pure table test, zero external network.)
- **Race tests:** `go test -race` (and `-count=50` per fleet rule in MADR/PLAN completion criteria) on concurrent `singleflight` token fills,
  profile bag draws, `Acquire`/`Release` dynamic concurrency gate with `SetTarget` shrinking/growing while goroutines hold permits, breaker
  half-open admission (assert at most 1 probe admitted concurrently in half-open: launch 50 goroutines, atomic count of `Do` calls inside fake
  probe doer never exceeds 1 while others receive `backing_off`), `Store.Close` concurrent with in-flight metrics checkpoint (no send-on-closed,
  no use-after-close panic).
- **Generator determinism and drift gate:** run `go generate ./internal/engine/spec` twice in scratch copies -> byte-identical generated files
  (map iteration sorted in emitter — acp emitter already sorts map keys in many places and uses deterministic file layout; verify byte-identical
  via test comparing two runs into two `t.TempDir` dirs); `go run ./internal/specgen/cmd/specgen -check ...` exits 0 when committed generated files
  match and non-zero when a scratch copy has a one-character edit (implements `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` N30-style
  drift protection for provider specs without
  coupling to the tool schema gate in `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`).
- **CI static checks:** `CGO_ENABLED=0 go build ./cmd/mcp-server-duckduckgo` succeeds and binary runs `identity` and `serve --help` (`0024-REPORT-engagement-engine.md` recommended
  clean-host proof — adapt to offline build environment for `identity`/`serve --help`); `go list -deps` assertion no `playwright-go`, no `go-rod`;
- `make pre-add-check` before staging Go files (AGENTS rule) and `make check-records` + `make markdownlint` before any commit (when commit authorized).

## 14. Performance and standards adherence (L1, `net/http`)

### 14.1 Transport and HTTP tuning

Current baseline (`internal/engine/client.go:55-80`, `fetch.go`, `web.go`):

- `ForceAttemptHTTP2: true` plus `http2.ConfigureTransport` from `golang.org/x/net/http2` (`client.go:60-70`); `MaxIdleConns 100`,
  `MaxIdleConnsPerHost 20`, `IdleConnTimeout 90s`, `TLSHandshakeTimeout 10s`, `ExpectContinueTimeout 1s`; no `MaxConnsPerHost` (unlimited
  connections), no `ResponseHeaderTimeout`.
- All providers share one `http.Transport` and one `http.Client` (one global cookie jar). `config.DefaultTimeout` 15s client timeout; runner
  also wraps 15s (`runner.go:119`); `getVQD` sets 15s per attempt inside caller (`client.go:132`); `FetchContent` hardcodes 15s (`fetch.go:85`).

Recommended stdlib configuration (per profile/transport pool — one shared pool per transport kind, **never** a new `http.Transport` per request):

- Go 1.27.5 `http.Transport` supports `Protocols *http.Protocols` (`transport.go:311-319` — construct `p := new(http.Protocols)` then call `p.SetHTTP1(true)` and
  `p.SetHTTP2(true)`), which `transport.go:258` notes is the simpler modern way to enable HTTP/2. Set `Protocols` and drop the redundant
  `golang.org/x/net/http2.ConfigureTransport` call (`x/net` itself remains needed for `x/net/html`, `charset`, `publicsuffix`). Keep
  `ForceAttemptHTTP2: true` compatibility behaviour documented by `transport.go:476-498` (default with nil `Protocols` and nil `TLSClientConfig`
  enables H2; explicit `Protocols` makes it deterministic when custom `DialContext` is used).
- Separate **prebuilt** HTTP/1.1-only `Transport` pool (`Protocols` only HTTP1) for the O8 `505` transport pin — never mutate `Protocols` on a
  shared `Transport` while requests are running (`Transport` config fields must not be mutated after first use per stdlib contract).
- Add `ResponseHeaderTimeout` (e.g. 10s default — guards stalled servers that accept connection but never send headers, independent of body
  streaming time) and `ExpectContinueTimeout` 1s; `TLSHandshakeTimeout` 10s; `IdleConnTimeout` 90s; `MaxIdleConns` 100; `MaxIdleConnsPerHost` =
  `min(max_conns_per_host_cap, 20)`; `MaxConnsPerHost` set per provider pool to a bounded ceiling (e.g. 20–50 on keyed APIs, small on HTML scrape
  pools — note `MaxConnsPerHost` caps connections while HTTP/2 multiplexes streams, so **limiter semaphore gate remains authoritative in-flight
  request cap** as noted in §13.4).
- Timeouts belong in **one** outer `context.WithTimeout` per tool call from caller context (don't stack `client.Timeout` 15s + runner 15s + VQD
  15s per attempt ×3 creating up to 45s+ nested budgets). Keep caller deadline authoritative and compute sub-step budgets from remaining
  deadline; `http.Client.Timeout` can be 0 when all requests carry explicit ctx deadline (or keep small margin consistent so both never fight —
  recommend setting ctx deadlines on every step and `Client.Timeout = 0` so error is clean `context.DeadlineExceeded` attributable to step via
  our own error wrapper `step_timeout:<step_id>`). Standardise so logs know which step timed out.
- `CheckRedirect`: set explicit policy on per-provider `http.Client` values (share one `Transport` for connection pooling — one `http.Transport`
  shared by many `http.Client` structs with different `Jar`/`CheckRedirect` is standard Go idiom). `CheckRedirect` enforces:
  max redirects (spec `max_redirects` default 5), SSRF private-IP policy check on destination host (plus `DialContext` IP guard against DNS
  rebinding after check), never forwards `Authorization` header cross-origin (default Go behaviour preserves for subdomains — our wrapper can
  tighten further for `fetch_url` so auth never forwarded at all on `fetch_url`), records redirect chain metadata (status, from host -> to host
  path, without query tokens) for BuntDB `canonical_origin`/`canonical_path` learning.
- `DialContext` custom wrapper for SSRF guard: resolve host via `net.Resolver`, check all candidate IPs against private/loopback/link-local/
  unspecified/multicast ranges (`netip.Addr.IsPrivate()`, `IsLoopback()`, `IsLinkLocalUnicast()`, `IsLinkLocalMulticast()`, `IsMulticast()`,
  `IsUnspecified()` — Go stdlib `net/netip` typed address predicates, no CIDR list typos needed!) unless `(host, ip)` matches operator allowlist
  (self-hosted SearXNG URL or loopback opt-in). Then dial the **resolved IP** directly with original `ServerName` TLS SNI set by transport
  (dialing IP avoids DNS TOCTOU rebinding between validation and connection — pure stdlib `net.Dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), port))`
  with transport TLS `ServerName` from URL host preserved via `tls.Config` on `Transport` — if setting custom `DialContext` with `tls.Config`
  verify `ForceAttemptHTTP2` still works: `transport.go:476-498` shows custom `DialContext` affects `ForceAttemptHTTP2` default only when
  `TLSClientConfig` non-nil conditions; explicit `Protocols.SetHTTP2(true)` avoids that gotcha).

### 14.2 Hot-path CPU, allocation, and BuntDB efficiency

- **Hoist compilation:** compile all `regexp` (`regexp.Compile`), `cascadia` matchers, and precomputed header maps once in `LoadSpec` (before
  validation returns) and store in compiled sidecar struct `CompiledSpec` next to pure data `ProviderSpec` — generated structs stay clean
  serialisable data, compiled Go matchers live in runtime wrapper
  `type CompiledProvider struct { Spec *spec.ProviderSpec; regexps map[string]*regexp.Regexp; matchers map[string]cascadia.Matcher }`. Fixes today's per-call
  `regexp.MustCompile` at `fetch.go:325` (`spaceRe := regexp.MustCompile(...)` inside function) and avoids repeated per-parse matcher compilation.
- **Classification without full-body string copies:** run deterministic header/status checks first (zero body allocation). Only if body
  inspection needed, read bounded `preview_limit` (e.g. 256 KiB) for initial marker/tokenizer pass (`bytes.Contains` on `[]byte` directly, no
  `string(body)` conversion — today's `captcha.go:36,48,58` convert full multi-MiB slice to string). If page passes quick checks and HTML result
  parsing is required, read rest up to `body_limit_bytes` (use buffered `io.Reader` with `io.MultiReader` or single `io.ReadAll` once — today's
  `fetch.go:132` reads 32 KiB preview and then `MultiReader` reconstructs which is fine and avoids re-download, keep pattern but enlarge preview
  for form selectors or parse DOM once on bounded full HTML). Parse HTML into goquery document **once** and pass it to both challenge DOM checks
  and result extraction (today classification uses string scan then `web.go:91` builds DOM).
- **Charset decoding for non-UTF-8 HTML:** use `golang.org/x/net/html/charset.NewReaderLabel(label, reader)` from the `x/net` module (`golang.org/x/net`
  is already direct at `go.mod:17`). That package internally imports `golang.org/x/text` and keeps `x/text` an indirect `go.mod` line — code in this
  repo does **not** import `golang.org/x/text` packages directly, so no direct-module promotion happens (`AGENTS.md` requires MADR naming any module
  added or promoted to direct import). Parse charset with `mime.ParseMediaType(resp.Header.Get("Content-Type"))` and wrap the reader only when charset
  is non-empty and not `utf-8` or `utf8` (case-insensitive).
- **Streaming JSON early stop with keep-alive drain:** for `{ "results": [...] }` endpoints use
  `json.NewDecoder` + `Token()` loop to stop decoding items after `max_results` and drain remaining body within remaining body-limit bytes
  (`io.Copy(io.Discard, ...)` bounded) before `Close()` so HTTP keep-alive connection can be reused for next search. Measure against full-struct
  decode in benchmark (`BenchmarkParseDDGImageResults` on 1 KiB and 256 KiB JSON with `max_results=5` vs 50) — don't assert speedup numbers
  without benchmark output (`0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` and `AGENTS.md` evidence discipline).
- **Result cache and singleflight hit rates:** cache lookup is a single `tx.Get` (`buntdb.View`) on exact key O(log n) — hot path no network when
  cached. In-flight coalescing via `singleflight.Group` (existing `x/sync/singleflight` direct dep) on full search scope key prevents duplicate
  network calls for concurrent identical tool calls. Ensure `singleflight` key does **not** use raw unbounded strings directly in memory maps
  without expiry? `singleflight` keys exist only during in-flight call and are deleted when `Do` completes (`golang.org/x/sync/singleflight`
  deletes key on completion — standard library module behaviour), so unbounded URL query keys don't leak memory. Use short hash key anyway for
  cleaner internal traces.
- **BuntDB value sizing and scans:** exact `tx.Get` for all hot lookups. Avoid per-request multi-prefix scans like today's `BuntDBJar.Cookies`
  doing `3 + 2*(labels-2)` `AscendKeys(prefix+"*")` calls (`cookies.go:214-234`) — BuntDB `AscendGreaterOrEqual(index, pivot, iterator)`
  (`buntdb` README listed `AscendGreaterOrEqual` at line 146) iterates a B-tree range from exact pivot `prefix` until key no longer has `strings.HasPrefix(key, prefix)` and
  returns false to stop — avoids wildcard parsing per key and can stop at range end cleanly. Even simpler for cookie jar: maintain small in-memory per-jar cookie map
  (`map[jarKey]*cookieEntry` guarded by mutex) mirroring BuntDB writes (BuntDB remains persistence source loaded at jar creation) so `http.Client` per-request `Cookies(u)`
  call is pure in-memory slice filtering — zero BuntDB transaction on every outgoing HTTP request! Sync jar from BuntDB only on startup/lane creation, keep in-memory map
  authoritative in process (only this process writes a given lane jar). Document single-process ownership assumption — fits existing single-process `run.lock` model.
- **Benchmarks required in future PLAN (baseline first):** add Go benchmarks (`testing.B`, `b.ReportAllocs()`, `b.SetBytes`) run in scratch copies
  before and after, never claim unmeasured gains:
  - `BenchmarkClassifyChallenge` (normal 1 MiB HTML non-challenge -> fast negative path; anomaly page -> positive path).
  - `BenchmarkVQDExtract` (realistic synthetic HTML variants and 1 MiB negative body -> all bounded).
  - `BenchmarkEndpointRankAndLanePick` (pure in-memory vs BuntDB snapshot path with `-benchtime` fixed iterations).
  - `BenchmarkBuntDBJarCookies` (in-memory mirror design target: zero BuntDB tx per request; report allocs/op).
  - `BenchmarkStatusClassify` (table of 50 statuses/headers bodies).
  Record numbers in the PLAN execution notes when measured — this report asserts no unrun benchmark numbers.

### 14.3 Standards checklist and exact Go/std compliance mapping

| Standard | Requirement we implement | Where in design |
| :--- | :--- | :--- |
| RFC 9110 HTTP Semantics | `User-Agent` grammar §10.1.5; `Accept` content negotiation §12; `Allow` header honoured on 405; `Retry-After` §10.2.3 (`HTTP-date` / `delay-seconds` via `http.ParseTime` + int parser); 421 retry permission (§15.5.20); 503 `Retry-After` (§15.6.4); redirect method rules (301/302/303 POST->GET note); `ETag`/`If-None-Match` and `Last-Modified`/`If-Modified-Since` preconditions for conditional GET caching (§13); `Origin` on POST not GET; Referrer-Policy semantics | `headers`, `unwrap`/`refresh`, `status.go`, `backoff.go`, `doer.go`, `condcache` |
| RFC 6585 §4 (429) | 429 status standard and **MUST NOT be stored by a cache** — enforced by only caching class `ok` from non-429 responses and explicit test | `engine.go`, `s2:cache` writer |
| RFC 9111 HTTP Caching | Respect `Cache-Control: no-store`/`private` and `max-age` on `fetch_url` conditional cache and transient-storage provider restrictions (`result_storage` memory-only); never cache authenticated responses or when `Cache-Control: no-store` | `cache` policy gate |
| RFC 6265 / RFC 6265bis draft cookie rules | `(name, domain, path)` uniqueness (`jar.go` parity), `default-path` §5.1.4, domain-match §5.1.3, public suffix rejection, `Path` boundary match §5.1.4, `Secure` scheme rule, `Max-Age` precedence and deletion semantics, session-cookie lifetime semantics, §5.4 sort order (longest path, earliest creation). SameSite stored faithfully with documented jar-interface enforcement limitation | `cookies.go` v2 + stdlib differential fuzz |
| RFC 9309 Robots Exclusion Protocol | Product token matching case-insensitive (§2.2.1), longest match with allow winning ties (§2.2.2), redirects up to 5 (§2.3.1.2), 4xx = no rules available -> allow (§2.3.1.3), 5xx/network = temporary disallow-all assumption for crawlers (§2.3.1.4) **when** `robots_policy == respect`, cache <= 24h (§2.4), parse >=500 KiB (§2.5) | `robots` matcher + `s2:robots` 24h Fixed TTL; `policy.robots_policy` explicit |
| IETF RateLimit draft + Brave vendor headers | Separate parsers for IETF Structured Fields (`RateLimit`, `RateLimit-Policy` draft-12 per `0023-REPORT-self-contained-provider-engine.md`, `Retry-After` wins when both) vs Brave `X-RateLimit-Limit/Policy/Remaining/Reset` comma-separated lists (`50;w=1` policy grammar, 0 = no monthly limit, org 3rd value) | `backoff.go` and `limitsnap` (§10.4) |
| Structured Fields (RFC 9651) | Only minimal subset needed for draft RateLimit (`token`, integer param `w`/`a`/`q`, bare items and inner lists with params) — hand-rolled tested against draft examples if used; never apply RFC 9651 parser to Brave non-Structured-Field `X-RateLimit-Policy` strings | `ratelimit_draft.go` optional parser (stdlib only) |
| Fetch Metadata Request Headers (WICG / MDN) | `Sec-Fetch-Site` (`same-origin`/`same-site`/`cross-site`/`none`) computed from actual initiator URL and request URL; `Sec-Fetch-Mode` (`navigate`/`cors`); `Sec-Fetch-Dest` (`document`/`empty`); `Sec-Fetch-User: ?1` only on user-activation-like top-level navigation/form submit, never XHR | `ProfileSpec.HeadersFor` (§8.2) + golden tests |
| Client Hints (RFC 8942 + UA-CH MDN) | Low-entropy `Sec-CH-UA`, `Sec-CH-UA-Mobile`, `Sec-CH-UA-Platform` consistent with profile; high-entropy `Sec-CH-UA-Full-Version-List` only with verified build strings and policy/`Accept-CH` negotiation recorded per origin; `Critical-CH` respected (if server sends `Critical-CH` for a hint we can provide and is critical, retry once with that hint if budget allows — else back off rather than ignore silently) | `ProfileSpec` computed hints + `s2:originmeta` |
| HTML Standard form submission (WHATWG) | Successful controls algorithm (checked state, disabled exclusion, name/value, submitter inclusion, default `method=GET`, `action` resolution against document base URL, `enctype` form-urlencoded vs multipart) | `forms.go` + form goldens (§7.3 Method 2) |
| BCP 47 / HTTP `Accept-Language` | Language-range strings with weights (`en-US,en;q=0.9`) consistent with profile `locale_lang` and DDG `kl` mapping | `ProfileSpec` + provider `locale_map` |
| Open Library policy | Descriptive UA with app name and contact (`openLibraryUA` with `OPENLIBRARY_CONTACT` existing) + 1 req/s default / 3 req/s identified ceiling | `openlibrary.json` spec + honest UA mode |

## 15. Innovation portfolio — creative, L1-native, and testable ideas

Each idea below is concrete, fits the owner's O1–O8 rulings (no browser, no external solver, pure-Go L1, BuntDB state), and has deterministic
offline tests. Ordered by expected impact-per-complexity:

1. **Persona Lane Isolation (solves the hidden flaw in both sticky and per-search rotation).** Rotate `(profile_id + jar_id + token scope)` as
   one atomic unit instead of swapping a UA header over shared cookies/VQD. Default scope VQD to `profile_id`, cookies to lane `jar_id`, and
   fetch tokens *after* choosing lane. Without this, per-search rotation actively creates the UA/VQD and UA/cookie mismatches that upstream
   testers flagged. (O4, §8.3)
2. **Three-Axis Block-Scope Attribution (`endpoint` vs `profile` vs `egress_ip`).** Combine signals from endpoint-specific vs cross-endpoint
   failures and fresh-lane outcomes within a passive sliding window (no synthetic probes). Prevents both classic failure modes: rotating UAs
   against an IP-level block (waste + looks like a rotating botnet on one IP) and refusing to switch profiles when only one profile/session
   fingerprint is penalised. (§8.4)
3. **Adaptive Sticky ↔ Per-Search State Machine with Hysteresis + Conservative UCB1 Policy Layer.** Exact O4 behaviour (sticky first, per-search
   on block, return to sticky after bounded clean streak, cooldown preventing flip-flopping) with outcome stats in BuntDB. Additive UCB1 term
   only chooses among **policy-eligible** candidates — an algorithmic selector that can never break `Retry-After` or concurrency caps. (§8.4, §10.6)
4. **DOM-Driven Endpoint Discovery + Utility Ranking (`link#deep_preload_link` and meta refresh learning).** Learn `d.js` flow URLs, canonical
   redirect URLs, Referrer-Policy, and HTML fallback paths directly from server HTML rather than hardcoding all URLs forever — store non-secret
   flow facts in BuntDB and rank complete EndpointSpec variants by utility formula + tiny rate-limited epsilon exploration (never extra parallel
   probes, never violating `Retry-After`). (§9)
5. **Server-Rendered Pagination Form Replay (`form_replay`).** Submit the next-page form's actual hidden inputs (which include server-issued
   `vqd` and continuation fields) using WHATWG successful-control rules instead of hand-deriving `s`, `dc`, `nextParams` formulas per provider.
   Naturally adapts when DDG changes pagination field names — grounded in `the-go-tool/websearch` idea made robust. (§7.3 Method 2)
6. **Unified `TokenSpec` Lifecycle with Use-Count and Age-at-Rejection Telemetry.** Treat VQD, CSRF, continuation, and PoW context tokens under
   one cache/invalidate/singleflight abstraction — and record **passive** age-at-invalidation and `use_count_at_invalidation` histograms in
   BuntDB (TTL preserved on use-count increment via remaining TTL!). After a day of real user searches, owner sees empirical VQD lifetime and
   reuse distribution in diagnostics instead of choosing between SearXNG's 1h cache assumption and community's 1–3 request hypothesis. (§6.3, §11.3)
7. **Polyglot `Retry-After` + `errorCategory` Parser.** Handles HTTP header delta-seconds and HTTP-date, Brave comma-separated multi-window
   reset seconds (skipping `limit=0` unlimited quotas and including org third window), IETF draft RateLimit windows, and Web IQ's dual-format
   JSON `retryAfter` (`"60s"` duration vs ISO timestamp even on the same 429). Combines with `errorCategory` `UserError` vs `SystemError` so the
   engine follows server's explicit machine-readable retry guidance across vendor APIs. (§10.3, §10.4)
8. **Status-Scoped Heuristic Switchboard (`202`, `403`, `404`, `429`, `505`, and non-standard `430`/`520`/`523`).** Per-provider scoped status
   tables driven by `StatusDecision` structs (no nested `if status ==` soup), with real bounded repair actions (`505` -> 24h HTTP/1 transport
   pin + 1 retry, `415` -> Content-Type fix once, `405` -> `Allow` header-directed declared method variant, `431` -> optional header/cookie
   prune once, `AuthContentFormatForbidden` -> `passage` once, `428` -> CSRF refresh once). (§10)
9. **Single Global Per-Call Budget + Layered Semaphores + In-Flight Singleflight.** `Budget` decremented atomically at every HTTP hop across
   tokens/refresh/pivots/form resubmits eliminates Djarvur's nested retry amplification structurally. Dynamic concurrency gate via mutex +
   broadcast channel (`active`/`target`/`notify` channel close-and-replace) safely resizes concurrency without Colly's `waitChan` deadlock and
   without `SetLimit`. (§10.5, §11 gate)
10. **Pure-Go Native Resolution Ladder for Non-Attestation Gates.** Chained budgeted handlers — token refresh once, refresh/meta/`Refresh`
    header follow with cycle detection, timed Anubis metarefresh respecting `difficulty*800ms`, pure Go SHA-256 PoW with work/difficulty
    budgets, consent accept form once, honeypot-aware CSRF form resubmit, inline SVG `<text>` arithmetic evaluator, and opt-in pure-compute
    `goja` sandbox with interrupt + call-stack cap + native `sha256Hex` accelerator. Zero external services, zero browser. (§7.3)
11. **Strict-Spec Pre-Pass + Shadowing Linter + Generator Plant Tests.** Duplicate-key detector, case-exact unknown-key validator independent
    of generator unmarshal (survives go-schemagen migration untouched), `default`/`required` conflict linter, shadowed-rule detector, and
    mutation plant tests that prove every safety check fails when deliberately broken. Eliminates the silent "typo in spec disables a budget"
    failure class proven in scratch. (§12.2, §12.4, §13.3)
12. **Profile Coherence By Construction.** Store profile *attributes* (`brand_version` entries, platform, mobile, major, locale) and compute
    `Sec-CH-*` strings in Go code rather than storing redundant strings that can drift; assert UA major == Client Hint major and `platform_hint`
    matches UA OS token in `ValidateProfiles()`. High-entropy full-version lists only emitted from verified catalog provenance and/or `Accept-CH`
    negotiation — never arithmetic-invented build numbers. (§8.2)
13. **HTTPDoer Seam for Measured, Optional L1-tls-profile Benchmarking.** Default stdlib `net/http` core needs zero new modules. Behind
    `HTTPDoer` interface, an optional pure-Go uTLS transport (`req/v3` or `tls-client` with BuntDB cookie bridge) can be benchmarked by profile
    in an explicit future MADR (module addition approved there), with BuntDB tracking block/challenge rates per transport profile vs stdlib
    profile so owner gets **empirical** evidence on whether TLS fingerprint parroting improves outcomes before adopting it. (§5.4, §14)

## 16. Proposed MADR/PLAN sequence and migration order (proposals only)

No MADR or PLAN has been written here, and per `AGENTS.md` none of the code changes below may start until the relevant pair exists and the owner
explicitly approves execution (`proceed`, `execute the plan`, `do phase N`). When authored, numbers come from
`python3 scripts/check_records.py --next` at authoring time and MADR+PLAN share number and slug (`AGENTS.md` record rules). Load
`madr-and-plan-writing` skill before authoring them. Also commits on `main` (protected branch) require per-turn or session authorisation under
`sysadmin-git-branch-gates` — not requested here.

| Order | Candidate slug (MADR and PLAN share slug) | What it decides and implements | Key dependencies | Size |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `challenge-engine-l1-scope-and-browser-removal` | Formalise O1–O5 boundaries (L1 modules, scope all MCP sites, no external solver, browser removed entirely); delete `playwright.go`, seam and callers, remove `playwright-go` and `go-rod/stealth` from `go.mod`/`go.sum` (`go mod tidy`); rewrite `hardening_test.go` 202 fallback test to pin typed challenge error with zero browser; update `docs/architecture.md`, config/tools/developing guides, tool descriptions, `AGENTS`/CLAUDE if needed (`AGENTS.md` symlink preserved); supersede `0004-MADR-move-playwright-to-maintained-module.md`, amend `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` Playwright parts; add `go list -deps` no-browser and `CGO_ENABLED=0` static build CI gate | None (O5 owner ruling given) | M |
| 2 | `cookie-jar-v2-and-token-backoff-correctness` | Fix RFC 6265 divergences (path in key, default path, path-length sort, host-only field semantics, non-persistent session cookies policy, SameSite fidelity) via `BuntDBJarV2` in BuntDB (`s2:cookie`) with in-memory mirror; add VQD/token invalidation and scoped token keys (profile/locale/query); bounded regex patterns and DOM extractors; both `Retry-After` forms (`http.ParseTime`); no 403 retry; `GetUA` full-URL key fix or interim guard until item 6 replaces UA store; fix `ValidateFetchURL` SSRF guard option and `books.go` zero-results error and `news.go` query parity | 1 (sequence to avoid merge conflicts in `client.go`/`web.go`) | M |
| 3 | `status-intelligence-backoff-limiter-and-breaker` | `StatusInterpreter` + `StatusDecision` types and global default status table (§10.2) + provider overrides; `ParseServerRetry` all formats (HTTP header 2 forms, Brave multi-window headers, Web IQ JSON duration/ISO timestamp, IETF draft minimal); persisted `s2:backoff` absolute `until`; `Retry-After` honoured across calls instead of ctx-capped sleeps; per-call `Budget` object and singleflight request coalescing; limiter token bucket + polite spacing jitter + dynamic concurrency gate (`active`/`target`/`notify`) + `MaxConnsPerHost`/`ResponseHeaderTimeout`/`Protocols` transport tuning; breaker with single half-open probe; structured redacted `slog` logging and rate-limited open-breaker logs; BuntDB `s2:health`, `s2:statushist` checkpoints | 2 | L |
| 4 | `spec-interim-generator-from-acp-go-sdk2` (O7 part 1) | Copy-with-provenance stdlib-only `acp-go-sdk2/cmd/generate` subset into `internal/specgen` with Apache-2.0 LICENSE/NOTICE, `PROVENANCE.json`, package parameterization (`RenderWith`), `DataOnly` build list, `LoadSingleSchema`, `default`+`required` schema linter, runtime `Validate` shim in spec package; `//go:generate` with explicit flags and drift check mode; canonical `$defs`-only `provider-spec.schema.json` written to common keyword subset; hand-written `LoadProviderSpec` strict pre-pass (duplicate keys + exact unknown keys) and `ValidateSemantics()` + shadow linter + plant tests. Explicitly scope generator to engine specs only and reconcile `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` row O1b | MADR documenting derived code (Apache-2.0) and clarifying `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` O1b scope | M–L |
| 5 | `schema-driven-provider-token-and-form-engine` | Embedded provider specs (`duckduckgo.json`, `google.json`, `bing.json` incl `bing_news_rss`, `openlibrary.json`); `CompiledProvider` precompiled matchers/regexps; `TokenSpec` executor, `form_replay` FormFlow, meta/`Refresh` header follower, URL unwrapping (`/ck/a`, `uddg`, Google `/url`, ad filtering), native `pow_sha256`, Anubis timed metarefresh, `consent_flow`, `svg_text_challenge`; streaming JSON early-stop parser; bounded actions and challenge classifier table with DOM/host-suffix rules (`cf-mitigated`, `form#challenge-form`, `/sorry/`, drop `Please try again`); `SpecEngine` behind `HTTPDoer` serving existing handler interfaces and `models.SearchResponse` contract unchanged (per `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md` and `0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md`). Migrate endpoints incrementally in PLAN phases per provider so old code removed cleanly as each leg switches | 1, 2, 3, 4 | L (PLAN must split into phases per provider) |
| 6 | `persona-lanes-and-adaptive-profile-rotation` (O4) | Embedded `profiles.json` catalog (verified Chrome/Edge/Firefox/Safari/Brave/Chromium-fork templates with provenance; no fake `Thorium/` UA) + `ValidateProfiles` coherence by construction; Persona Lanes (`s2:lane`, `s2:sessprov`, lane jars/tokens); shuffle-bag allocator with atomic BuntDB reservation; `session_sticky_profile` and `per_search_rotation` modes and adaptive `adaptive_sticky_then_per_search` state machine with hysteresis, cooldown, 3-axis block-scope attribution; retire `useragent.go` pool/blacklist/`SeedUAPool` and `ua:*` keys (keep Open Library honest UA independent of browser pool); session state persisted in BuntDB with session TTL | 3, 5 | M |
| 7 | `optimal-endpoint-discovery-ranking-and-pivot` (O6) | Endpoint registry & utility score ranking, non-secret DOM discovery (`deep_preload_link`, meta refresh paths, canonical redirect host/path), capability memory (`s2:endpoint_cap`), session endpoint preferences/disabled sets in BuntDB, utility + bounded epsilon exploration, pivot triggers honouring `Retry-After` scope (404/405/406/410/415 format-drift/endpoint-local challenge pivots vs provider failover), passive `s2:endpoint` 24h discovery metrics | 5, 6 (can combine with 6 in one larger pair if owner prefers fewer records) | M |
| 8 | `optional-native-js-sandbox-and-live-verification` | Optional `goja` `js_computation_sandbox` as its **own MADR naming `github.com/dop251/goja`** (and transitive modules in MADR dependency discussion) plus manual opt-in `live` verification procedure (owner-approved manual runs only, never CI default; at most 1 request/minute rule from `0023-REPORT-self-contained-provider-engine.md`) | 5 | M |
| 9 | `optional-l1-tls-profile-transport-evaluation` (optional — owner opt-in only) | If owner wants TLS ClientHello fingerprint alignment beyond stdlib `net/http` after measuring stdlib outcomes: MADR names exact pure-Go module set (`imroc/req/v3` or `bogdanfinn/tls-client`/`fhttp` with licence check and `fhttp` cookie adapter bridging BuntDB) and benchmarks A/B block rates via `HTTPDoer` adapter. Not required for core plan | 6, 7 and explicit owner opt-in | M–L |
| 10 | `migrate-spec-generator-to-go-schemagen` (O7 part 2) | Once `go-schemagen` tagged/stable and readiness criteria (§12.5) met: add pinned `go-schemagen` dependency/tool directive by MADR, dual-generator AST + differential validator parity tests over all valid/mutated specs, switch `//go:generate` to pinned go-schemagen, delete `internal/specgen` interim copy and obsolete acp runtime shim, keep strict spec pre-pass and `ValidateSemantics` unchanged | External `go-schemagen` tagged release; 4 | M |

Sequencing notes:

- Do not start 5 before 4 produces compiling generated types from `provider-spec.schema.json` (schema-driven from day one — no hand-written
  parallel structs thrown away later, and interim generator produces real `Validate()` bounds).
- Keep `SearchResponse` schema and `format` authoritative contract (`0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`) and
  `session_id`/`fetch_status` outcomes (`0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md`) untouched. Handler
  contract tests (`internal/handler/**/contract_test.go`) continue to pass without schema drift.
- `0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md` and `0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`
  (`proposed` in `docs/README.md`) overlap with image URL field mapping — when authoring item 5's MADR, reference and align with the goal of
  `0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md`
  (full image URLs in `ImageURL`, thumbnails in `Thumbnail`) and either implement its mapping via `response.image_url_fields` with owner approval
  or mark relationship explicitly so two records don't diverge on image semantics.
- **Owner directive update (2026-12-26):** after reviewing the options, the owner chose option 1 (pure-Go L1 avoidance, no browser, no external solver)
  and directed a **ground-up, clean-room replacement** built in new packages with generator-driven specs and heuristic control plane, cutting over
  behind the existing tool contracts and then deleting legacy engine code, rather than ten incremental in-place refactors of legacy files. The
  MADR for that ground-up architecture is `docs/decisions/0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md` (proposed), which depends on
  `docs/decisions/0026-MADR-challenge-engine-l1-scope-and-browser-removal.md` for physical browser removal. Where the table above sequences
  incremental in-place edits to legacy `client.go`/`web.go`/`useragent.go`, the `0027` clean-room layout and cut-over govern once its PLAN is approved.
  Items 8 (`goja`), 9 (TLS-profile transport) and 10 (`go-schemagen` migration) remain separate future optional/dependency pairs as stated there.

## 17. Remaining small confirmations (recommended defaults provided)

O1–O8 settled the big architecture choices. The small parameter choices below were drafted for an owner word (or "accept recommended defaults") before
authoring the MADR/PLAN set — recommended values are ready to use as-is. §17.1 records which of them the 2026-12-26 assessment resolved as design
inputs and which still carry an owner decision:

| # | Parameter | Recommended default | Alternatives / notes |
| :--- | :--- | :--- | :--- |
| R1 | Initial profile rotation mode & transition thresholds (O4 details) | `adaptive_sticky_then_per_search`; sticky initial; switch lane after 2 consecutive profile-scoped challenges (max 1 lane switch per call); enter per-search after 2 consecutive fresh sticky lanes challenged (unless egress-suspected block); exit per-search back to sticky after 3 consecutive clean successes or after max 12 trial searches; cooldown 30m between trials after failed trial; `max_persona_switches_per_call = 1` | Tunable spec fields in `rotation_policy` — numbers adjustable in spec without schema change |
| R2 | Per-search rotation lane ring behaviour | Ring of `min(len(pool), 8)` persona lanes per session so cookies have some per-lane persistence within ring while profile varies per search; VQD cache scoped by `profile_id` (shares token across lanes with same profile for same query/locale) | `per_search_fresh_jar: true` stricter option (each search gets brand-new empty jar — colder and more token fetches per search); `token_scope_includes_profile: true` recommended |
| R3 | DDG VQD TTL default and passivity stats | Keep `ttl_ms = 300000` (5m) initial spec TTL, `Fixed` TTL (no extension on use), invalidate on challenge/403/429/HTML-on-JSON, plus `s2:tokenstats` passive age/use buckets | Later MADR may adjust spec TTL using observed `tokenstats` — no hardcoded 5m forever |
| R4 | DDG default limiter and per-call budget | Limiter group `duckduckgo` shared across DDG hosts: `1 req / 2000 ms`, `burst = 1`, `max_concurrency = 1`, `min_interval_ms = 1500`, `interval_jitter_ms = 500`; `MaxConnsPerHost` transport pool cap modest (note H2 streams exceed conn count, so limiter gate enforces concurrency 1); call budget `MaxRequestsTotal = 6`, `MaxEndpointPivots = 2`, `MaxRetriesSameEndpoint = 1`, inline sleep max `2000 ms` | Keyed APIs (`openlibrary` 1 or 3 req/s published) get their own published-ceiling defaults; higher concurrency only where published terms allow |
| R5 | `robots_policy` default under O2/O6 | `record_only` for search provider specs (record robots facts in spec and BuntDB, honour `Retry-After`/rate limits strictly, allow spec-chosen endpoints per O2/O6); separate owner choice for `fetch_url` (`respect` recommended by `0023-REPORT-self-contained-provider-engine.md` and `0024-REPORT-engagement-engine.md` vs existing `record_only` behaviour) | Alternative `respect` on provider specs would block DDG `/html` and `i.js`/`news.js`/`v.js` paths under `duckduckgo.com/robots.txt` — so `record_only` aligns with O2 scope while documenting rules; MADR states this clearly |
| R6 | Result cache TTLs by provider | DDG `10m` (`result_storage: ttl_cache`, TTL fixed at fetch, never cache challenge/429) placeholder; Open Library `10m` placeholder (or `0` if owner prefers zero cache); Brave (if ever added keyed) `0` transient-only per `0023-REPORT-self-contained-provider-engine.md` terms finding; Web IQ **never cached** (`memory_call_only`, TTL 0, plus 200-char per-source limit and LLM-grounding policy fields) | All values in provider spec `policy` so changing needs spec decision |
| R7 | Session cookie storage at rest | Lane metadata and non-session cookies in BuntDB; session cookies either (a) BuntDB `s2:cookie:s:<bootID>:...` with 24h session TTL + purge of prior `bootID` keys and `Shrink` on startup, or (b) **memory-only map with lane metadata in BuntDB (privacy recommendation for cookie secrets at rest)** — BuntDB persists all values to its AOF disk file, so memory-only session cookies avoid session-cookie bytes resting on disk | Option (a) puts session cookie values in BuntDB for 24h session TTL as user suggested; option (b) keeps them in process memory for session life. Both give same request behaviour within process lifetime |
| R8 | `goja` `js_computation_sandbox` module addition now or deferred | Defer `goja` to its own follow-up MADR (item 8) so initial engine core (`L1-core`) adds **zero new modules**; implement PoW/form/SVG/meta-refresh/consent native actions first | If owner wants JS sandbox in first wave, include `goja` MADR dependency naming up front and accept its `go.mod` transitive module additions |
| R9 | Optional Web IQ provider spec inclusion | Include `webiq.json` provider spec **as an optional, disabled-by-default keyed provider spec** (or exclude until separately approved) — evaluated here because official docs asked for Google/Bing; current `search_web` chain unchanged unless owner enables key | Env var name following `<SERVICE>_<PURPOSE>_KEY` pattern: `WEBIQ_SEARCH_KEY`; `passage` default, zero cache, 200-char description cap, LLM-grounding attribution notes. Not required for O1–O8 scope of existing sites |
| R10 | SSRF private-IP guard on `fetch_url`, meta refresh, redirects | Enable by default (reject loopback/private/link-local/unspecified/multicast resolved IPs on untrusted URLs and every redirect hop and meta-refresh target), with explicit config allowlist for operator-configured self-hosted SearXNG base URL and explicit loopback tests | Security improvement on existing `fetch_url` which currently only checks scheme/host (`internal/util/schema.go:69-80`) — record in MADR since localhost `fetch_url` callers would need allowlist |
| R11 | Project licence file absence when vendoring Apache-2.0 generator code | Include `internal/specgen/LICENSE` (Apache-2.0 full text) and `NOTICE` regardless; separately ask owner whether root repo has an intended licence to document/add (root `LICENSE` currently absent — adding root licence file is outside code-engine scope and left to owner decision) | Apache-2.0 copy notices inside `internal/specgen` satisfy copied subset notice obligations |

### 17.1 Assessment of R1–R11 (2026-12-26)

An assessment against this report, the repository at `ee8380a` and the standards cited below resolved nine of the eleven items as design inputs.
R5 and R11 each keep one sub-item that is an owner policy or legal choice and is not settled here. The resolutions authorise nothing and change no
code; where an owner ruling is named as outstanding, the future MADR must still obtain it.

| # | Status | Resolution or remaining owner question |
| :--- | :--- | :--- |
| R1 | Resolved | Accept the recommended defaults. O4 fixes adaptive sticky-then-per-search; the thresholds are `rotation_policy` spec fields and reversible, tuned later from `s2:metrics`. |
| R2 | Resolved | Ring of `min(len(pool), 8)` lanes; VQD keyed by `(profile_id, query, locale, safesearch)`; `per_search_fresh_jar: false`. §4.1.3 records VQD's UA/profile binding, so profile scoping is evidence-backed; a fresh jar per search costs an extra token fetch with no evidence of benefit. |
| R3 | Resolved | `ttl_ms = 300000` fixed (no extension on use), delete on challenge/403/429/HTML-on-JSON, passive age and use-count histograms in `s2:tokenstats`. No provider fact exists for VQD lifetime; 5m is conservative against SearXNG's 1h, and the telemetry settles it from real traffic. |
| R4 | Resolved | Accept the defaults: `duckduckgo` limiter group shared across hosts, 1 req/2000ms, burst 1, concurrency 1, min interval 1500ms + 500ms jitter, budget 6 requests / 2 pivots / 1 retry, inline sleep cap 2000ms; `limits.published = null`. DDG publishes no rate and its AUP forbids interference; O8 requires friendly limits. Open Library keeps its published 1/s default and 3/s only with UA + contact. |
| R5 | Partly resolved | Provider specs: `record_only`. `respect` would block `duckduckgo.com/html`, `/lite`, `/i.js`, `/news.js`, `/v.js`, Google `/search` and Bing `/search`, which contradicts O2; rules stay recorded per host/path and rate limits and `Retry-After` are honoured. **Open:** whether `fetch_url` obeys `robots.txt`. RFC 9309 addresses crawlers; a single user-directed fetch is browser-shaped, and the choice changes existing behaviour. `0023-REPORT-self-contained-provider-engine.md` and `0024-REPORT-engagement-engine.md` recommend `respect` with the rule named in the error. |
| R6 | Resolved | DDG and Open Library 10m fixed TTL, Web IQ never cached, Brave 0 if ever added. Web IQ is forced by its ToU storage clauses; DDG/OL is a short local cache behind a spec field and is an addition (no result cache exists today at `ee8380a`). |
| R7 | Resolved | Option (b): session cookies in process memory only; lane metadata and persistent cookies in BuntDB. Option (a) has no behavioural difference (both die at process restart per §11.1) and writes cookie values to a plaintext AOF for 24h. This reads against the literal O6 wording, so the MADR states the exception: session facts live in BuntDB, secret cookie values do not. |
| R8 | Resolved | Defer `goja` to its own MADR (item 8). O1 requires a MADR naming any module; the core engine does not depend on a JS sandbox; native actions cover the resolvable gates; deferring keeps `L1-core` at zero new modules. |
| R9 | Resolved | Exclude Web IQ from the first spec set. O2 scopes this to sites the server supports today; Web IQ needs a paid key and has restrictive ToU. The generic provider/status machinery in §10.3 stays, so a later MADR can add `webiq.json` without schema change. |
| R10 | Resolved | Enable the SSRF guard by default on `fetch_url`, every redirect hop and meta-refresh targets, with an explicit config allowlist for operator-declared loopback/self-hosted hosts. At `ee8380a` `ValidateFetchURL` only checks scheme and host (`internal/util/schema.go:69-81`), so loopback, RFC1918 and `169.254.169.254` are reachable; the new redirect and meta-refresh followers widen that surface. |
| R11 | Partly resolved | `internal/specgen/LICENSE`, `NOTICE` and `PROVENANCE.json` are required by Apache-2.0 §4 when the copied subset lands. **Open:** whether this repository has an intended root licence. No root `LICENSE` exists and no document names one; it does not block the specgen notices. |

## 18. Source index and verification notes

Every URL below was accessed on **2026-12-26** unless a page's own last-updated date is noted (one classic Microsoft page and a couple of help
notes read via search snippet are labelled as such). Local cross-references cite full filenames per `AGENTS.md`. Secondary/commercial pages
are marked so they are never read as vendor-official specifications.

Official DuckDuckGo pages and docs repo:

- Non-JavaScript search help: <https://duckduckgo.com/duckduckgo-help-pages/features/non-javascript> and source
  <https://raw.githubusercontent.com/duckduckgo/duckduckgo-help-pages/master/_docs/features/non-javascript.md> (repo `duckduckgo/duckduckgo-help-pages`, branch `master`, MIT)
- Safe Search (`kp=1` strict, `kp=-1` moderate, `kp=-2` off, `safe.duckduckgo.com`): <https://duckduckgo.com/duckduckgo-help-pages/features/safe-search> (source `_docs/features/safe-search.md`)
- Advanced syntax: <https://duckduckgo.com/duckduckgo-help-pages/results/syntax>
- Instant Answers & `!bang` syntax help: <https://duckduckgo.com/duckduckgo-help-pages/features/instant-answers-and-other-features> and source
  <https://raw.githubusercontent.com/duckduckgo/duckduckgo-help-pages/master/_docs/features/instant-answers-and-other-features.md>
- `noai.duckduckgo.com` official help: <https://duckduckgo.com/duckduckgo-help-pages/ai-features/about-noaiduckduckgocom>
- Terms: <https://duckduckgo.com/terms>; Acceptable Use Policy: <https://duckduckgo.com/acceptable-use>
- `robots.txt`: <https://duckduckgo.com/robots.txt> and <https://html.duckduckgo.com/robots.txt> (both fetched 2026-12-26)
- `https://duckduckgo.com/api` (fetched twice 2026-12-26, returned HTML titled `api at DuckDuckGo`, not API documentation — observations recorded in §4.1.2)

Official Google pages:

- Custom Search JSON API overview (closure to new customers, Jan 1 2027 end, 100 free/day, $5/1k only for existing customers to 10k/day, Vertex AI Search 50-domain note, full-web contact note):
  <https://developers.google.com/custom-search/v1/overview>
- Migrate from Custom Search Site Restricted JSON API to Agent Search (`servingConfigs.search`, `searchLite`, OAuth2 vs API key):
  <https://docs.cloud.google.com/generative-ai-app-builder/docs/migrate-from-cse>
- Gemini API Grounding with Google Search (model query execution, `url_citation` annotations, `google_search_call` undercount warning, Gemini 3 pricing 5,000 free/month +
  $14/1k, 1,500 RPD default paid-tier limit, Gemini 2.5 per-prompt billing):
  <https://ai.google.dev/gemini-api/docs/google-search>
- Indexing API quota (200 publish/day default, page summary notes 180 read-only/min and 380 all-endpoints/min, last updated 2026-11-07) and scope (`JobPosting`/`BroadcastEvent`):
  <https://developers.google.com/search/apis/indexing-api/v3/quota> and <https://developers.google.com/search/apis/indexing-api/v3/quickstart>
- Google Terms of Service (automated means violating machine-readable instructions quote; hiding/misrepresenting identity quote): <https://policies.google.com/terms>
- Google `robots.txt` (`Disallow: /search` verified): <https://www.google.com/robots.txt>

Official Microsoft and Bing pages:

- Bing Search APIs retirement (2025-08-11, decommissioned completely, Grounding migration note): <https://learn.microsoft.com/en-us/lifecycle/announcements/bing-search-api-retirement>
- Grounding with Bing Search tools in Foundry (Web IQ powering, Web Search recommendation, domain-restricted Custom Search preview, data boundary notice):
  <https://learn.microsoft.com/en-us/azure/foundry/agents/how-to/tools/bing-tools>
- Web grounding overview (Web Search vs Grounding with Bing comparison table, stages GA, Web IQ requirement notes): <https://learn.microsoft.com/en-us/azure/foundry/agents/how-to/tools/web-overview>
- Web Search tool in Foundry (agent tool, Web IQ terms, custom search scope): <https://learn.microsoft.com/en-us/azure/foundry/agents/how-to/tools/web-search>
- Classic Grounding with Bing (classic Agents deprecation March 31, 2027 — from search snippet of page, not separately full-text fetched):
  <https://learn.microsoft.com/en-us/azure/foundry-classic/agents/how-to/tools-classic/bing-grounding>
- Web IQ Web Search REST API reference (`POST https://api.microsoft.ai/v3/search/web`, `x-apikey`/`Authorization`, params `maxResults` max 50, `query` max 1000,
  `scopeName`/`failOnMissingScope`, error codes):
  <https://learn.microsoft.com/en-us/web-iq/reference/web-search>
- Web IQ error handling (`errorCode`, `errorCategory`, dual-format `retryAfter`, status table incl 202/410/415/429/430/520/523/524 and 200/400/401/403/404/500):
  <https://learn.microsoft.com/en-us/web-iq/reference/error-handling>
- Web IQ content formats (`passage` vs `text`/`html`/`markdown`, 3,000 char limit without full doc access, 500,000 with access, `AuthContentFormatForbidden` 403, Browse
  passage needs `query`): <https://learn.microsoft.com/en-us/web-iq/concepts/content-formats>
- Web IQ pricing (GA Web/News/Image/Video $7 per 1K, Browse $1 per 1K, Auto $8, Auto Advanced $9): <https://learn.microsoft.com/en-us/web-iq/resources/pricing>
- Web IQ MCP integration (official MCP endpoint `https://api.microsoft.ai/v3/mcp`, tools `web`/`news`/`images`/`videos`/`browse`): <https://learn.microsoft.com/en-us/web-iq/integrations/mcp>
- Web IQ Terms of Use (LLM Use, Anti-Circumvention §2.5.3, news licensing §2.6, §3.2.12–3.2.15 storage/cache prohibition, Exhibit A Atomic Action transient-only exception,
  200-character limit, source robots restriction): <https://www.microsoft.com/en-us/webiq/webiq-legal>
- Grounding with Bing Terms of Use (separate from Web IQ: §4(b)o no copy/store/cache/database, no multiple accounts, no training): <https://www.microsoft.com/en-us/bing/apis/grounding-legal>
- Microsoft consumer Terms of Use (AI services scraping clause — scope noted accurately): <https://www.microsoft.com/en-us/legal/terms-of-use>
- Bing `robots.txt` (`Disallow: /search`, `/images/search?` etc.): <https://www.bing.com/robots.txt>

Cloudflare, CAPTCHA vendors, Anubis, standards, and headers:

- Cloudflare Turnstile overview: <https://developers.cloudflare.com/turnstile/> and challenge-types page <https://developers.cloudflare.com/cloudflare-challenges/challenge-types/turnstile/>
- Turnstile Siteverify validation (300s expiry, single use, network convergence SLO >=99% after 5s, action/hostname, idempotency keys):
  <https://developers.cloudflare.com/turnstile/get-started/server-side-validation/>
- Cloudflare Challenge Pages (non-interactive/managed/interactive, `cf_clearance` pre-clearance, non-HTML AJAX caveat):
  <https://developers.cloudflare.com/cloudflare-challenges/challenge-types/challenge-pages/>
- Detect Challenge Page response (`cf-mitigated: challenge`, `Content-Type: text/html` for all types):
  <https://developers.cloudflare.com/cloudflare-challenges/challenge-types/challenge-pages/detect-response/>
- reCAPTCHA v3 (score 0.0–1.0, default threshold 0.5, action verification, 2-minute token expiry): <https://developers.google.com/recaptcha/docs/v3> and verify
  <https://developers.google.com/recaptcha/docs/verify>
- hCaptcha docs (`h-captcha-response`, form POST siteverify, single use, 120s default expiry, `sitekey` binding rationale, Enterprise score/passive modes): <https://docs.hcaptcha.com/>
- Anubis design docs (SHA-256 PoW, default difficulty 5 leading zeros, presentation UA/paths rules): <https://anubis.techaro.lol/docs/design/how-anubis-works/>
- Anubis source (all `main` branch read 2026-12-26):
  - PoW server `lib/challenge/proofofwork/proofofwork.go`: <https://raw.githubusercontent.com/TecharoHQ/anubis/main/lib/challenge/proofofwork/proofofwork.go>
  - PoW worker `web/js/worker/sha256.ts` (byte/nibble zero checks, stride by threads): <https://raw.githubusercontent.com/TecharoHQ/anubis/main/web/js/worker/sha256.ts>
  - Meta-refresh server `lib/challenge/metarefresh/metarefresh.go` (`Refresh` header, pass-challenge params `redir`/`challenge`/`id`, `difficulty*800ms` minimum wait,
    `insufficient time`): <https://raw.githubusercontent.com/TecharoHQ/anubis/main/lib/challenge/metarefresh/metarefresh.go>
  - `BasePrefix = ""` in root `anubis.go`: <https://raw.githubusercontent.com/TecharoHQ/anubis/main/anubis.go>
- RFC 9110 HTTP Semantics (`User-Agent` §10.1.5, order §5.3, `Retry-After` §10.2.3, 421 §15.5.20, 503 §15.6.4): <https://www.rfc-editor.org/rfc/rfc9110.html>
- RFC 6585 (429 and no caching of 429): <https://datatracker.ietf.org/doc/html/rfc6585>
- RFC 9111 HTTP Caching: <https://www.rfc-editor.org/rfc/rfc9111.html>
- RFC 9309 Robots Exclusion Protocol: <https://www.rfc-editor.org/rfc/rfc9309.html>
- RFC 6265 Cookies: <https://www.rfc-editor.org/rfc/rfc6265.html> and Go stdlib `$(go env GOROOT)/src/net/http/cookiejar/jar.go` and `$(go env GOROOT)/src/net/http/cookie.go`
- IETF RateLimit draft-12 cited in `0023-REPORT-self-contained-provider-engine.md`:
  <https://www.ietf.org/ietf-ftp/internet-drafts/draft-ietf-httpapi-ratelimit-headers-12.html>; RFC 9651 Structured Fields:
  <https://www.rfc-editor.org/rfc/rfc9651.html>
- MDN headers `Sec-CH-UA`, `Sec-Fetch-Site`, `Sec-Fetch-Mode`, `Sec-Fetch-Dest`, `Accept-CH` under <https://developer.mozilla.org/en-US/docs/Web/HTTP/>
- WHATWG HTML form submission algorithm: <https://html.spec.whatwg.org/multipage/form-control-infrastructure.html#form-submission-algorithm> (general HTML spec reference)
- Open Library API usage guidelines and rate limits (1 req/s default, 3 req/s with app UA + contact email): <https://openlibrary.org/developers/api>
- Brave Search rate-limiting guide (1-second sliding window per subscription shared across keys, monthly quota, `X-RateLimit-*` comma values, `50;w=1, 0;w=2592000`, `Reset`
  seconds from now, org third value, only successful requests count toward monthly quota, 429): <https://api-dashboard.search.brave.com/documentation/guides/rate-limiting>

Browser UA and network fingerprinting references:

- Brave User-Agents wiki (`User-Agent` Chrome on desktop/Android, `Sec-CH-UA` Brave brand and anti-discrimination omission note, iOS table, GREASE note):
  <https://github.com/brave/brave-browser/wiki/User-Agents>
- Thorium UA branding issue #887 (closed `not_planned`; default Chromium UA without self-identification): <https://github.com/Alex313031/thorium/issues/887>
- FoxIO JA4+ network fingerprinting suite: <https://github.com/FoxIO-LLC/ja4>
- Cloudflare JA4 signals blog: <https://blog.cloudflare.com/ja4-signals/>
- uTLS README and source (`u_conn.go` `UConn` embeds `*Conn`, `conn.go:1625` `ConnectionState() ConnectionState`, `common.go`/`u_common.go` `ConnectionState` struct —
  pure-Go ClientHello parroting caveats, "no parroting beyond ClientHello", reuse working fingerprint advice, `HelloChrome_155`):
  <https://github.com/refraction-networking/utls>
- `bogdanfinn/tls-client` README, `client.go` (`HttpClient` interface), `go.mod` dependencies: <https://github.com/bogdanfinn/tls-client>
- `bogdanfinn/fhttp` `header.go` (`HeaderOrderKey`, `PHeaderOrderKey`) and `jar.go` (`CookieJar` interface with `[]*Cookie` in `fhttp` package — type mismatch with stdlib
  `net/http.CookieJar`): <https://github.com/bogdanfinn/fhttp>
- HTTP/2 pseudo-header order reference (`m,a,s,p` Chrome, `m,p,a,s` Firefox): <https://httpcloak.dev/fingerprinting/akamai-shorthand>
- Go 1.27.5 stdlib local sources: `net/http/internal/httpcommon/httpcommon.go`, `net/http/internal/http2/transport.go`, `net/http/header.go`, `net/http/transport.go` (incl.
  `:1845-1846` HTTP/3 unsupported message, `Protocols` `:311-319` and `:476-498`), `net/http/cookiejar/jar.go`, `golang.org/x/sync@v0.25.0/semaphore/semaphore.go` (methods
  verified, no `SetLimit`)

SearXNG and `ddgs` upstream source and community threads (AGPL-3.0 / MIT — referenced as facts, not vendored):

- SearXNG `searx/engines/duckduckgo.py` (`master`): <https://raw.githubusercontent.com/searxng/searxng/master/searx/engines/duckduckgo.py> and module docs
  <https://docs.searxng.org/dev/engines/online/duckduckgo.html> / <https://docs.searxng.org/_modules/searx/engines/duckduckgo.html>
- SearXNG `searx/engines/duckduckgo_extra.py` (`master`): <https://raw.githubusercontent.com/searxng/searxng/master/searx/engines/duckduckgo_extra.py>
- SearXNG `searx/network/raise_for_httperror.py` (CF challenge markers on 429/503/403 with `__cf_chl_jschl_tk__`/`__cf_chl_captcha_tk__` and `Server: cloudflare` gate, CF
  1020 firewall `<span class="cf-error-code">1020</span>`, Google reCAPTCHA on `503` with `https://www.google.com/recaptcha/`, 402/403 AccessDenied, 429 TooManyRequests):
  <https://raw.githubusercontent.com/searxng/searxng/master/searx/network/raise_for_httperror.py>
- SearXNG `searx/settings.yml` (`suspended_times` defaults and `outgoing` defaults `request_timeout: 3.0`, `pool_connections: 100`, `enable_http2: true`):
  <https://raw.githubusercontent.com/searxng/searxng/master/searx/settings.yml>
- SearXNG limiter docs (Valkey required, `link_token`, `botdetection`, off by default unless `server.limiter: true`): <https://docs.searxng.org/admin/searx.limiter.html>
- SearXNG network files (`curl_cffi` impersonation `DEFAULT_IMPERSONATE = "chrome"` default, DDG overrides `firefox`): `searx/network/network.py` and
  `searx/network/client.py` on `master` (<https://github.com/searxng/searxng>)
- SearXNG issue #4824 (comments dated 2025-05 through 2026-03 read from API: `return42`, `useralias`, `yoshyv`, `kotaromiyasaka`, `ggfevans` VQD/UA/query test claim and
  dead branch link note, Lynx 401 observation, VQD short-lifetime hypothesis): <https://github.com/searxng/searxng/issues/4824>
- SearXNG PR #5931 (random UA/Accept/Accept-Language proposal, simultaneous-search blocks, author's follow-up retraction comment; closed unmerged): <https://github.com/searxng/searxng/pull/5931>
- `deedy5/ddgs` `ddgs/engines/duckduckgo.py`, `duckduckgo_images.py`, `utils.py` (`_extract_vqd` slices, headers, params, `s` offset 100) on `main`: <https://github.com/deedy5/ddgs>

Public Go projects and modules assessed:

- `karust/openserp` (`duckduckgo/search.go`, `url.go`, `selectors.go`, `parse_html.go`, `bing/url.go`, `bing/selectors.go`, `bing/parse_html.go`, `google/url.go`,
  `google/selectors.go`, `google/search_raw.go`, `core/http_client.go`, `core/circuit_breaker.go`, `core/captcha.go`, `core/browser/profile.go`,
  `core/browser/profile_coherence_test.go`, `core/wrapped_url.go`, `core/wrapped_url_resolve.go`, `go.mod`, `README.md` — MIT): <https://github.com/karust/openserp>
- `gocolly/colly` `colly.go`, `http_backend.go` (`LimitRule`, `Limit`), `extensions/random_user_agent.go` (2022 Chrome 102/Firefox 102 versions), `go.mod` (v1.2.0
  dependency inside v2) — Apache-2.0: <https://github.com/gocolly/colly>
- `Djarvur/ddg-search` `internal/search/client.go`, `search.go` (nested retry loops, 202/429/5xx/network rate-limit grouping, exponential + 500ms jitter ignoring
  Retry-After, `p` param on `/html`) — MIT: <https://github.com/Djarvur/ddg-search>
- `the-go-tool/websearch` `provider/unofficial_duckduckgo.go` (`.nav-link` next form input collection pagination) and `go.mod` (Go 1.14, goquery v1.5.1) — MIT:
  <https://github.com/the-go-tool/websearch>
- `Role1776/mcp-retrieval` `app/internal/adapter/web/search.go` and `app/go.mod` — MIT: <https://github.com/Role1776/mcp-retrieval>
- `free-llms-foundation/retrieval-go` `go.mod`, `impersonate.go` (`req/v3` + `uTLS` profiles Chrome 131/133) — MIT: <https://github.com/free-llms-foundation/retrieval-go>
- `imroc/req` `go.mod` (module `github.com/imroc/req/v3`, `go 1.25.0`, uTLS/brotli/compress/quic-go deps) — MIT: <https://github.com/imroc/req>
- `serpapi/google-search-results-golang` (`go.mod` stdlib-only, `go 1.17`, MIT, 80 stars): <https://github.com/serpapi/google-search-results-golang>
- Server-side CAPTCHA / PoW repos inspected via GitHub API and READMEs: <https://github.com/dchest/captcha> (MIT), <https://github.com/mojocn/base64Captcha> (licence
  `NOASSERTION` in metadata — flagged), <https://github.com/wenlng/go-captcha> (Apache-2.0), <https://github.com/PrivateCaptcha/PrivateCaptcha> (memory-hard/compute PoW
  claim in README; licence metadata `NOASSERTION`), <https://github.com/a-ve/wicketkeeper> (JWT challenges, Redis Bloom replay prevention in README; licence metadata
  `NOASSERTION`)
- `dop251/goja` (`runtime.go` `Interrupt`, `ClearInterrupt`, `SetMaxCallStackSize`, `RunProgram`; `go.mod` dependencies, Go 1.26.0, MIT): <https://github.com/dop251/goja>;
  `goja_nodejs` repo metadata (<https://github.com/dop251/goja_nodejs>)

CAPTCHA SDKs and browser anti-detect pages (evaluated for survey completeness only — excluded from implementation by O3/O5):

- 2Captcha Go SDK (<https://github.com/2captcha/2captcha-go>, MIT, stdlib-only `go.mod`, typed tasks, proxy-required DataDome/Imperva notes in README), 2Captcha Go docs
  <https://2captcha.com/lang/go> and pricing <https://2captcha.com/pricing> (reCAPTCHA v2 $1–$2.99, image $0.5–$1, Turnstile $1.45, reCAPTCHA v3 tiers $1.45/$2.99 as
  labelled, Arkose $1.45–$50, DataDome $1.45, Amazon $1.45, GeeTest $2.99, CaptchaFox $1.45 per 1,000)
- CapSolver Go SDK (<https://github.com/capsolver/capsolver-go>, BSD-2-Clause, stdlib-only `go.mod`, stringly `map[string]any` API, last push 2025-12-04), API docs <https://docs.capsolver.com/en/api/>
- CapMonster Cloud Go SDK (<https://github.com/CapMonsterCloud/capmonster-go-captcha-solver>, MIT, 7 stars)
- FlareSolverr (<https://github.com/FlareSolverr/FlareSolverr>, MIT, README CAPTCHA solvers status, session and UA-matching notes)
- Byparr (<https://github.com/ThePhaseless/Byparr>, GPL-3.0, non-guarantee note, IP-derived locale/timezone, Camoufox reference and baked browser)
- Camoufox / Camoucat (<https://github.com/daijro/camoufox>, MPL-2.0, C++ Firefox build and Python/TypeScript drivers), `nodriver`
  (<https://github.com/ultrafunkamsterdam/nodriver>, AGPL-3.0), `undetected-chromedriver` (<https://github.com/ultrafunkamsterdam/undetected-chromedriver>, GPL-3.0, last
  push 2025-07-05)
- Secondary anti-bot comparison/benchmarks (labelled secondary, not specs): <https://marqueedata.com/guide/anti-bot-vendors-compared.html>, <https://research.poh.org/bot-benchmarking-2026/>
- Vendor/commercial KPSDK explainers (labelled secondary — Kasada official docs URL fetched returned non-content stub):
  <https://nslsolver.com/blog/kasada-x-kpsdk-ct-cd-headers>, <https://hypersolutions.co/glossary/x-kpsdk-headers>

Generator repositories inspected locally (read-only; cited by repository and relative path per `AGENTS.md`):

- `acp-go-sdk2` at commit `a315363` (and `cmd/generate` last-touched commit `34ffa87`): `cmd/generate/go.mod`, `cmd/generate/main.go`, `cmd/generate/internal/load/load.go`,
  `cmd/generate/internal/model/{protocol.go,acp.go,keywords.go,validate.go,model.go}`, `cmd/generate/internal/emit/{file.go,types.go,decode.go}`, `LICENSE` (Apache-2.0),
  root `errors.go` (`ValidationError`, `ValidationRule` constants) and `connection.go:305-308` (`type validation struct`).
- `go-schemagen` at HEAD `5f91c74` with **uncommitted** working-tree files: `README.md`, `model/keywords.go` (untracked), `load/`, `emit/`, `output/` (untracked), and
  committed `docs/decisions/0001-MADR-shared-go-stdlib-schema-generator.md` (rows S24/S25, keyword lines 178/181, wider profile lines 352–355). Uncommitted files may change
  before any commit in that repo — re-verify against a tagged release at migration time.
- Cross-record references inside this repository (cite by full filename, never number alone per `AGENTS.md`):
  `0004-MADR-move-playwright-to-maintained-module.md`, `0011-MADR-close-the-buntdb-lock-before-tempdir-cleanup.md`,
  `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md`, `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`,
  `0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md`, `0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md`,
  `0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`, `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md`.
