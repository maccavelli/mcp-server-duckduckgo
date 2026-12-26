---
status: proposed
date: 2026-12-26
associated-madr: "0026-MADR-challenge-engine-l1-scope-and-browser-removal.md"
---

# Remove the browser fallback for a pure-Go L1 engine

Associated MADR: [0026-MADR-challenge-engine-l1-scope-and-browser-removal.md](0026-MADR-challenge-engine-l1-scope-and-browser-removal.md)

## Goal

Execute the MADR: delete the Playwright fallback and its dependency graph, keep the HTTP challenge behaviour the MADR names, add the tests it promises, amend the dependent records, and leave the tree green on this repository's gates. No provider, classifier, cookie, rate-limit, or schema change; no new module; no tool-contract change.

## Scope

**In scope (files)**

* Delete: `internal/engine/playwright.go`, `internal/engine/playwright_test.go`.
* Modify: `internal/engine/fetch.go`, `internal/engine/web.go`, `internal/engine/client.go`, `internal/engine/hardening_test.go`, `internal/engine/fetch_test.go`, `internal/engine/fetch_test.go` sibling `fetch_shape_test.go` only if a compile error requires it (it should not), `internal/handler/search/fetch_outcomes_test.go` (extend one table), `cmd/mcp-server-duckduckgo/deps_test.go` (new), `go.mod`, `go.sum`.
* Documentation: `docs/architecture.md`, `docs/guides/configuration.md`, `docs/guides/developing.md`, `docs/decisions/0013-MADR-harden-tool-schemas-and-repair-engine-defects.md` (amendment section only), `docs/decisions/0004-MADR-move-playwright-to-maintained-module.md` (status line only), `docs/README.md` (index row for this PLAN; no renumber).

**Out of scope** — the MADR's "Out of scope" list, restated: classifier changes; cookies; backoff, limiters, or engine specs from `0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md` (proposed, unimplemented); `fetch_url` robots.txt and SSRF policy; any flag, env var, or build tag that re-enables a browser; release-notes authoring; release tagging and push; amending `0024-REPORT` / `0025-REPORT`; edits to `0012-MADR`, `0016-MADR` or handler contracts; `.golangci.yml`; CI workflow changes.

**Forbidden** in every phase: adding a Go module not already in `go.mod`; changing `go 1.27.5`; touching `scripts/`, `.golangci.yml`, `Makefile`; rewriting history of `0004`/`0013` (amend in place, keep old text readable); committing or pushing before all phases pass **and** the owner says `commit` / `proceed`.

## Grounding Reference

Read at `ee8380a` on `main` (verify in Phase 0; the working tree additionally carries untracked reports and the two untracked records this pair comes from — do not revert or overwrite them).

* `internal/engine/web.go:66-89` — 202/200 challenge branches; `client.go:35-53` — `playwrightFetch` field and `browserFetch`.
* `internal/engine/fetch.go:131-150` — preview read at `:132-150`, `challenge` marker at `:137`.
* `internal/engine/playwright.go:112` (`fetchWithPlaywright`), `:196` (fixed wait), `:142` (`GetUA(targetURL)` call).
* `cmd/mcp-server-duckduckgo/identity.go:22-25` — `identity` prints build info; `0010` and `0019` established the smoke contract.
* `Makefile:43,49,128-138` — `build`, `linux`, `mod-check`, `verify`. `mod-check` is `go mod tidy -diff` plus `go mod verify`.
* `.github/workflows/ci.yml` — `validate` runs `make verify` on `ubuntu-latest`; the release build is a reusable workflow pinned in that file; **its flags are not readable from this repo** and are not asserted here.
* Advisor facts the implementation must reproduce: the earlier proposal probe (scratch, not committed) removed 23 module paths from `go list -m all` (94 to 71 entries counting the main module), removed 11 `go.mod` requirement lines and 31 `go.sum` lines, and changed only `gopkg.in/check.v1`'s selected version (`v1.0.0-20201130134442-...` to `v0.0.0-20161208181325-...`); a fresh `go mod tidy` in this execution decides the actual files. The probe's tree also passed `go vet ./internal/engine`, `go build ./...` and a `CGO_ENABLED=0` build, and ran `identity` locally.
* Test headroom to lean on: `internal/handler/search/fetch_outcomes_test.go` already exercises `fetch_status`/`fetch_error` mapping; `internal/engine/hardening_test.go` is where the 202 test and the deleted browser tests live; `internal/engine/fetch_test.go` holds the non-200/retry cases; `cmd/mcp-server-duckduckgo` has the release smoke tests (`release_test.go`) and is the right home for a source-audit test that must not depend on the `internal` packages' internals.

