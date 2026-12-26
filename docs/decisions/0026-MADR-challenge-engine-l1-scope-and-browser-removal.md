---
status: proposed
date: 2026-12-26
decision-makers: repository owner
consulted: repository owner, for rulings O1 to O5 and parameters R1 to R11 recorded in 0025-REPORT-site-challenge-captcha-engine.md (2026-12-26)
informed: agents and maintainers who change internal/engine, internal/store or docs/guides
---
# Remove the browser fallback and bound the challenge engine to pure-Go L1

## Context and Problem Statement

The server reaches a headless browser from two code paths. Line numbers are at commit `ee8380a` on `main`.

* `internal/engine/web.go:69-88` (DuckDuckGo web search). On HTTP 202 with a challenge marker, and on HTTP 200 with a challenge marker, the code calls `e.recordCAPTCHA` and then `e.browserFetch` for `https://html.duckduckgo.com/html?q=...`. If that call fails it returns `ErrCAPTCHADetected`.
* `internal/engine/fetch.go:131-150` (`fetch_url`, and `fetch_content` enrichment through `internal/handler/search/tools.go:167`). On HTTP 403 or any challenge marker it calls `e.browserFetch(ctx, rawURL)`. On success it overwrites `StatusCode` to 200, sets `Content-Type` to `text/html` and deletes `Content-Length`.

The browser code is `internal/engine/playwright.go` (233 lines) and its seam in `internal/engine/client.go:35-37` (field `playwrightFetch`) and `client.go:47-53` (`browserFetch`). It uses:

* `github.com/mxschmitt/playwright-go` v0.6401.0 (`go.mod:13`), which launches headless Chromium and downloads its driver through `playwright.Install()` on first use (`playwright.go:19-22`).
* `github.com/go-rod/stealth` v0.4.9 (`go.mod:7`), whose JavaScript is injected into every page (`playwright.go:12`, `playwright.go:159-160`).
* A fixed five-second wait for the challenge to finish, with `page.Content()` captured whether or not it completed (`playwright.go:196`).
* Cookie import from the browser into the shared jar with no record of the profile or user agent that obtained them (`playwright.go:204-229`).
* `playwright.go:142`, `e.store.GetUA(targetURL)`: the only caller of the user-agent store with a full URL, which creates one `ua:current:<url>` key per distinct URL with a one-hour TTL.

The current binary still links the browser. `go list -deps ./cmd/mcp-server-duckduckgo` at `ee8380a` lists 2 `mxschmitt/playwright-go` packages and 1 `go-rod/stealth` package, and `go.mod` at `ee8380a` requires both directly and `github.com/go-rod/rod` v0.116.2 indirectly (`go.mod:27`).

The owner has ruled, on 2026-12-26 (as recorded in `0025-REPORT-site-challenge-captcha-engine.md`, section 1):

* **O1, dependency tier L1.** The binary is pure Go, `CGO_ENABLED=0`, and needs no host-installed browser, driver, Node runtime, OCR library or WebDriver. Browser drivers are excluded permanently.
* **O3, no external solver.** No CAPTCHA-solver SDK or HTTP solver endpoint.
* **O5, remove the browser path entirely.** "Only Go-native solutions and tooling in the MCP server."

Problems the current path causes, grounded in the code:

* The browser runs only when the host has the driver. `docs/guides/configuration.md:38-44` says so and tells users not to install one as a setup step. The first browser use downloads it at runtime.
* On browser success `fetch.go` replaces the real HTTP status with 200 and the real `Content-Type` with `text/html` (`fetch.go:141-146`). The original metadata is lost. Recorded as defect 4 of `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md`.
* Tests never run a browser. The only tests of the path replace `playwrightFetch` with a fake (`hardening_test.go:50`, `hardening_test.go:237`), so the behaviour that matters for real pages is not exercised.
* The UA-store key from `playwright.go:142` is unbounded (one key per URL).
* Dependency weight: `go list -m all` at `ee8380a` has 94 entries. A probe in a scratch copy outside the repository (section "More Information") removed the browser code and ran `go mod tidy` offline. The result: 23 entries leave the module list, `go.mod` loses 11 requirement lines (2 direct, 9 indirect), and `go.sum` drops from 147 to 116 lines. The probed binary builds with `CGO_ENABLED=0`, runs `identity`, and has zero `playwright` or `go-rod` packages in its dependency graph.

