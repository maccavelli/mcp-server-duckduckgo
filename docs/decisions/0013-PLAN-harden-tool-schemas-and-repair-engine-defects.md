---
status: "implemented"
date: 2026-11-29
associated-madr: "0013-MADR-harden-tool-schemas-and-repair-engine-defects.md"
---
# Implement the tool-schema hardening and engine-defect repair

Associated MADR: [0013-MADR-harden-tool-schemas-and-repair-engine-defects.md](0013-MADR-harden-tool-schemas-and-repair-engine-defects.md)

## Goal

The emitted MCP schemas state the constraints the handlers enforce (enum,
bounds, defaults, minLength); every success carries a text-content
fallback; the cookie jar does RFC 6265 domain/path matching; the 202
challenge reaches the Playwright path; retry loops close every body;
Playwright cookie sync keeps SameSite and expiry; `fetch_url` validates
the scheme; descriptions name the providers actually queried. Every
decided state-table row has a test that fails on the unfixed tree.

## Grounding Reference

Re-ground at HEAD before Phase 1 (the MADR cites `5215d42`):

* `internal/handler/search/tools.go:46-52` — `Input` struct, the
  `,enum=` tag suffix at line 50; `:63-112` — `Handle`, format default at
  `:68-73`, `default: // json` at `:109`; `:174-177` — `FetchURLInput`.
* `internal/handler/media/tools.go:40-45` — `MediaInput`, tag suffix at
  line 44; `:54-112` — `Handle` with the same shape.
* `internal/engine/web.go:61` — `!= 200` status gate; `:86` —
  `make([]models.SearchResult, 0, maxResults)`.
* `internal/engine/runner.go:126` — same capacity pattern.
* `internal/engine/client.go:113-155` — VQD retry loop, `if i < 2` body
  close at `:136-138`; `:127` — retry statuses (no 202).
* `internal/engine/fetch.go:73-107` — fetch retry loop, `if attempt < 2`
  at `:91-93`; `:74` — request built from raw URL; `:122-132` — challenge
  gate and Playwright fallback; `:126` — fabricated 200.
* `internal/engine/captcha.go:29-44` — `isJSONEndpointServingHTML`,
  `detectDDGChallenge`.
* `internal/engine/playwright.go:159-181` — cookie sync, SameSite forced
  Lax at `:176`, expiry dropped.
* `internal/store/cookies.go:93-138` — `SetCookies` (no domain
  validation); `:141-152` — `getCookieDomains`; `:157-193` — `Cookies`,
  `HasPrefix` path match at `:178`.
* `internal/store/useragent.go:163` — `BlacklistUA`, no production caller.
* `internal/store/health.go:50-56` — `RecordCAPTCHA`.
* `internal/models/models.go:44-59` — `ToMarkdown`, nil-Metadata deref
  at `:46`.
* SDK contracts: `go-sdk@v1.8.0/mcp/server.go` `AddTool`/`toolForErr`
  (schema inference, input validation, defaults, output validation,
  text fallback only when `res.Content == nil`);
  `mcplib@v1.6.0/hardened.go` L2 (sets `Content` to empty non-nil slice);
  `jsonschema-go@v0.4.3/jsonschema/infer.go` (tag is description only).
* Probe evidence and upstream research: the MADR's More Information.

## Prerequisites

* Owner approval of the MADR's state-table rulings. Granted 2026-11-29:
  "follow all recommendations, accept the MADR, approve the plan,
  proceed", with the Q6B amendment (publicsuffix, see the MADR's
  Amendment 2026-11-29).
* go1.27.4 toolchain; golangci-lint v2.15.0 at `$(go env GOPATH)/bin`.
* The suite is green at HEAD (windows run 2026-11-29, exit 0) — the red
  tests this plan adds are new assertions, not existing failures.
* No new dependency. `github.com/google/jsonschema-go` is already in the
  module graph (indirect); importing it directly moves it to the direct
  require block in the same commit as the first import, per CLAUDE.md.

## Phase 1 — schema contract and content fallback (handlers)

Scope: `internal/handler/search/tools.go`, `internal/handler/media/tools.go`,
a new shared schema helper (suggested `internal/util/schema.go`), tests in
both handler packages.