## Prerequisites

1. The owner has accepted `0026-MADR-challenge-engine-l1-scope-and-browser-removal.md` and approved this PLAN (`proceed`, or explicit authorisation of named phases).
2. Phase runs are serial. Commit only at the end, or per phase if the owner says so. `git status --short` must show exactly: this PLAN, the two other untracked records, `docs/README.md` (modified), and files this PLAN edits. If anything else appears, stop and ask.
3. `python3 scripts/check_records.py --check-all` exits 0 before Phase 1 and after every record edit.
4. Record the gate environment in the execution record: `go version`, host, `GOOS/GOARCH`, and the exact commit (`git rev-parse HEAD`). If line numbers drifted, adjust each reference by matching on the anchor text, never on a remembered line number.
5. Heavy tests (`go test ./...`, anything with `-race`, fleet runs) go through `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (single-package engine tests may stay on the session host; the full suite must not). See **Verification**.

## Implementation Steps

### Phase 1 — Remove the browser path (source only)

1. **`internal/engine/fetch.go`.** Delete `internal/engine/fetch.go:131-150` as it stands. Keep the preview read. Replace with:
  
   ```go
   challenge := detectDDGChallenge(bodyPreview)
   if challenge != "" {
       slog.Warn("fetch response carries a challenge marker; returning HTTP response unchanged", "url", rawURL, "status", resp.StatusCode, "marker", string(challenge))
   }
   ```
   
   Everything after the preview read (`ct`, `finalURL`, non-200 path, text/binary handling, extraction) runs unchanged. `fetch.go` must not contain the string `browserFetch`, `playwright` or `pwBytes` afterwards. `bytes` stays imported (still used); `go vet` decides.
2. **`internal/engine/web.go`.** In the 202 branch and the 200-challenge branch: keep `e.recordCAPTCHA("DuckDuckGo", "html.duckduckgo.com")`; delete both `browserFetch` blocks; `return nil, ErrCAPTCHADetected` in both. No other behaviour changes.
3. **`internal/engine/client.go`.** Delete the `playwrightFetch` field and its comment, and the `browserFetch` method. Confirm nothing else references them (`grep -n 'playwrightFetch\|browserFetch\|playwright' internal cmd`). `recordCAPTCHA` and `newRequest` are unchanged; the `GetUA(fullURL)` oddity disappears with `playwright.go`.
4. **Delete** `internal/engine/playwright.go` and `internal/engine/playwright_test.go`.
5. **Module graph.** `GOPROXY=off go mod tidy` (if offline fails because the cache is incomplete, retry online; record which), then `make mod-check`. Do not hand-edit `go.sum`. Confirm `go list -m all` no longer lists any Playwright/go-rod/ysmood module and that no `go.sum` line for them remains.
6. **Docs.**
   * `docs/architecture.md` — replace "A 403 or a challenge page tries Playwright once the driver install has been attempted." with: "A 403 or a challenge marker returns the status/response as received; there is no browser fallback. DuckDuckGo web search returns a challenge error on HTTP 202/200 challenge markers."
   * `docs/guides/developing.md` — drop "and the Playwright fallback".
   * `docs/guides/configuration.md` — in "Page fetch": state that there is no browser path or driver download; a 403 or detected 403/challenge page yields an error/failed fetch (with `fetch_status: error` for `fetch_content`); remove the sentence telling users not to install a browser.
   * `docs/guides/mcp-tools.md` — no change (it already describes only CAPTCHA detection, no browser).
7. **Records.** `0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md` is untouched.

**Phase 1 exit criterion:** steps 1–6 done; `gofmt -l internal/engine` prints nothing; `go vet ./...` exits 0; `go build ./...` exits 0; `grep -rn -i "playwright\|go-rod\|browserFetch\|playwrightFetch" --include=*.go cmd internal` prints nothing.

### Phase 2 — Tests: replace browser-path pins, add the MADR's rows

1. **Rewrite** `TestDDGWebSearch202Challenge` (`hardening_test.go:39`): mock 202 + anomaly body; assert `errors.Is(err, ErrCAPTCHADetected)`, `store.GetHealth("DuckDuckGo").CaptchaCount == 1`, and that no panic occurs (no stub seam). Keep `TestGetVQD202WithToken` untouched (`:70`).
2. **Add to `web_test.go` or `hardening_test.go`** (one file, with the other DDG web tests):
   * `TestDDGWebSearch200Challenge` — 200 + anomaly body → `ErrCAPTCHADetected`; CaptchaCount incremented.
   * `TestDDGWebSearch202NoChallenge` — 202 + inert body → error mentioning `202`, not `errors.Is(err, ErrCAPTCHADetected)`; CaptchaCount unchanged.
   * `TestDDGWebSearchOtherStatusWithChallenge` — 500 body contains `anomaly-modal` → generic `status 500` error; `CaptchaCount` unchanged.
3. **Add to `fetch_test.go`**:
    * `TestFetchContent_Forbidden` — 403 HTML body returns `FetchedContent` with `StatusCode == 403`, `Content == ""`, error contains `status 403`; no content field populated.
    * `TestFetchContent_ChallengeMarkerKeepsBody` — 200 HTML with an `anomaly-modal`/`Please try again` node **and** a `<article><p>` with real text; assert extracted content contains that text, status 200, content type `text/html`. (This is the regression pin for MADR S6; it proves the extraction path — not a browser — serves the body.)
    * `TestFetchContent_ScriptOnlyIsEmpty` — 200 body of only a `<script>` shell; expect `Outcome == FetchEmpty` and no error (S8).
    * `TestFetchContent_PreviewReadErrorClosesBody` — inject a body whose `Read` returns an error; assert error matches `failed to read response preview` and the body's `Close` was called exactly once (S19).
    * Do **not** add a `403` retry test: `fetch.go` never retried 403s; the retryable statuses remain 429/503 and transport errors.
4. **Delete** `TestFetchPlaywrightFullBodyExtracted`, `TestPlaywrightCookieMapping`, `TestPlaywrightNilChecks` (verify by name with grep before and after).
5. **Extend `internal/handler/search/fetch_outcomes_test.go`** table `TestFetchStatusError` with a `403` case (`err: errors.New("fetch failed with status 403")`), plus the same row for the fetch_url arm alongside the existing timeout case; assert `fetch_status == "error"`, no `content`, `fetch_error` naming 403, length ≤ 300. (S20; `0016` V9 unchanged otherwise.)
6. **Add `cmd/mcp-server-duckduckgo/deps_test.go`** with `TestNoBrowserDependency` (S10/S12, N1):
    * Helper `forbiddenModule(path string) bool` with deny roots: `github.com/mxschmitt/playwright-go`, `github.com/playwright-community/playwright-go`, `github.com/microsoft/playwright-go`, `github.com/go-rod`, `github.com/ysmood`. Boundary rule: exact match on the root, or the root followed by `/`.
    * Run `go list -mod=readonly -deps ./cmd/mcp-server-duckduckgo` and `go list -mod=readonly -m all`; skip neither on error (fail with the command's output). Fail listing every offending path.
    * Subtest `TestNoBrowserDependency_Matcher` — table-driven: synthetic module lines including `github.com/go-rod/rod v0.116.2` (fail), `github.com/ysmood/fetchup` (fail), `github.com/playwright-community/playwright-go` (fail), `github.com/go-rod-go`, `github.com/ysmoodx`, `github.com/example/rod` (pass), and the clean baseline `go.mod` snapshot with no forbidden entries (pass).
7. **No new assertions on `go.mod` file text** other than the tidy/audit above; string matching in `go.sum` breaks on the first cosmetic regeneration.

**Phase 2 exit criterion:** new tests pass one at a time and then with `./internal/engine ./internal/handler/search ./cmd/mcp-server-duckduckgo`; no references to deleted symbols remain (`grep -rn 'playwrightFetch\|browserFetch\|playwrightCookie' --include=*.go .` prints nothing).

### Phase 3 — Records and documentation amendments

1. `docs/decisions/0004-MADR-move-playwright-to-maintained-module.md`: set `status: superseded by 0026-MADR-challenge-engine-l1-scope-and-browser-removal.md`; do not edit its body.
2. `docs/decisions/0013-MADR-harden-tool-schemas-and-repair-engine-defects.md`: append, before the existing `## Amendment 2026-11-29` section if any, a new section **Amendment 2026-12-26 — Playwright path superseded by 0026** stating exactly: which browser statements are superseded (Context defect 4 and 5 Playwright sentences; the Consequence preferring the Playwright fallback; the Confirmation bullets "A challenge test asserts … Playwright path" and "A Playwright cookie-sync test …"; state-table rows "HTML endpoint returns 202 + anomaly modal" and the UA blacklist clause where it names walking through browser flows); that the cookie risks named there were removed rather than fixed by this change; that tests added in Phase 2 replace them; and that all other `0013` decisions stand. Do not renumber, reorder or re-word any existing row or heading.
3. `docs/README.md`: add `| [0026](decisions/0026-PLAN-challenge-engine-l1-scope-and-browser-removal.md) | PLAN | Remove the browser fallback and bound the challenge engine to pure-Go L1 (proposed) |` after the `0026-MADR` row; keep 0004 outcome row as history; keep 0026 MADR row literal title match. Keep line count under markdownlint limits.
4. Verify `docs/architecture.md` and both guides render no remaining browser reference: `grep -n -i 'playwright\|go-rod\|headless\|browser' docs/architecture.md docs/guides/*.md` returns nothing except the `mcp-tools.md` CAPTCHA-detection phrase (challenge markers are still detected; acceptable and unchanged) and `updating.md` (asserts no browser — keep).