This record decides the browser question and sets the engine boundary that the later records in the sequence in `0025-REPORT-site-challenge-captcha-engine.md` section 16 build on. It does not decide the classifier, the cookie jar, status handling, user-agent or profile lanes, endpoint ranking, or the robots and SSRF policy for `fetch_url`. Those are separate records.

## Decision Drivers

* Owner rulings O1, O3 and O5 (2026-12-26).
* The Linux build (`make build`, `Makefile:43`) and Linux release rehearsal (`make linux`, `Makefile:49`) set `CGO_ENABLED=0` and `-extldflags '-static'`. The `darwin-arm64` and `windows-amd64` targets (`Makefile:53` and `Makefile:57`) do not set `CGO_ENABLED`; the release workflow lives in another repository and its build flags are not verified here.
* The module graph is a supply-chain surface. Its size is measured, not estimated (see Context).
* The repository holds no measurement of how often the browser fallback recovered a page. This decision does not rely on such a measurement, and says so under Consequences.
* A path that tests reach only through a fake seam cannot be verified by the test suite.
* Honest failure beats a fabricated success. The search paths already return `ErrCAPTCHADetected` when the browser call fails (`web.go:74`, `web.go:87`), and `fetch_url` already returns the HTTP status error for a 403 when the browser call fails (`fetch.go:139-150`). Removing the browser keeps those error paths and removes the success path that rewrote the status.

## Considered Options

* Remove the browser path and its dependencies, and set the engine boundary to pure-Go L1 (chosen)
* Keep the browser fallback as it is, as `0004-MADR-move-playwright-to-maintained-module.md` and `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` leave it
* Keep the browser behind an opt-in environment variable or build tag
* Replace the browser with another automation driver, such as chromedp
* Keep the browser and send challenged requests to an external CAPTCHA-solver service

## Decision Outcome

Chosen option: "Remove the browser path and its dependencies, and set the engine boundary to pure-Go L1", because owner rulings O1 and O5 require it, the browser is the one part of the server that needs a runtime download, and the removal reduces the module graph by the measured amount without changing the existing error behaviour of the HTTP path.

The boundary this record fixes:

* **B1, scope.** Keep the provider legs and endpoint URLs wired at `ee8380a`: DuckDuckGo HTML web search and JSON image/news/video legs; Google web, image, news and video legs; Bing web fallback and image search; Open Library; and arbitrary `fetch_url` URLs. Lite is a candidate in the report, not a current leg or part of this removal. Do not add or change a provider or endpoint here.
* **B2, tier.** No Go module is added by this record. A later record that adds one must name it (`AGENTS.md`, dependency rule). The engine is pure Go and needs no browser, driver, Node runtime, OCR library or WebDriver.
* **B3, solver.** No external CAPTCHA-solver SDK, solver endpoint or fabricated vendor token.
* **B4, browser.** No browser, driver, cookie import from a browser, or browser-based retry, on any path.

The changes this decision makes, to be carried out by its PLAN after owner approval:

1. Delete `internal/engine/playwright.go` and `internal/engine/playwright_test.go`.
2. Delete the `playwrightFetch` field and the `browserFetch` method (`internal/engine/client.go:35-37` and `client.go:47-53`).
3. In `internal/engine/web.go:69-88`, the 202 and 200 challenge branches record the CAPTCHA and return `ErrCAPTCHADetected`. The browser call is removed.
4. In `internal/engine/fetch.go:131-150`, remove the browser block. After a successful preview read, a 403 takes the existing non-200 path with original response metadata and no extracted content. For 200 with a challenge marker, warn once and pass the original response to the existing extractor. The warning needs only the detected marker class and HTTP status; it does not need the body or a raw URL. Do not change retry, read-error, extraction or redirect semantics.
5. Remove `github.com/mxschmitt/playwright-go` and `github.com/go-rod/stealth` from `go.mod` and `go.sum`, and let `go mod tidy` drop their indirect dependencies in the same commit (`AGENTS.md`, lockfile rule).
6. Update `docs/architecture.md:72-75`, `docs/guides/developing.md:14` and the "Page fetch" section of `docs/guides/configuration.md:38-44`. None of the tool descriptions in `internal/handler` names the browser, so they need no change.
7. Add `TestNoBrowserDependency` (named N1 in the state table) and the tests the state table names.

### State table

Each row is `decided` (outcome and pinning test), `out of scope` (reason), or `open`. This record has no open row. The status is `proposed` because the owner has not yet approved this text.

| # | Input or state | Outcome | Status | Pinned by |
| :--- | :--- | :--- | :--- | :--- |
| S1 | DuckDuckGo web, HTTP 202, challenge marker in the body | `recordCAPTCHA`, then `ErrCAPTCHADetected`. No browser call. | decided | Rewritten `TestDDGWebSearch202Challenge` (`internal/engine/hardening_test.go:39-68`): asserts `ErrCAPTCHADetected` and `CaptchaCount` 1, and no fake browser call remains |
| S2 | DuckDuckGo web, HTTP 200, challenge marker | As S1 | decided | New `TestDDGWebSearch200Challenge` |
| S3 | DuckDuckGo web, HTTP 202, no challenge marker | Status error `ddg web search failed with status 202`, unchanged | decided | New `TestDDGWebSearch202NoChallenge` |
| S4 | DuckDuckGo web, HTTP 200, no challenge marker | Parsed results, unchanged | decided | Existing `TestWebSearch` (`internal/engine/web_test.go:11`) |
| S5 | `fetch_url`, HTTP 403, with or without a marker and a readable preview | Returns original status, content type and final URL with no content and error `fetch failed with status 403`. No browser call. An unreadable preview is S19. | decided | `TestFetchContent_Forbidden`. `TestFetchContent_Non200` (`fetch_test.go:148`) only tests HTTP 500 |
| S6 | `fetch_url`, HTTP 200, challenge marker (`detectDDGChallenge`, `captcha.go:35-45`) | One `slog.Warn` line; pass the original HTTP body through the existing extractor, including bytes beyond the preview. Do not change response metadata or manufacture a tool error solely from a marker. | decided | `TestFetchContent_ChallengeMarkerKeepsBody` |
| S7 | `fetch_url`, HTTP 200, no challenge marker | Extracted content, unchanged | decided | Existing `TestFetchContent_Success` (`fetch_test.go:63`) |
| S8 | HTTP 200 page with script-only content and no extractable text | No JavaScript is executed; engine returns `FetchEmpty`, and `fetch_url` retains its existing `no readable content` error mapping. HTTP 403 is S5. | decided | `TestFetchContent_ScriptOnlyIsEmpty`; keep `TestFetchURLEmptyIsError` |
| S9 | Google, Bing, Google News, image and video, and the DuckDuckGo news, image and video JSON endpoints return a challenge | Unchanged. These paths never called the browser (`google.go:42`, `bing.go:42`, `bing_web.go:42`, `image.go:53`, `news.go:89`, `video.go:53`). | out of scope: no browser call on these paths, so no behaviour changes | Existing tests in those packages, unchanged |
| S10 | Driver absent, install fails or launch fails | Browser code is absent regardless of the host, so no driver install, browser launch, or browser-component download can be attempted. | decided | N1 plus Linux runtime smoke (S14) |
| S11 | Cookies from a browser session | Not imported. The jar takes cookies only from HTTP `Set-Cookie` responses. | decided | N1; existing jar tests `internal/store/cookies_test.go` and `internal/store/cookies_rfc6265_test.go` continue to pass unchanged |
| S12 | Context cancelled during a browser fetch (`0013` defect 4) | The browser path no longer exists | decided | N1 proves the code path has no browser package; no test can pin code that is removed |
| S13 | Driver and browser files left in the user cache by earlier versions | The server does not delete them | out of scope: deleting files outside the repository needs the owner's word | Documented in the configuration guide change (step 6) |
| S14 | Release-target builds and Linux runtime smoke | `make build`, `make linux`, `make darwin-arm64` and `make windows-amd64` all compile. On a Linux/amd64 host, the static binary runs `identity` and answers a single stdio MCP `initialize` and `tools/list` round trip. Neither check proves a host lacks a browser; browser absence is pinned by N1 and the source audit | decided | PLAN build gate and fleet Linux smoke; results in the PLAN execution record |
| S15 | `go.mod` and `go.sum` after the change | `go mod tidy -diff` is clean, and `go mod verify` passes | decided | `make mod-check` (`Makefile:128-130`) |
| S16 | A browser flag, environment variable or build tag, offered as an opt-in | Not added | out of scope: forbidden by B4 unless a later record supersedes this one | Not applicable |
| S17 | A later request for browser-based retry on one site | Not added here | out of scope: needs a superseding record and a dependency record | Not applicable |
| S18 | `0004-MADR-move-playwright-to-maintained-module.md` and `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` | Their browser statements are superseded or amended by the PLAN, not by this record | decided (process) | The PLAN's amendment steps |
| S19 | Fetch preview read fails after receiving headers, including on 403 | Keep the wrapped `failed to read response preview` error; close the original body once; no recovery request. Existing context handling stays. | decided | `TestFetchContent_PreviewReadErrorClosesBody` |
| S20 | Fetch receives a readable HTTP 403, via `fetch_url` or result enrichment | `fetch_url` returns a tool error; enrichment keeps the result, omits `content`, and reports `fetch_status: error` with the existing bounded `fetch_error`. | decided | Extend handler `TestFetchStatusError` with the 403 case |
| S21 | Other non-200 DuckDuckGo web status with a challenge marker | Preserve generic status error and do not record a CAPTCHA for that response. The existing special challenge branch applies only to 200 and 202. | decided | `TestDDGWebSearchOtherStatusWithChallenge` |