1. Re-ground the cited lines at HEAD; record any drift as a deviation
   before editing.
2. Write the red tests first: a schema test that registers each tool
   against `mcp.NewServer` and asserts the emitted `tools/list` entry
   (`format` enum, `max_results` min 1 / max 50, `query` minLength 1, no
   `,enum=` in any description, `Title` and `Annotations` present); a wire
   test (in-memory transport, as the probe used) asserting `format=yaml`
   and `max_results=51` are tool errors, omitted `max_results` reaches the
   engine as 5, and a `format=json` success has `content[0].Text` parsing
   equal to `structuredContent`. Run them; record the red output.
3. Strip the `,enum=…` suffix from both `Format` tags; the tag becomes a
   plain description.
4. Add the schema helper: derive with `jsonschema.For[In](nil)`, then set
   `Properties["format"].Enum = []any{"hybrid","json","markdown"}`,
   `Properties["max_results"].Minimum/Maximum = 1/50`,
   `Properties["max_results"].Default = 5`,
   `Properties["query"].MinLength = 1`. Pass the result as
   `mcp.Tool.InputSchema` (the SDK accepts `*jsonschema.Schema` directly).
   Do not set a `format` default — `DDG_DEFAULT_FORMAT` keeps precedence
   (MADR row 1). Keep the handler `<= 0` guard as defence.
5. In both `Handle` methods, on the `json` and `hybrid` paths, marshal the
   response and set `Content: []mcp.Content{&mcp.TextContent{Text: …}}`
   explicitly (mcplib L2 pre-empts the SDK fallback). On marshal error,
   return a tool error via `SetError`.
6. `FetchURLInput`: validate `url` parses with scheme http/https in
   `FetchURLTool.Handle` before calling the engine; reject with a clear
   tool error. (Engine-side validation is Phase 3; the handler check is
   the contract surface.)
7. Set `Title` and `Annotations{ReadOnlyHint: true, OpenWorldHint: true,
   DestructiveHint: false, IdempotentHint: false}` on all six tool
   registrations.
8. Rewrite the six descriptions: keep `[DIRECTIVE: …] … Keywords: …`;
   name Google/Bing fan-out for web/news/images/videos, the Open Library
   50 cap for books, the scheme restriction for fetch_url, and the
   max_results ceiling. Update `docs/guides/mcp-tools.md` in the same
   commit (it quotes the descriptions verbatim).
9. Exit criterion: the Phase 1 tests are green; `make pre-add-check
   FILES="…"` passes; no engine/store file touched.

## Phase 2 — cookie jar RFC 6265 correctness (store)

Scope: `internal/store/cookies.go`, `internal/store/cookies_test.go`.

1. Red tests: `Domain=duckduckgo.com` set from `evil.example` is refused;
   `Domain=com` refused (minimal rule: reject a domain attribute with
   fewer than two labels, and reject when the request host does not
   domain-match the attribute); path `/fo` does not match request `/foo`,
   `/foo` matches `/foo` and `/foo/bar`; host-only cookies still work.
   Run; record red.
2. `SetCookies`: validate each cookie's Domain against `u.Hostname()`
   per RFC 6265 §5.3 (attribute must domain-match the request host;
   strip a leading dot; refuse public-suffix attributes via
   `golang.org/x/net/publicsuffix` — MADR Amendment 2026-11-29, Q6B;
   the package is part of the already-required x/net module).
   Refused cookies are logged at debug and dropped.
3. `Cookies`: replace `HasPrefix` with the RFC 6265 §5.1.4 path-match
   (equal, or prefix ending at a `/` boundary, or cookie path ends `/`).
4. Exit criterion: new tests green; existing cookie tests green; no
   engine file touched.

## Phase 3 — challenge detection, retry hygiene, fetch fidelity (engine)

Scope: `internal/engine/{web,client,fetch,captcha,playwright}.go`,
`internal/models/models.go`, engine tests.

