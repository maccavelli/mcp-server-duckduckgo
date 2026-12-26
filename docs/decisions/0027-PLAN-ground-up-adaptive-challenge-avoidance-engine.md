---
status: proposed
date: 2026-12-26
associated-madr: "0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md"
---

# Implement the ground-up adaptive challenge-avoidance engine

Associated MADR: [0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md](0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md)

## Goal

Implement, on the MADR's named boundaries, a pure-Go L1 engine whose schema-driven, avoidance-first design replaces the legacy scraping code behind the seven MCP tools. Done means: the engine builds from `provider-spec.schema.json`-derived structs, the legacy provider/cookie/UA/VQD code is deleted with no browser path (0026), all state-table rows pass their pinning tests, and `go test ./...`, the fleet suite, and the release-target builds are green.

This PLAN depends on `0026-MADR-challenge-engine-l1-scope-and-browser-removal.md` being accepted and its PLAN executed first (or at minimum approved as the first phase), because this plan assumes a tree with no browser dependency and no Playwright browser code. If 0026 has not executed, stop and sequence it first; do not rebase this plan on a tree that still contains Playwright.

## Scope

**In scope (files and packages to create, change or delete)**

* New packages: `internal/specgen/{cmd/specgen,load,model,emit,output,util}` (+ `PROVENANCE.json`, `NOTICE`, `LICENSE`), `internal/engine/spec/` (`schema/provider-spec.schema.json`, `providers/*.json`, `profiles.json`, `doc.go`, `specs.go`, `types_gen.go`, `constants_gen.go`, `runtime_validate.go`), `internal/engine/adaptive/` (`engine.go`, `doer.go`, `classify.go`, `status.go`, `backoff.go`, `limiter.go`, `breaker.go`, `tokens.go`, `cookies.go`, `forms.go`, `refresh.go`, `unwrap.go`, `pow.go`, `svgcaptcha.go`, `profile.go`, `lanes.go`, `endpoints.go`, `policy.go`, `state.go`, `metrics.go`).
* `internal/models/fetched_content.go` (new; move `FetchedContent`/`FetchOutcome`/`FetchOK`/`FetchEmpty`/`FetchTruncated` from `internal/engine/fetch.go` unchanged); thin type aliases left in legacy `internal/engine` during migration, removed at staged deletion (below).
* `internal/handler/search/tools.go` (Engine interface `NewsSearch` returns `([]models.SearchResult, string, error)`; `Tool.SearchFunc` gains the `string` endpoint return; news tool keeps `Endpoint` set from the engine value; tool description updated to Bing News RSS fallback) and `internal/handler/media/tools.go` only if shared helpers change; `internal/handler/contract_test.go` fakes updated to the new `NewsSearch` signature.
* `internal/models/models.go`: `SearchResponse.ToMarkdown` gains the `(news via <endpoint>)` line only when `endpoint` is non-empty and news (per `0020` row B13); no other fields or shapes change.
* `internal/engine` legacy files deleted at final stage: `client.go`, `web.go`, `image.go`, `news.go`, `video.go`, `google.go`, `bing.go`, `bing_web.go`, `books.go`, `runner.go`, `http_helpers.go`, `captcha.go`, `fetch.go` (only after the `FetchedContent` move and a compatibility shim have all callers off it), and the temporary aliases once references migrate; in `internal/store`: `cookies.go`, `useragent.go`, the UA-blacklist part of `health.go`, and `vqd.go`; `store.go` stays for open/close/lock.
* * `cmd/mcp-server-duckduckgo/serve.go` switches construction to `adaptive.New` and drops `SeedUAPool()`.
* `docs/architecture.md`, `docs/guides/mcp-tools.md`, `docs/guides/developing.md` (legacy engine references), `docs/README.md` (PLAN row), and the record amendments in Phase 6/8 below.
* `docs/decisions/0020-…md` (amendment row O1b scope note), `docs/decisions/0012-…md`, `docs/decisions/0013-…md`, `docs/decisions/0017-…md` (amendment notes), `docs/decisions/0015-…md` and `0016-…md` (read-only references; no text changes expected; any unavoidable touch is flagged to the owner).

**Out of scope**

* Any `goja` module, TLS-fingerprint module, or other new dependency (deferred by `0027` / R8). `specgen` copies stdlib-only acp-go-sdk2 code; that is the only vendored source and is covered by `PROVENANCE.json`.
* `0020`'s go-schemagen tool-schema pipeline and `search_news.input.json` migration; `0027` delivers the news **engine** half of `0020` only.
* Live calls to DuckDuckGo/Bing/Open Library outside the opt-in live test; CI performs none.
* Changing tool schemas, `format` behaviour, or the JSON shape of `models.SearchResponse` beyond the single news attribution line.
* Release cutting, tagging, release notes, or CI workflow edits.
* Root `LICENSE` (R11b); `specgen` carries its own `LICENSE` and `NOTICE` only.
* `0026`'s browser removal work; this PLAN assumes it is already executed.

**Forbidden at all times**