`TestFetchPlaywrightFullBodyExtracted` (`hardening_test.go:223-250`), `TestPlaywrightCookieMapping` (`hardening_test.go:253-284`) and `TestPlaywrightNilChecks` (`playwright_test.go:7`) are deleted with the code they test. The paired PLAN maps the remaining tests and gates to the table.

## Consequences

* Good, because the binary needs no browser or driver on the host and performs no runtime download. The configuration guide's warning about `playwright.Install` no longer applies.
* Good, because the probe measured 23 entries leaving `go list -m all`, 11 `go.mod` requirement lines and 31 `go.sum` lines.
* Good, because the defects in the removed code go with it: the status overwrite in `fetch.go`, the unbounded full-URL user-agent key at `playwright.go:142`, and the untested browser path.
* Good, because `TestNoBrowserDependency` turns B4 into a check that fails `go test` when a browser package is imported again.
* Neutral, because the existing Google leg and Bing web fallback remain unchanged (`web.go:18-39`). Google may still provide results when DuckDuckGo is challenged; neither Google nor Bing is guaranteed to return results.
* Neutral, because there is no new runtime notice. The operational guides and the next release's notes describe the removal; no published release notes are rewritten.
* Bad, because DuckDuckGo web search loses the one recovery path it has for HTTP 202 and HTTP 200 challenges. The repository holds no measurement of how often that path recovered results. `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` records a 2026-11-29 probe in which non-browser clients received HTTP 202 with an anomaly modal, so the loss is real for those clients. This record does not claim the recovery was rare or common.
* Bad, because `fetch_url` and the `fetch_content` enrichment return an error for an HTTP 403 page that a browser could have rendered. In `fetch_content`, the item's `FetchStatus` becomes `error` (`internal/handler/search/tools.go:229-235`).
* Bad, because ordinary extraction of an HTTP 200 with a challenge marker can return challenge text. S6 deliberately retains the legacy no-browser extraction path; a different classifier outcome needs its own decision.
* Bad, because `0004-MADR-move-playwright-to-maintained-module.md` and the browser statements in `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` describe working behaviour that this record removes. The PLAN amends them, and this record does not.