1. Red tests: 202 + anomaly-modal from the HTML endpoint classifies as
   challenge and takes the (mocked) Playwright seam; counting-closer
   asserts bodies closed on every retry attempt including the last;
   `file://`/scheme-less URL rejected before any request; redirect
   fixture asserts `FetchedContent.URL` is the final URL; `y.js` ad href
   dropped by the web parser; zero-value `SearchResponse.ToMarkdown`
   renders without panic; cookie-sync mapping keeps SameSite=None and
   converts playwright expiry seconds. Run; record red.
2. `detectDDGChallenge`/`ddgWebSearch`: treat HTTP 202 with a challenge
   body as `ErrCAPTCHADetected` (record CAPTCHA, Playwright path), not a
   generic status error. `getVQD`: accept a 202 body that still carries a
   vqd token (the live probe shows it does); keep the 429/503/403 retries.
3. Close the response body on every retry iteration in both loops
   (remove the `if i < 2` / `if attempt < 2` guards); honour `Retry-After`
   seconds when present, capped at the remaining context deadline.
4. `FetchContent`: validate scheme http/https before building the
   request; report `resp.Request.URL.String()` as the final URL; after a
   successful Playwright fetch, drop the stale `Content-Length` header.
5. Playwright cookie sync: map `c.SameSite` faithfully (None/Strict/Lax),
   convert `c.Expires` (float unix seconds, -1 = session) to
   `http.Cookie.Expires`. Extract the mapping into a named function so
   the test needs no browser.
6. `ddgWebSearch`: skip hrefs beginning `https://duckduckgo.com/y.js?`.
7. `models.ToMarkdown` (both variants): guard nil Metadata.
8. Exit criterion: new tests green; existing engine tests green; the
   0012 shape tests unchanged and green.

## Phase 4 — UA feedback loop and fences

Scope: `internal/store/health.go`, `internal/engine/captcha.go` callers,
store tests; then the full gate.

1. Red test: `RecordCAPTCHA` blacklists the UA currently active for that
   provider (the engine passes the UA it used; store test pins the
   wiring). Run; record red.
2. Wire `BlacklistUA` into the CAPTCHA recording path (engine callers
   pass `e.store.GetUA(provider)`'s current value; the store method
   signature may gain the UA parameter — keep it backward compatible for
   existing callers or update them all in this phase).
3. Full suite through `run-on-host --need any` (windows or linux winner);
   then `run-on-host --need linux` for the cross-GOOS check, since
   Phase 2/3 touch path and URL handling. Record both outputs.
4. `make check-records markdownlint`; `make pre-add-check` on every
   touched Go file; `docs/README.md` rows for 0013 present.
5. Exit criterion: every decided row has a green test; both GOOS suites
   exit 0; gates pass; execution record written below with the actual
   outputs.

## Verification

* Per-phase red→green evidence recorded in the execution record (the
  failing output before the fix, the passing output after).
* `go test ./...` on two GOOS (windows/amd64 and linux/amd64) through the
  dev-host fleet, exit 0.
* `make check-records` and `make markdownlint` exit 0.
* `make pre-add-check FILES="…"` exit 0 for the touched files.
* The schema probe's assertions live on as handler tests (the scratch
  probe itself is not committed).

## Rollback

Each phase is one commit (or a small series). Revert the phase commit;
no data migration, no config change, no protocol-version change. The
BuntDB file format is untouched — Phase 2 changes which cookies are
stored, not how; a reverted Phase 2 simply resumes the old matching.
Schema changes are wire-visible: a client that relied on `format=yaml`
being silently accepted would break, which is the intended contract
repair, and rollback restores it.

## Completion Criteria

1. Every `decided` state-table row in the MADR maps to a named test that
   is green, and that test was shown red on the unfixed tree.
2. Both GOOS suite runs exit 0; gates pass; `docs/README.md` and
   `docs/guides/mcp-tools.md` updated in the same change series.
3. The MADR status moves to `accepted` with the owner's rulings recorded
   as rows; this plan's status moves to `implemented` only when every
   criterion above is met.
4. No new dependency beyond promoting the existing indirect
   `jsonschema-go` to direct.

## Execution record

### 2026-11-29 — approval

The owner ruled: follow all recommendations (Q1A–Q5A, Q6B, Q7A–Q14A),
accept the MADR, approve the PLAN, proceed. The MADR moved to `accepted`
with the Q6B amendment recorded. Phase execution entries follow below
as each phase lands.