* Any `HTTPDoer` that bypasses the injected SSRF guard or redirect budget.
* Raw query strings, tokens, cookies, `Authorization`, `x-apikey` or request bodies in logs, BuntDB `s2:decision` records, `s2:tokenstats`, or BuntDB keys.
* `go` module additions without the dependency rule satisfied; `go.mod` `go` line changes; `git commit`, `push`, tag, or history rewrite without the owner's explicit instruction.
* The legacy `NewSearchEngine` path surviving past Phase 7 — partial migration is permitted only inside Phases 1–6 and only behind the unchanged handler contract.
* Weakening any existing test to make it pass. Every changed assertion must be shown, in the execution record, to be the one the MADR pre-authorised.

## Grounding Reference

* MADR `0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md`, especially sections D1–D13, the state table (`ST01`–`ST25`), and "Cross-record amendments". Line anchors in prose are `ee8380a`-relative; re-anchor by match, not by remembered line number, at Phase 0.
* Owner rules: `0025` section 1 (O1–O8), section 17.1 (R1–R11); `0026` execution must precede; accepted `0012`, `0015`, `0016`, `0020` rows (news attribution B13, fallback B15–B22, B-BUD, B6–B14, B1–B5); `0011` (close before `t.TempDir` cleanup); `0020` B-row authorities govern news over this record wherever they conflict (they are incorporated, not overridden).
* Verified at `ee8380a`: `internal/engine/news.go:34-51,139`; `internal/handler/search/tools.go:13-16,22,136-145,168-181`; `internal/models/models.go:57-112`; `internal/engine/client.go:22-28,55-153`; `internal/engine/captcha.go:37`; `internal/util/schema.go:69-81`; `internal/store/*`; `internal/models/models.go:111-116` (`ToMarkdown` has no news attribution line today). `0013-MADR` defect list; `0012-MADR` accepted rows; `0012` and `0020` amend `ToMarkdown` for news via B13.

## Prerequisites

1. Owner has **accepted** `0026` and `0027` and approved this PLAN (`proceed` or a named list of phases). Until then nothing in the phases may run.
2. `git status --short` recorded; expected pre-existing entries only: untracked `0024-REPORT` / `0025-REPORT`, modified `docs/README.md`, untracked `0026` pair and this PLAN once written. Anything else: stop and ask.
3. `go`, `git`, `python3` available; `python3 scripts/check_records.py --check-all` exits 0 before Phase 1.
4. Fleet host available for heavy runs (`available-dev-hosts`): `go test ./...` (`-count=1`), any `-race` run, and Linux binary build/smoke go through `run-on-host --need linux` (or `--need any` picking a suitable host). Single-package loops may stay on this host.
5. Vulnerability gate `make vuln` needs network access to the vuln DB; if unavailable, record as skipped, never as passed.
6. Resolve `ST20` before Phase 8's fetch cut-over: owner picks `robots_policy` for `fetch_url` (`respect` or `record_only`). Phase 1–7 may proceed; the row is marked open in the execution record until then and Phase 8 (cut-over) must not proceed without it.

## Implementation Steps

Each phase lists its files, its assertions (failing-then-passing or gate output), and an exit criterion. Tests are written **with** the code they pin, never after the fact, except where a phase explicitly marks a plant run.

### Phase 0 — Baseline and protection

1. Record: `git rev-parse HEAD`, `go version`, host platform, `git ls-files | wc -l`, `go list -m all | wc -l`, `go test ./... 2>&1 | tail -1`. Save output to execution record.
2. Verify `go.mod` still lists **no** `go-rod`, `playwright` or `ysmood` (post-`0026`), and that `github.com/spf13/viper` etc. unchanged. If `0026` is not yet executed, stop.
3. Branchless execution in the working tree is acceptable only if the owner authorised working directly; otherwise create nothing. Do not commit yet.

Exit: baseline recorded; owner approvals on file as words in the transcript.

### Phase 1 — Module and package scaffolding (no behaviour change)

1. Move `FetchedContent`, `FetchOutcome`, `FetchOK`, `FetchEmpty`, `FetchTruncated` to `internal/models/fetched_content.go` verbatim (field tags, 15,000-rune `maxContentRunes` const moves with them). Leave `type FetchedContent = models.FetchedContent`, `type FetchOutcome = models.FetchOutcome`, and the three outcome constants aliased in `internal/engine` so all current call sites compile unchanged.
2. Create `internal/engine/adaptive` and `internal/engine/spec` packages with doc.go describing boundaries; add `internal/engine/adaptive/deps.go` with interfaces only (`HTTPDoer`, `Clock`, `RNG`, `StateStore` skeletons) compiling against stdlib + existing deps. No logic yet; `go build ./...` stays green.
3. Confirm `internal/handler/contract_test.go` compiles and passes unchanged after steps 1–2.

Exit: `go build ./...`, `go test ./internal/...` green; no behaviour change observable.

### Phase 2 — Spec generator and schema (MADR D3, D4)