**Phase 3 exit criterion:** `python3 scripts/check_records.py --check-all` passes; `make markdownlint` passes; `grep -rn -i -e playwright -e go-rod -e ysmood` over `cmd internal go.mod docs/guides docs/architecture.md docs/README.md` shows nothing beyond references the MADR and this plan themselves name (Phase 3 steps 1–4 govern what is allowed to remain).

### Phase 4 — Verification and fleet gate

1. Local gates (session host):
    * `git status --short` captured; expected edited/deleted/added list matches the In-scope list; nothing else.
    * `gofmt -l` over changed Go files: empty.
    * `go vet ./...`; `go build ./...`.
    * `make mod-check`.
    * `make test-single` is not a target; single-package runs: `go test -count=1 -v ./internal/engine ./internal/handler/search ./cmd/mcp-server-duckduckgo ./internal/store ./internal/util`.
2. Full suite on a clean host, per `available-dev-hosts`: `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any -- go test -count=1 ./...` (queues behind other work; do not start a second heavy run). If the tool reports exit 75 (unavailable) repeatedly, run `run-heavy --no-queue` locally for the session host only if the owner so instructs; otherwise stop and report.
3. Builds: `CGO_ENABLED=0 go build -trimpath -tags netgo -ldflags "-s -w" -o <scratch>/mcp-server-duckduckgo-linux-amd64 ./cmd/mcp-server-duckduckgo`; also `make darwin-arm64` and `make windows-amd64`. Sizes and `go version -m` recorded.
4. Linux smoke (fleet, network-restricted to localhost where available, or at minimum on `<linux-host>`/`run-on-host --need linux`): copy binary; run `identity`; run a stdio `initialize` → `notifications/initialized` → `tools/list` round trip and assert `tools` contains `search_web` and `search_news`; assert no child process names match `chrome|chromium|playwright|node` for the smoke's lifetime (`ps` check on the host after the run); assert no network access beyond stdio by running with proxy variables `HTTP_PROXY=http://127.0.0.1:9 HTTPS_PROXY=http://127.0.0.1:9` and confirming both round trips still succeed.
5. **Plant gates** (all in a scratch copy under `/tmp`, tree untouched; record outcomes):
    * P1 matcher plant: feed the matcher a synthetic module list containing `github.com/go-rod/rod` — must fail; feed a boundary lookalike (`github.com/go-rod-go`) — must pass.
    * P2 web plant: in scratch, delete the `e.recordCAPTCHA(...)` call from the 202 branch — `TestDDGWebSearch202Challenge` must fail.
    * P3 fetch plant: make the challenge branch pass the body through without the warn or change status back to 200-only — revert S6 fix shape — `TestFetchContent_ChallengeMarkerKeepsBody` or `TestFetchContent_Forbidden` must fail as applicable (pick the S5 plant: force status 200 on 403 — `TestFetchContent_Forbidden` must fail).
    * P4 dependency plant: `go get github.com/go-rod/rod@v0.116.2` in the scratch copy — `TestNoBrowserDependency` must fail; then `git checkout go.mod go.sum` in the scratch. Do not run steps this way against the real tree.