### 2026-11-29 — Phase 1, pass 1

Re-grounded at `5215d42` (branch `feature/harden-schemas-engine-defects`);
all cited lines matched. Work landed on the feature branch because HEAD
was `main` and the branch gate requires per-turn authorization for a
protected branch; no commit has been made (the owner said proceed, not
commit).

Red first: the new contract tests failed on the unfixed handlers:

```text
--- FAIL: TestWireInvalidFormatRejected: format=yaml accepted; expected a tool error
--- FAIL: TestWireMaxResultsBounds: max_results=51 accepted; expected a tool error
--- FAIL: TestWireJSONContentFallback/json: content empty; text-only clients see nothing
--- FAIL: TestWireEmptyQueryRejected: empty query accepted; expected a tool error
--- FAIL: TestMediaToolSchemaContract/images: format enum missing: <nil>
FAIL github.com/maccavelli/mcp-server-duckduckgo/internal/handler/search
FAIL github.com/maccavelli/mcp-server-duckduckgo/internal/handler/media
```

Deviation, same date: the plan's test sketch assumed
`ToolAnnotations.ReadOnlyHint` was `*bool`; in go-sdk v1.8.0 it is a
plain `bool` (`OpenWorldHint` and `DestructiveHint` are `*bool`). The
tests were corrected before the red run; no behaviour change.

Changes: `internal/util/schema.go` (new: `SearchInputSchema`,
`FetchURLSchema`, `MustSchema`, `OpenWorldAnnotations`,
`ValidateFetchURL`, `JSONTextResult`); both handlers strip the inert
`,enum=` tag suffix, pass the derived schema with enum/bounds/default/
minLength, set Title and annotations, trim-and-reject whitespace
queries, and return the JSON text fallback via `JSONTextResult`;
`fetch_url` validates the scheme in the handler; all six descriptions
rewritten to name the providers actually queried. `go.mod`:
`jsonschema-go` promoted from indirect to direct (same version, same
commit as the first import, per CLAUDE.md). `docs/guides/mcp-tools.md`
updated in the same change.

Green: `go test ./internal/util ./internal/handler/...` — four packages
`ok`. `GO_PRECHECK_SKIP_VULN=1 make pre-add-check FILES="…6 files…"` —
`6 file(s) clean (gofmt, golangci-lint, go vet, go test)`. `make vuln`
run separately: `No vulnerabilities found.` No engine or store file was
touched in this phase.

### 2026-11-29 — Phase 2, pass 1

Red first: the new RFC 6265 tests failed on the unfixed jar:

```text
--- FAIL: TestJarRejectsForeignDomain: evil.example planted a duckduckgo.com cookie
--- FAIL: TestJarRejectsPublicSuffixDomain: Domain=co.uk cookie was stored and served
--- FAIL: TestJarPathBoundary: /fo matched /foo; prefix match is not path-match
FAIL github.com/maccavelli/mcp-server-duckduckgo/internal/store
```

Changes in `internal/store/cookies.go`: `acceptableCookieDomain`
(RFC 6265 §5.3 domain-match plus `golang.org/x/net/publicsuffix` refusal,
per the Q6B amendment — x/net already required, no go.mod change);
`pathMatch` (§5.1.4 boundary match) replaces `HasPrefix`; host-only
cookies are keyed with an `@` marker so they are served only to the
exact host, domain cookies under the stripped attribute domain.
`getCookieDomains` gains the `@`-marked exact-host entry; the existing
`TestGetCookieDomains` expectation was updated for the new key shape
(deviation: the plan did not name this test; the key-shape change is
required by the host-only scoping row, and the dotted legacy variants
are kept so entries written by older versions still match).

Green: `go test ./internal/store ./internal/engine` — both `ok`
(engine 14.298s, no regression from the jar change).
`GO_PRECHECK_SKIP_VULN=1 make pre-add-check FILES="…3 files…"` —
`3 file(s) clean`. No engine file was touched in this phase.

### 2026-11-29 — Phase 3, pass 1

Red first: the new hardening tests failed on the unfixed engine:

```text
--- FAIL: TestDDGWebSearch202Challenge: 202 challenge not handled: ddg web search failed with status 202
--- FAIL: TestGetVQD202WithToken: a 202 body with a token is usable
--- FAIL: TestFetchRetryClosesEveryBody: bodies closed=2, want 3 (one per attempt)
--- FAIL: TestVQDRetryClosesEveryBody: bodies closed=2, want 3
--- FAIL: TestFetchContentRejectsScheme: request built for invalid scheme: file:///etc/passwd
--- FAIL: TestFetchContentReportsFinalURL: URL="…/start", want final "…/final"
--- FAIL: TestDDGWebSearchFiltersAdLinks: ad link not filtered
--- FAIL: TestToMarkdownNilMetadata: panic (nil Metadata)
FAIL github.com/maccavelli/mcp-server-duckduckgo/internal/engine
```

Deviation, same date: the red run of `TestFetchPlaywrightFullBodyExtracted`
reached the real `fetchWithPlaywright` (the seam did not exist yet) and
fetched example.com over the network. The seam
(`SearchEngine.playwrightFetch` + `browserFetch`) was added first so no
test launches a browser or touches the network; the plan's step order
(seam after red) was inverted for this test. Also: the counting closer
was made idempotent (real bodies are), and the full-body assertion
allows the extractor's whitespace collapse (±10 chars).

Changes: `web.go` classifies 202+challenge as CAPTCHA and takes the
browser seam, filters `y.js` ad hrefs; `client.go` gains the seam, closes
every retry body, accepts a 202 homepage body that carries a vqd token,
and moves the status check after extraction; `fetch.go` validates the
scheme via `util.ValidateFetchURL`, closes every retry body, honours
Retry-After via `retryDelay` (new in `http_helpers.go`, capped at the
context deadline), reports `resp.Request.URL`, drops the stale
Content-Length after a browser fetch; `playwright.go` extracts
`mapPlaywrightCookie` (SameSite faithful, expiry seconds converted);
`models.go` guards nil Metadata in both ToMarkdown variants.

Green: `go test ./internal/engine ./internal/models ./internal/handler/...
./internal/util ./internal/store` — all `ok` (engine 19.371s; the 0012
shape tests unchanged and green). `GO_PRECHECK_SKIP_VULN=1 make
pre-add-check FILES="…7 files…"` — `7 file(s) clean` (one revive
context-as-argument finding fixed before the pass).

### 2026-11-29 — Phase 4, pass 1

Red first: `TestRecordCAPTCHABlacklistsCurrentUA` failed on the unfixed
store (`the challenged UA was not blacklisted`).

Deviation, same date: the first wiring looked up the current UA by the
health provider name inside `RecordCAPTCHA`. The health key
("DuckDuckGo") and the UA rotation key (the request hostname,
"html.duckduckgo.com") are different namespaces, so that lookup would
miss in production. The signature became
`RecordCAPTCHA(provider, ua string)`; the engine callers pass the UA via
a new `SearchEngine.recordCAPTCHA(provider, host)` helper that resolves
`GetUA(host)`. All eight call sites updated; the existing
`TestHealthTracking` call updated to the two-argument form (empty UA).
The plan's "keep it backward compatible or update them all" clause took
the update-them-all branch.

Green: `go test ./internal/store ./internal/engine` — both `ok`.
`GO_PRECHECK_SKIP_VULN=1 make pre-add-check FILES="…12 files…"` —
`12 file(s) clean`.

Cross-GOOS suites, both exit 0, eleven packages `ok` each:

```text
run-on-host --need any  → mac420-laptop (windows/amd64), elapsed 21s,
  internal/engine 18.830s, internal/store 0.051s
run-on-host --need linux → wonder (linux/amd64), elapsed 54s,
  internal/engine 18.337s, internal/store 0.056s
```

Full gates on the session host: `make mod-check` (all modules verified),
`make fmt-check`, `make vet`, `make lint` (0 issues), `make vuln` (No
vulnerabilities found), `check_records.py --check-all` exit 0,
`markdownlint-cli2` 0 issues in 48 files, disclosure scan 127 files
0 findings.