1. Vendor `acp-go-sdk2/cmd/generate` at commit `a315363` (directory last touched `34ffa87`) into `internal/specgen`: `internal/specgen/{load,model,emit,output,util}` with `cmd/specgen/main.go`; copy file headers; write `internal/specgen/LICENSE` (Apache-2.0 text) and `NOTICE`; generate `PROVENANCE.json` with pinned commit, file list with SHA-256 (computed at copy time) and the adaptation list exactly as MADR D3 enumerates; keep `GeneratedHeader` unchanged; implement `RenderWith`, `DataOnly`, `LoadSingleSchema` (in-memory `Meta`), `-schema`, `-out`, `-pkg`, `-check`.
2. Write `internal/engine/spec/schema/provider-spec.schema.json` in the `$defs` style using only the allowed keywords (MADR D3 list; `pattern`, `maxLength`, `if/then/else`, `minItems != 1` are absent). Root is `$ref: #/$defs/ProviderSpec`. Include `OriginProvenance` note inside `PROVENANCE.json`/schema description as needed to recall its origin — not required to be pretty, not required to be invisible.
3. `internal/engine/spec/doc.go` with the `//go:generate` directive; `specs.go` with `LoadProviderSpec` (Step A duplicate-key scan, Step B exact-key validation, generated decode + `Validate()`, then `ValidateSemantics()`), compiled-matchers cache, `SpecVersion` constant, source-embedded `go:embed` of `providers/*.json` and `profiles.json`.
4. Generator plants executed in a scratch copy (never in-tree): `default+required` field; unknown key `max_diffculty_hex`; duplicate JSON key; `if`/`then` keyword presence; shadowed rule pair in a test spec; bad token regex without group; cyclic `token.from_step`. Every one must fail with the named error and nonzero exit; capture outputs in the execution record.
5. Unit tests: determinism (two generations byte-identical into separate temp dirs), `-check` fails on one-byte edit and exits 0 in sync, 25+ mutation fixtures from MADR D4 including `minLength`/`minimum` boundary flip, `minItems` >1 rejection, empty `enum`, undeclared `pattern` keyword rejection at load, schema well-formedness (`jsonschema` meta validation is acceptable here since spec-authoring is offline tooling, not runtime dependency).
6. `TestSchemaGenerationDeterministic`, `TestSpecGenerationMatchesCommittedFiles` (drift), `TestUnsupportedSchemaKeywordsFailGeneration`, `TestSchemaLinterDefaultRequiredAndBannedKeywords` (or equivalent names) committed.

Exit: schema + generator compile; `go generate ./internal/engine/spec` is a no-op against committed output; the Phase 2 plants (step 4) all verified positive; `go test ./internal/specgen/... ./internal/engine/spec` green.

### Phase 3 — Provider specs, profiles, classifier (MADR D5, D6, D9)