## Confirmation

See the paired [0026-PLAN-challenge-engine-l1-scope-and-browser-removal.md](0026-PLAN-challenge-engine-l1-scope-and-browser-removal.md) for the procedures and row mappings:

* `go test ./...` passes with the named cases in the state table. Regression tests do not contact live providers.
* `TestNoBrowserDependency` runs `go list -mod=readonly -deps ./cmd/mcp-server-duckduckgo` and, separately at the module root, `go list -mod=readonly -m all`. The deny matcher checks path boundaries for the Playwright modules, `github.com/go-rod` and `github.com/ysmood`; a synthetic forbidden entry fails and a lookalike does not.
* The release-target builds and Linux runtime smoke in S14 pass. The smoke uses no browser, driver or Node installation and does not call a live search provider.
* `make mod-check` (`go mod tidy -diff`, `go mod verify`) and `make verify` pass (`Makefile:128-138`).
* A source audit over production Go files and `go.mod` finds no browser call path or browser import. Historical docs and tests that exercise the deny matcher are not production code.

## Pros and Cons of the Options

### Remove the browser path and its dependencies, and set the engine boundary to pure-Go L1

* Good, because it meets O1, O3 and O5 without a new record for each.
* Good, because the static binary needs nothing installed at runtime.
* Good, because the probe confirms the module reduction and the successful `CGO_ENABLED=0` build.
* Bad, because recovery for DuckDuckGo challenges and HTTP 403 pages is lost, and the repository does not measure how much of it mattered.

### Keep the browser fallback as it is

* Good, because nothing needs to change, and the recovery stays for the cases a browser can pass.
* Bad, because it contradicts O5 and O1, and the browser is the only runtime download the server has.
* Bad, because it keeps the defects in the removed code and the untested seam.
* Bad, because the binary keeps 23 modules more than the probe needs.

### Keep the browser behind an opt-in environment variable or build tag

* Good, because the recovery stays for an operator who installs a browser on purpose.
* Neutral, because the dependency stays in `go.mod` whenever the tag is compiled in, so the module reduction is lost for that build.
* Bad, because it contradicts O5, which says "remove the browser path entirely".
* Bad, because the build-tagged code is no longer covered by the default test run and would need a second test matrix.

### Replace the browser with another automation driver, such as chromedp

* Good, because it keeps browser-based recovery under a different library.
* Bad, because chromedp and similar drivers need a Chrome or Chromium binary on the host, which O1 excludes permanently.
* Bad, because it keeps the runtime download problem.

### Keep the browser and send challenged requests to an external CAPTCHA-solver service

* Good, because it might recover challenges that native code cannot.
* Bad, because O3 excludes external solver services.
* Bad, because it needs a paid third-party account and sends search queries to a third party.

## More Information

### Evidence and probe