6. `make verify` if the sibling `go-shared` checkout exists at `../go-shared` at the SHA named in `.github/workflows/ci.yml`; otherwise run `make mod-check fmt-check lint vet test vuln check-records markdownlint` and record `disclosure-check: skipped (GO_SHARED absent)`. `make vuln` needs network for the vulnerability DB; if unavailable, record it exactly as such — do not claim it passed.
7. Final sweep: `git diff --stat` printed to the owner; expected file list matches scope; hand list of anything intentionally deferred (release notes for the next release; `0027` remains proposed).

**Phase exit:** all assertions recorded under **Execution record**, with command lines and observed output, not summaries of intent.

## Rollback

`git stash`/`git revert` of this work (all changes are one logical unit; the go.sum change rides with it) restores pre-change behaviour. `0013`, `0004` and `docs/README.md` amendments revert with the same revert. No persistent state migration exists: deleting a browser path changes no files under the user cache directory, and the server never created any lock it must release. If a probe regression appears on the fleet host, revert only Phase 2/4 gates locally; never “temporarily” re-add the browser.

## Completion Criteria

* MADR state table rows S1–S21 each map to a named passing test, command, or explicit `out of scope` reason recorded in **Execution record**.
* No `internal/engine` browser symbols or browser dependency path exist; `go list -m all` shrinks as reported by `make mod-check` (expect ≈23 fewer modules; tie out actual numbers, do not assert a hard count).
* Full suite green on a clean host; `make mod-check` green; `markdownlint` and `check_records` green; builds and the six or more binary gates above green.
* `0013` amendment present and correctly linked both ways; `0004` shows `superseded by`; `docs/README.md` carries the PLAN row.
* Execution record filled per phase, including plants P1–P4 and every skipped gate with its reason.
* Owner has authorised the final commit(s); nothing is pushed without a new owner instruction.