1. Write `duckduckgo.json` with: `ddg_js_root` (`internal_only: true`), `ddg_html_sub`, `ddg_html_root`, `ddg_lite_sub`, `ddg_lite_root`, `ddg_images`, `ddg_news`, `ddg_videos`, `duckduckgo.com` `robots_policy: record_only` per resolved R5, `bang_policy: quote_literal`, token specs for `vqd` (extracted by DOM `input[name=vqd]` first, then `link#deep_preload_link` `url.Parse` query, then bounded regexes — each a `TokenSpec.Extract` entry checked by `ValidateSemantics` for RE2 and ≥1 capture group), media JSON parsers with typed err paths for `text/html` challenge, ad-strip rules for `y.js`, pagination parameter maps, and per-endpoint `Sec-Fetch-Mode`/`Accept` headers. No VQD value is committed; only `4-FIXTURE-0001`-style placeholders permitted in testdata.
2. Write `google.json` (web/images/videos; `tbm` omitted when empty; modern result containers; ad URL rules for `/aclk`; `/sorry/` and `enablejs` classification rules; `google_news_html` disabled spec entry or omitted entirely — preferred omitted, since `0020` removed Google News), `bing.json` (`bing_web` with `#b_results > li.b_algo` and `ck/a` unwrapper; `bing_images` with `a.iusc` `m` JSON; `bing_news_rss` per `0020` rows B1–B14: `format=rss`, `setlang=en-US`, `sortby=date`, stable app UA, `Jar = nil` → `cookie_jar_policy: none`, 1 MiB body cap, 100 item cap, 3-redirect `https` `www.bing.com|bing.com` only, namespace-local-name XML parsing fixture set using the `0020` probes' shape, `ErrBingNewsFormat` / `ErrBingNewsUnavailable` semantics, no retry, no 429 retry, shared `bing.com` escalating cooldown group), and `openlibrary.json` (1 rps default / 3 rps with `OPENLIBRARY_CONTACT`, frozen `fields` projection, zero-results empty-docs path).
3. `profiles.json`: coherence-checked catalog (families `chromium`/`firefox`/`safari`), `Sec-CH-UA*` computed from attributes, `ValidateProfiles` rejects major-mismatch, `Brave/` token in desktop UA, `Thorium/` token, wrong platform and missing `Mobile` token for `mobile: true`. Profiles carry `read_on` provenance. No `Thorium` entries.
4. Classifier and status layer (`classify.go`, `status.go`): two-stage classifier (headers/status/final-URL pass before bounded body scan), ordered `status_rules` per provider with the `0025` §10.3 Web IQ-style overrides expressed as spec, global default table implementing: provider-scoped 401/403/404/405/406/410/415/421/428/429/500/501/502/502/503/504/505 rules, AIMD-able 429 handling, and `unknown_http_error` bucket with `no immediate retry`. Bare DDG `Please try again` is banned (load-time lint plus classifier golden). Google `/sorry/` → challenge; `enablejs` → soft_block; DDG `202` + anomaly body → `challenge`/`ddg_anomaly`; media JSON endpoints with `text/html` → challenge before parse. `embedded_widget_observed` for non-blocking `.cf-turnstile` (observation event, never a block).
5. Golden fixtures: minimal hand-authored HTML/JSON (anomaly modal, noscript page, `/sorry/` redirect target marker, consent page, SVG `<text>` arithmetic, JS shell with `vqd` and zero cards, DDG ad `/y.js`, Bing `ck/a` wrapper incl. bad base64/`javascript:` payloads, Bing RSS with two namespace URIs, DDG native no-results page). No copyrighted page dumps. VQD-like placeholders only. Tests: classification goldens per challenge class, two-stage ordering (header `cf-mitigated` wins), soft_block, non-blocking Turnstile observed but `fetch` proceeds via normal parse, shadow-rule linter fixture, VQD extraction from each of the three sources plus `4-FIXTURE` rejection lengths.

Exit: all four provider specs and `profiles.json` pass `LoadProviderSpec`; classifier goldens pass; `go test ./internal/engine/spec ./internal/engine/spec/testdata/...` green (packages as laid out).

### Phase 4 — State store, lanes, limiter, breaker, backoff (MADR D7, D9, D11)

1. `state.go`: typed `StateStore` wrapping `*buntdb.DB`, or an in-memory implementation for tests; namespaces `s2:`; fixed/sliding TTL table exactly as the MADR enumerates; sharded in-memory mirrors only for cookie jars and limiter checkpoints; no raw `tx.Get/Set` outside this file; `s2:decision` ring with 2000-per-provider/5000-total pruning on insert cadence (checked per 200 inserts), batched flush ≥20 events or every 2s; `s2:tokenstats` windowed counters; `s2:token` TTL stored set at acquisition (never extended); `s2:flowurl` stores non-token params only; `s2:backoff` authoritative `until_ms` recheck-on-read.
2. `limiter.go` (shared `duckduckgo` group; `google`, `bing` sharing `bing.com` group per `0020` B21 escalation 5/10/20/40/60 min cap 1h with `Retry-After`-longer honoring; `openlibrary` group 1/s or 3/s by `OPENLIBRARY_CONTACT` presence; per-spec overrides via `limits`), AIMD per MADR D7 with floor `0.25` rps DDG, additive increase `+min(0.1, 0.1·rps)` after 20 consecutive clean `ok`, `s2:limiter` checkpoint each 60 s and on decrease; concurrency gate via mutex/notify (`SetTarget` broadcast) — not a channel-capacity trick.
3. `breaker.go` per `provider` and `endpoint` with single half-open probe admission (mutex-guarded CAS; 50-goroutine test proves ≤1 `Do`), counters feed `s2:breaker` transitions only; no per-request DB writes.
4. `backoff.go`: `ParseServerRetry` handling delta-seconds, HTTP-date, Brave `X-RateLimit-*` (skip `limit=0` windows, org window), draft `RateLimit` minimal parser, JSON `retryAfter` (Go duration and RFC3339), invalid → local backoff + `retry_after_parse_failed` log. Persist `until_ms`; `RetryAfterBudgetExceeded` outcome returns without sleeping beyond inline cap 2000 ms.
5. `lanes.go`, `profile.go`: eligibility filter (`cooldown`, profile challenge EWMA `> 0.7` skip until `cooldown_until_ms`), shuffle bag persisted at `s2:profilebag` (cap 256, atomic `Update` draw, TTL 24h sliding), lane allocation (`s2:lane`, `s2:sessprov`, `s2:lanelease` for ring mode), adaptive state machine per D9 (R1 exact: 2 blocks → fresh lane, ≤1 persona switch/call, 2 fresh sticky-lane blocks → `per_search_trial`, suppressed under `egress_suspected`; 3 clean successes → sticky; 12 trial searches → `per_search_rest` 30 min), shuffle-bag non-duplication test across 20 goroutines with race detector, and three-axis evidence counters (`profile`, `endpoint`, `egress`) in `s2:sessprov`.
6. `cookies.go`: per-lane in-memory jar mirror synced from `s2:cookie:p` on lane creation; RFC 6265 correctness (path in key, default path, `Max-Age` precedence, host-only flag, longest-path/earliest-set sort, public-suffix rejection, `Secure` on http=reject where spec says so, Positive Max-Age clamp to 24h before `time.Duration` multiply). Session cookies never touch BuntDB (memory map keyed by `jar_id`, dropped on process exit). `0011` close-ordering honored in tests (`t.Cleanup(func(){ s.Close() })` before `t.TempDir` returns... concretely: always close `Store` in cleanup before any temp dir teardown assertion).
7. Fuzz + property tests: `FuzzCookieJarAgainstStdlib` (oracle `net/http/cookiejar` with `publicsuffix.List`, 50 ops per input, only cookies with lifetime < 24h compared), `FuzzChallengeClassifierAndTokenExtractor` (random status/headers/body ≤ 4 KiB; deterministic output; VQD matches the spec regex or absent), `FuzzURLUnwrap` (never returns non-http(s) and never `javascript:`/`data:`), `FuzzArithmeticAndRefreshParsersNeverPanic` (SVG evaluator and refresh parser, ≤200 runes, depth ≤8). Seed corpus lives under `internal/engine/adaptive/testdata/fuzz`.

Exit: `go test -race -run 'Lane|Bag|Breaker|Limiter|Cookie|Token|Backoff' ./internal/engine/adaptive/...` green locally; full fuzz corpora run in CI/fleet for short budgets; state invariants checked with `:memory:` BuntDB and temp-dir stores.

### Phase 5 — Request execution and bounded actions (MADR D6, D8, D12)

1. `engine.go` orchestration: build per-call `Budget{MaxRequestsTotal:6, MaxRetriesSameEndpoint:1, MaxFormResubmits:1, MaxPersonaSwitches:1, MaxEndpointPivots:2, MaxRefreshHops:3, MaxTokenRefreshes:1}` carried in `context.Context` value; every `HTTPDoer.Do` call decrements atomically first; `CheckRedirect` budgets hops too (loops stop at `MaxRequestsTotal`, `ErrBudgetExhausted` outcome); one outer `context.WithTimeout` per tool call (news: per D5's B-BUD), `http.Client.Timeout = 0` on the shared client, per-step deadlines derived from remaining ctx.
2. `endpoints.go` per D10: utility score `50·success_ewma + 30·(1-challenge_ewma) + 15·latency_factor + param_fit_bonus + prior_rank_bonus − cooldown_penalty`, cold priors 0.7/0.0/1000ms, `ε=0.05` explore only when eligible endpoint exists, never against open breaker / Backoff `until`, ≤1 explore/min/provider via `s2:explore`. Passive discovery from `resp.Request.URL`, `deep_preload_link`, meta-refresh, `Referrer-Policy`/`Accept-CH`; `s2:endpoint`, `s2:endpoint_cap` (page>1 locale unsupported), `s2:session_ep` writes on real traffic only. Pivot to a different `EndpointSpec` with `tried_endpoints` de-dup per call.
3. `actions/` handlers (or one `actions.go`): `token_refresh` (≤1 per token per call; `s2:token` write with remaining-TTL `Set` on `use_count` increment), `form_replay` (WHATWG successful controls, honeypot `display:none`/configured list, max 1 resubmit, same-origin/allowlist check before any send, GET/POST per form default), `follow_refresh` (max 3 hops, seeded from header or meta, same-origin for challenge targets, `ready_at_ms` defer when remaining wait too long), `pow_sha256` (difficulty ≤5, default cap 4, `max_hashes` 1_500_000, workers ≤8, atomic found-flag; `sha256.Sum256(append(challenge, strconv.AppendInt(nil, nonce, 10)...))` verified byte-for-byte against `pow_test.go` independent oracle), `metarefresh_challenge` (`wantTime` gate; no early fetch), `consent_flow` (verified Google consent domain via publicsuffix, single accept submit), `svg_text_challenge` (strict parser, integer arithmetic, max depth 8, overflow-checked; inline SVG `<text>`/`<tspan>` concatenation in document order), `js_computation_sandbox` **absent** (R8; enum lacks it; any spec naming it fails load).
4. `unwrap.go` and `refresh.go` per D5/D8 specs; `google /url` and Bing `ck/a` parameter unwrap only (no network); output validated as `http(s)` URL with non-empty host, else row dropped. URL unwrap runs before dedupe in all parsers.
5. Structured logging `logDecision(ctx, decision{...})` with the bounded field set in D12; `query_hash` = first 12 hex of SHA-256 over normalized query; `redactURLStrings` helper tested against fixtures containing `token=`, `vqd=`, `key=`, `Authorization`, and URLs with userinfo. `s2:decision` written from the same function.
6. `policy.go` UCB1 bandit with `minPullsBeforeExploit=3`, sticky-first pseudo-counts, eligibility hard-filter (`Retry-After`, open breakers, `MaxRequestsTotal`, egress suppression, `robots_policy: respect` rows) before any reward is consulted; context buckets `{default, post_block, high_challenge}`; 24h Sliding TTL checkpoints with `reward_ewma` decay.
7. Integration golden tests on fakes: full DDG flow (JS shell → VQD from input → `ddg_html_sub` post; anomaly response → challenge → one token refresh → second anomaly → `ErrCAPTCHADetected` with zero endpoint pivot into 429 scope), Google flow (modern container fixture), Bing Images `m` attribute fixture → `MediaURL`+`ThumbnailURL`, Open Library zero-docs path, status table in D6 golden rows (429 chain exhaustion → no request before `until`; 505 → `s2:originmeta` pin → HTTP/1 transport honoured next call; 410 → `disabled_session`), and the R1 state-machine sequences from D9 (e.g. sticky → block → fresh lane ×2 → `per_search_trial`; egress 429 suppresses rotation; 3 clean → sticky; 12 trial-searches → rest).

Exit: all D4–D10 goldens pass; `go test -race ./internal/engine/adaptive` green; bounded runtime budget per test < 5 s (no real sleeps — injected clock throughout).

### Phase 6 — MCP wiring and news attribution (0020 B13)

1. Change `search.Engine`: `NewsSearch(ctx, q string, max int) ([]models.SearchResult, string, error)`. Change `Tool.SearchFunc` to `func(ctx, q string, m int) ([]models.SearchResult, string, error)`; all registrations return `(rows, ep, err)` with `ep := ""` except news. Non-news `response.Endpoint` stays unset (omitted in JSON) as today.
2. `models.SearchResponse.ToMarkdown` appends one final line `(news via <endpoint>)` **only** when `SearchType == "news"` and `Endpoint != ""` — for every provider (`0020` B13 amends `0015` for news only). Golden tests: news DuckDuckGo → line `(news via DuckDuckGo)`; news Bing News likewise; web with empty endpoint → absent; web/images/videos with endpoint unset → absent.
3. `newsToolDesc` (in `tools.go`) now names Bing News RSS fallback and drops Google News; `docs/guides/mcp-tools.md` updated to match; `search_news` keyword list unchanged otherwise.
4. `cmd/mcp-server-duckduckgo/serve.go`: remove `SeedUAPool()`; construct `adaptive.New` with `HTTPDoer` over the tuned transports (HTTP/1 and HTTP/2 `Protocols` prebuilt pools), the store's `DB()`, and a startup `Store.StartupMaintenance` call (legacy `ua:*` deletion in ≤1000-key batches, in `store.go` next to `Close()` semantics).
5. Wire `adaptive.Engine` to implement both `search.Engine` and `media.SearchEngine`; assert `fetch_url` still goes through `FetchContent` with identical `0016` contract (`fetch_status` values, `fetch_error ≤300` chars, `0016` V9). Extend `internal/handler/contract_test.go`: news endpoint label propagation and markdown attribution; everything else unchanged.

Exit: `go test ./internal/handler/...` green (including touched contract fakes); handler tests assert `fetch_status` contract still intact; no tool name or input schema changed (`grep` audit against `0013` baseline).

### Phase 7 — Legacy deletion and store cleanup

1. Delete the legacy files listed in Scope (after grep confirms zero references): `client.go`, `web.go`, `image.go`, `news.go`, `video.go`, `google.go`, `bing.go`, `bing_web.go`, `books.go`, `runner.go`, `http_helpers.go` (move the `retryDelay` helper into `adaptive/backoff.go` semantics during Phase 5 — legacy deletion is then trivial; keep no legacy re-export), `captcha.go`, `store/cookies.go`, `store/useragent.go`, `store/health.go`'s UA blacklist and health shape is replaced by `s2:health` (delete the file only when nothing else uses it — write the replacement `s2` health checkpoint in Phase 4 first), `store/vqd.go`, `internal/engine/fetch.go` body is replaced by the moved `models` type + thin compatibility shim that simply re-exports `models.FetchedContent` for one commit, then the shim is deleted and `fetch.go` deleted. Aliases in `internal/engine/models_alias.go`? There is none — deletion order matters: move aliases into a single temp file, migrate all references (`internal/handler`, tests), then delete aliases.
    - Before deleting anything, capture `git grep -n` output for each deleted symbol and attach it to the execution record.
2. `go mod tidy`; `make mod-check`; verify `go.sum` contains only modules still imported (indirect lines allowed); record before/after module counts.

Exit: `git status` lists only deletions under `internal/engine` (legacy set) + the temp alias file; `go build ./...` green with legacy gone; zero references to `NewSearchEngine` outside this repo's own tests (tests were deleted or migrated in Phase 2).

### Phase 8 — Records, docs and state-table closure

1. Record amendments (each with dated note, never re-wording history):
    * `0013`: add the amendment note (the 0026 amendment already removed Playwright statements; add one line naming `0027` as the superseding engine record and pointing to `0013`'s dead code paths now deleted).
    * `0012`: note that news execution moved to `adaptive` with `0020` fallback preserved; semantics of empty-vs-error preserved.
    * `0020`: add short note that Phase 6 implements its news half; remaining `0020` scope is `go-schemagen` tool schemas (row O1b scope amended per `0020`'s own amendment clause — only the O1b sentence is amended; `0020` bodies otherwise unchanged).
    * `0017`: add note "engine now populates `MediaURL` from `murl`; the record's distinction between `ImageURL` (engine-internal) and `ThumbnailURL` is implemented in `adaptive`; no status change without owner decision."
    * `0015`/`0016`: no content changes; both keep validity; add one-line pointer in `0016`'s confirmation section? **No edits to 0015/0016.** If any edit pressure appears, stop and ask.
2. `docs/README.md`: add PLAN row for `0027` next to the MADR row; no other index changes. `docs/architecture.md` updated to describe `adaptive` + no browser path (0026 already removed Playwright text; this extends to "schema-driven engine, status/limits/lanes described in record 0027"). `docs/guides/developing.md` lists `internal/engine/adaptive` (replacing the legacy row) and drops `open library and Playwright fallback` phrasing; `docs/guides/mcp-tools.md` news description updated (Phase 6).
3. Update `ST20` according to the owner's decision (from Prerequisites): either `respect` (implement `respect` branch in `generic_fetch` spec + `s2:robots` 24h cache + RFC 9309 tests + `respecting sites cannot be bypassed`) or `record_only` (current fetch path, facts recorded only in spec metadata); either way the code path, tests, and the `fetch_url` documentation line in `docs/guides/configuration.md` are set accordingly and ST20 flips from `open` to `decided` in the MADR by amendment (status stays `proposed` until every state row is decided and the owner accepts). If the owner defers ST20 past this PLAN, mark it "open — out of scope for this PLAN, decision required before release" and keep `robots_policy: record_only` as the shipped default, explicitly documented.
4. Flip MADR frontmatter `status: proposed → accepted`, `date:` to the acceptance date, only after the owner accepts — this step is owner-gated; the execution record records the owner's words verbatim.

### Phase 9 — Verification and fleet gates

1. Local session host: `gofmt -l` on changed files; `go vet ./...`; `go test -count=1 ./internal/... ./cmd/...` (fast); `go build ./...`.
2. Fleet Linux host via `run-on-host` (or `run-heavy` if the session host is the only available target — record which): `go test -count=1 ./...`; then `go test -count=5 -run 'TestLaneShuffleBag|TestBreakerHalfOpen|TestCookieJar' ./internal/engine/adaptive` under `-race`.
3. Builds: `CGO_ENABLED=0 go build` for the server with `-tags netgo`; `make build`; note that `make darwin-arm64` and `make windows-amd64` compile check. Do **not** modify the Makefile (out of scope).
4. Runtime smoke (fleet Linux host, profile/timing recorded): binary copied to host; run: identity; an MCP stdio round trip (`initialize`, `notifications/initialized`, `tools/list`) asserting the seven tool names; assert **no outbound HTTP request is issued for any of the three messages** (pcap not required; the server binds stdio only — verify by checking no outbound socket opens during the run, or state plainly that the protocol round trip performed no provider I/O because no `tools/call` was issued). Do **not** call any search tool in the smoke (no live provider contact). State that explicitly in the record.
5. Plants (scratch copy of the tree, all must fail where the MADR says they must):
    * P1 `max_diffculty_hex` (typo key) → `LoadProviderSpec` error naming the key.
    * P2 `pattern` keyword injected into spec → generation/load failure (`TestUnsupportedSchemaKeywordsFailGeneration` fixture path).
    * P3 `default`+`required` clash → `TestSchemaLinterDefaultRequiredAndBannedKeywords` fails.
    * P4 Shadowing rule (`403` broad before `cf-mitigated`) → shadowing lint test fails.
    * P5 `Retry-After` HTTP-date parser hand-broken in scratch → `TestRetryAfterHTTPDate` (or equivalent named test) fails.
    * P6 cookie default-path broken (always `/`) → `FuzzCookieJarAgainstStdlib` seed corpus fails.
    * P7 log redactor misses `vqd=` → `TestEngineLogsAreStructuredAndRedacted` fails.
    * P8 `Budget` decrement removed → `TestPerCallBudgetNeverExceededAndCancelSafe` fails.
    * P9 banned `browserFetch` symbol reintroduced as an empty stub → `TestNoBrowserDependency` (matcher extended to also scan the tree text? No — P9 stays out: the dependency gate checks module graph, which a local stub would pass; instead P9 asserts the literal string `playwright` absent from `internal/` and `cmd/` via `grep -r` inside the gate script; a stub fails it).
    Each plant executed on a scratch copy; tree unchanged; outputs captured into the execution record.
6. `make mod-check`; `make markdownlint`; `python3 scripts/check_records.py --check-all`; `make verify` if `GO_SHARED=../go-shared` exists and matches `.github/workflows/ci.yml` pin `3e92bdae`, else `make vuln` separately with its true outcome reported; `make pre-add-check` with staged files at the final commit gate (owner-authorised).
7. `git diff --stat` final review; record `go list -m all | wc -l` before/after; update PLAN execution record (per-phase host, command, result); list intentionally deferred items (ST20 if unresolved, release notes, 0020's go-schemagen work).

Exit: every Completion Criterion line checkable as true or explicitly waived with owner name and date.

## Risks and how the plan retires them

* **Cut-over breakage of `0016` contracts** → Phase 6 keeps contract tests as-is; Phase 1–5 never touch handler-facing behaviour; Phase 7 deletes legacy only after equality of observable output is pinned by goldens.
* **Performance regression on hot path** → matchers and regexes are precompiled at load; singleflight on full call scope; per-call budget prevents retry storms; latency recorded per call in metrics; no synchronous fsync storms (batched decision flushes).
* **State explosion in BuntDB** → `s2:` key TTLs per MADR table; `s2:decision` 5000-cap; stats windows with fixed `window_start_ms`; in-memory hot caches with periodic checkpoints.
* **`go-schemagen` upstream diverges** → interim generator is frozen at `a315363` with provenance; migration is a separate MADR (`0027` non-goal); drift tests fail loudly if anyone edits `specgen` casually.
* **Live provider changes during implementation** → no live calls in tests; optional future `live`-tagged test is not in scope; selectors are goldens owned by spec review with `0025` evidence dates.
* **Owner reversal after phases land** → each phase leaves the tree shippable (handler contracts intact until Phase 6; legacy deletable only at Phase 7); rollback is always "revert the phase commits"; no user data migrates (BuntDB `s2:` namespace can be retired by deleting keys or letting them expire; no forward migration to roll back).

## Rollback

If a phase fails its exit criterion and the failure is not localised within one working session, stop at the last green phase, record the deviation in the PLAN, and either amend the PLAN (owner approval) or revert the partial phase (`git revert <range>`). Data at rest: none written outside `scraping.db` under the user cache dir; `s2:` keys are additive namespaced data — rolling back the binary ignores them; a later forward roll re-reads them harmlessly. `0013` and 0026 amendments roll back together if phases 6–8 are reverted, in reverse phase order.

## Completion Criteria

* MADR `0027` acceptance on file (owner's words).
* All `ST01`–`ST25` mapped to passing tests/commands recorded in the execution record; `ST20` either decided and tested, or explicitly recorded open with the owner's waiver and the shipped `record_only` default named.
* Seed corpus + 4 fuzzers pass; `-race` suite green on fleet Linux; full `go test ./...` green.
* `go vet`, `gofmt`, `make mod-check`, `make markdownlint`, `check_records --check-all`, and `make verify`-or-itemised-skips green.
* Builds for the three release targets succeed; Linux runtime smoke (identity + stdio handshake, zero provider traffic) passes.
* `docs/git status` clean except intended changes; owner has authorised and seen the final diffstat; commits made only as the owner instructs.
* `0012`, `0013`, `0017`, `0020`, `0015`, `0016` amendments/no-op decisions recorded as they were decided, never silently.

## Execution record

_Placeholders only; fill in during execution. Every entry names host, command, result, and date._

| Phase | Host | Command (abbrev) | Result | Date |
| :- | :-- | :-- | :-- | :-- |
| 0 | | | pending | |
| 1 | | | pending | |
| 2 | | | pending | |
| 3 | | | pending | |
| 4 | | | pending | |
| 5 | | | pending | |
| 6 | | | pending | |
| 7 | | | pending | |
| 8 | | | pending | |
| 9 | | | pending | |

Deviations: none recorded.

## State table → test mapping (summary)

| MADR rows | Tests / gates |
| :--- | :--- |
| ST01–ST04 | `TestStrictPrepass*`, `TestSchemaLinter*`, `TestSpecGenerationDeterministicAndInSync`, `TestUnsupportedSchemaKeywordsFailGeneration` |
| ST05–ST09 | `TestDDG202*` / `TestFetchContent_*` (403/marker), `TestDDGWebParsers*`, `TestBingUnwrapAndImageExtraction`, `TestGoogleParamsSelectorsAndSoftBlocks`, `TestGoogleNewsDisabledSpec` |
| ST10 | `TestNewsQueryParityAndBingRSS` + the `0020` B-series tests retained under `adaptive` (`TestBingNews*`, `TestNewsDDG*`, `TestNewsBing*`, `TestBingCooldown*`, `TestNewsBudget`) |
| ST11 | `TestCookieJarV2RFCConformance`, `FuzzCookieJarAgainstStdlib`, restart persistence test |
| ST12 | `TestOpenLibraryPolicyAndHealthAccounting` |
| ST13–ST15 | `TestBackoffRetryAfter*`, `TestStatus505PinsHTTP1`, `TestStatusDecisionTableAndOverrides` |
| ST16 | `TestPerCallBudgetNeverExceededAndCancelSafe` |
| ST17 | `TestPersonaRotationStateMachineAndShuffleBag` (`-race`, `-count=50` on fleet) |
| ST18 | `TestEndpointUtilityDiscoveryAndPivot` |
| ST19 | `TestNativeActionHandlers`, `FuzzArithmeticAndRefreshParsersNeverPanic`, `TestCountBudget*` |
| ST20 | `TestFetchRobotsPolicy` (written once owner decides; default ships `record_only` with an explicit owner waiver if unresolved at cut-over) |
| ST21 | `TestSSRFIPGuardOnFetchRedirectsAndRefresh` |
| ST22 | `TestFetchContentEnrichmentBoundsAndContract` |
| ST23 | `TestNoBrowserDependency` + grep gate (Phase 2/9) |
| ST24 | `TestEngineLogsAreStructuredAndRedacted` |
| ST25 | existing `internal/handler/...` contract tests unchanged + news attribution additions (`TestNewsBingEndpointAndAttribution`, `TestToMarkdownAttributionLine`) |