* Repository state: commit `ee8380a` on `main`. The working tree at the time of this record had `docs/README.md` modified and two untracked reports (`0024-REPORT-engagement-engine.md` and `0025-REPORT-site-challenge-captcha-engine.md`). None of those is changed by this record.
* Tests at `ee8380a`: `go test ./internal/engine ./internal/store ./internal/util ./internal/handler/...` passed.
* Probe: a copy of the tracked files was made in a scratch directory outside the repository. In that copy, `internal/engine/playwright.go` and `playwright_test.go` were deleted, the seam and `browserFetch` were removed, the browser calls in `web.go` and `fetch.go` were replaced as the decision describes, and the two browser-only tests (`hardening_test.go` from `TestFetchPlaywrightFullBodyExtracted` to the end of `TestPlaywrightCookieMapping`) were deleted. `go vet ./internal/engine` passed. `GOPROXY=off go mod tidy` then ran, and the results above come from that run. The probe is not a PLAN and changed no tracked file. The PLAN's first step re-measures at the commit it executes against.
* Review verification (2026-12-26, `ee8380a`, Go 1.27.5): the 94-to-71 comparison counts module paths including the main module. No new path was selected, but the remaining `gopkg.in/check.v1` selection fell back from `v1.0.0-20201130134442-10cb98267c6c` to `v0.0.0-20161208181325-20d25e280405`: `go mod graph` shows the higher requirement came from Playwright. This is build-list selection, not a new or removed module; `go mod tidy` decides it during execution, and the exact resulting `go.mod`/`go.sum` is what the PLAN commits. Neither the probe nor this review demonstrated post-change fetch behaviour nor a clean Linux run. Windows and macOS smoke runs remain the PLAN's responsibility.
* Corrections to `0025-REPORT-site-challenge-captcha-engine.md`: its section 2 says 11 modules leave the compiled graph. The probe shows 11 `go.mod` requirement lines and 23 module-list entries. Its section 1, O5 row, lists `client_test.go` among the tests to change for the browser removal. `client_test.go` holds no browser reference (its user-agent tests at lines 36-49 belong to the user-agent work in report section 16 item 6), so it is not in the state table.

### Relationship to other records

* `0004-MADR-move-playwright-to-maintained-module.md` (accepted, implemented) chose to keep the browser on a maintained module path. This record supersedes that choice. Its status is changed to superseded by the PLAN, not by this record. The Playwright PLAN `0004-PLAN-move-playwright-to-maintained-module.md` is not edited.
* `0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` (accepted, implemented) decided the 202 challenge takes the Playwright path. The PLAN amends it. The browser statements to amend are at lines 135-148, 207, 227, 282-287, 303, 317, 348, and the state-table row at line 366.
* `0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md` (accepted 2026-12-22, not implemented at `ee8380a`) is not changed. `internal/engine/news.go:37-38` still runs the Google News leg. Its Bing News RSS work is separate from this record.
* `0023-REPORT-self-contained-provider-engine.md` and `0024-REPORT-engagement-engine.md` both recommended removing the browser. This record adopts that for the browser only. Their robots and rate-limit recommendations are not adopted here.
* `0025-REPORT-site-challenge-captcha-engine.md`, section 16, supplies the research context. Its later sequencing note points to the separate proposed `0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md`. Neither that draft nor its proposed features is required for this removal.

### Out of scope, and where it is decided

* The challenge classifier, including the `Please try again` false positive at `internal/engine/captcha.go:37`, and typed challenge outcomes: the classifier record (report section 16 item 5).
* Cookie jar defects at `internal/store/cookies.go`, the VQD cache and its key: report section 16 item 2.
* Status intelligence, backoff, and the limiter: report section 16 item 3.
* User-agent pool, blacklist and persona lanes: report section 16 item 6. `internal/store/useragent.go` is untouched here.
* SSRF guard for `fetch_url` and redirects, and `robots.txt` for `fetch_url`: report section 17 (R5, R10). `ValidateFetchURL` (`internal/util/schema.go:69-81`) is untouched here.
* JavaScript sandbox (`goja`): report section 17 (R8). Web IQ provider: report section 17 (R9). Root licence file: report section 17 (R11).

### Next steps

* Review this record and its paired PLAN. Do not execute until the MADR is accepted, the PLAN is approved and the owner explicitly authorizes execution (`AGENTS.md`).