## Execution record

_Placeholders to be filled only at execution time — not to be edited while status is `proposed`._

| Phase | Host | Command (abbreviated) | Result | Notes |
| :---- | :--- | :-------------------- | :----- | :---- |
| 1 | | | not run | |
| 2 | | | not run | |
| 3 | | | not run | |
| 4 | | | not run | |

Deviations (each dated, with why and what changed): none recorded.

## State table → test mapping

| Row | Pinning |
| :-- | :------ |
| S1 | `TestDDGWebSearch202Challenge` |
| S2 | `TestDDGWebSearch200Challenge` |
| S3 | `TestDDGWebSearch202NoChallenge` |
| S4 | unchanged `TestWebSearch` |
| S5 | `TestFetchContent_Forbidden` |
| S6 | `TestFetchContent_ChallengeMarkerKeepsBody` |
| S7 | unchanged `TestFetchContent_Success` |
| S8 | `TestFetchContent_ScriptOnlyIsEmpty` + `TestFetchURLEmptyIsError` |
| S9 | unchanged per-endpoint tests; Phase 1 step 3 grep gate |
| S10 | `TestNoBrowserDependency` + builds/smoke (S14) |
| S11 | `TestNoBrowserDependency`; existing jar tests unchanged and green |
| S12 | `TestNoBrowserDependency` + absence of code path (grep gate) |
| S13 | manual: noted in completion summary; no code path may delete user files |
| S14 | `make build`, `make linux`, `make darwin-arm64`, `make windows-amd64`; Linux smoke (Phase 4) |
| S15 | `make mod-check` and inspection of `go.sum` in the commit diff |
| S16 | no flag added; `grep -n 'playwright\|browser' *.go` returns nothing in non-test, non-record sources; state explicitly in handoff |
| S17 | process row: documented out-of-scope; no test |
| S18 | `0013` amendment + `0004` status + `git show` review of the commit |
| S19 | `TestFetchContent_PreviewReadErrorClosesBody` |
| S20 | `fetch_outcomes_test.go` 403 rows |
| S21 | `TestDDGWebSearchOtherStatusWithChallenge` |
