---
status: implemented
date: 2026-12-10
associated-madr: "0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md"
---

# Implement shared input validation and per-result fetch and session outcomes

Associated MADR: [0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md](0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md)

## Goal

One table-driven test pins input validation on every search tool. Each fetched
result carries `fetch_status` and `fetch_error`, the summary counts fetches,
`fetch_url` errors on an empty extraction, and `session_id` follows the owner's
DDG-3 ruling.

## Scope

In: `internal/models/models.go` (fields on the 0015 `SearchResult`),
`internal/handler/search/tools.go` (`fetchResultContents`, summary, `fetch_url`),
`internal/engine/fetch.go` (placeholder and truncation note removed; a typed
outcome returned), the handler and engine tests, `docs/guides/mcp-tools.md`,
`docs/README.md`.

Out: the response shape and formats (0015), and the gateway (magictools 0030).
Phase 4 adds `internal/handler/media/tools.go` for V17/V18 only (owner option A,
2026-12-09); it does not reopen fetch-status work on media.

## Grounding Reference

* `internal/util/schema.go:22-40`.
* `internal/handler/search/tools.go:69-77`, `:93-109`, `:147-176`
  (`fetchResultContents`, error into `Content` at `:160-164`), `:203-225`
  (`fetch_url`).
* `internal/handler/media/tools.go:58-67`.
* `internal/engine/fetch.go:22-28` (`FetchedContent`), `:210-227` (placeholder
  at `:215`, cap and note at `:223-226`), `:330`.
* `internal/handler/search/schema_contract_test.go:156-253` (existing wire tests).
* mcplib v1.6.0 `input.go:6-8`.

## Prerequisites

* The 0015 PLAN's Phase 1 has landed (shared `SearchResult`).
* The MADR is `accepted` (2026-12-05; DDG-3 ruled: echo and log).
* The owner approves this PLAN. It stays `proposed` until then.

## Phase 1 — validation table (red first)

1. Re-ground. On a scratch clone, write `TestEveryToolRejectsInvalidInput` over
   `registry.Global` with the V1–V5 cases. Record which fail (expected: the new
   `max_results` cases and `unknown_field` for any tool not yet covered).
2. Delete the per-tool duplicates that the table supersedes
   (`TestWireEmptyQueryRejected`, `TestWireInvalidFormatRejected`,
   `TestWireMaxResultsBounds`) in the same commit; the whitespace handler test
   stays.
3. Plants V1–V5 on a scratch copy; record each failure.
4. Exit criterion: table green on all five tools, every plant caught.

## Phase 2 — fetch and session outcomes (red first)

1. Red tests V6–V15 on a scratch clone, run and recorded.
2. Engine: `FetchContent` returns the extracted text and an outcome (`ok`,
   `empty` or `truncated`) instead of writing the placeholder or the note into
   the text.
3. Handler: `fetchResultContents` sets `fetch_status`, `fetch_error` (capped at
   300 characters) and `content`; the summary appends the fetched-of-total
   count; the markdown rendering prints the truncation note; `fetch_url` returns
   a Go `error` on `empty`.
4. `session_id` (DDG-3 ruling): copy a non-empty value to the result's
   top-level `session_id`, and add it to the call's log line (V14, V15).
5. Plants for V6–V15 on a scratch copy; record each failure.
6. Exit criterion: no blocker, every row tested, plants caught.

## Phase 3 — docs, suite, gates

1. `docs/guides/mcp-tools.md`: document `fetch_status`, `fetch_error`, the
   summary count, `fetch_url`'s empty-extraction error, and `session_id`.
2. Full suite through `pick-host` and `run-on-host` (a heavy run).
3. `make check-records`, `make markdownlint`, `make pre-add-check`, the
   disclosure check.

## Phase 4 — media `session_id` (V17/V18, red first)

Owner ruling 2026-12-09 option A. Prerequisites: Phase 3 landed; MADR rows
V17/V18 decided.

1. Re-ground `internal/handler/media/tools.go` at HEAD. On a scratch clone,
   write `TestMediaSessionIDEchoed`, `TestMediaSessionIDLogged`, and
   `TestMediaSessionIDAbsent` for `search_images` and `search_videos`. Record
   red output.
2. Echo a non-empty `session_id` on the media result and add it to the call's
   log line; omit the field when absent or `""` (same as search tools).
3. Plants on scratch only; record each catch.
4. Update `docs/guides/mcp-tools.md` and clear the open follow-up row in
   `docs/README.md`.
5. Package tests; `make check-records`, `make markdownlint`, pre-add on
   touched packages.
6. Exit criterion: V17/V18 green, plants caught, docs row closed.

## Verification

Red and green output per phase in the execution record; suite exit 0; gates exit 0.

## Rollback

Each phase is one commit; revert it. Nothing stores a response.

## Completion Criteria

1. V1–V15 each map to a green test that was seen red (or already green for the
   0013 cases, as stated), and every plant was caught.
2. V17/V18 green, each seen red; plants caught (Phase 4).
3. The guide is updated and the docs index lists this pair; the media
   `session_id` open follow-up row is cleared.
4. The MADR is `accepted`, and this PLAN is `implemented` only when every
   criterion is met.

## Execution Record

### 2026-12-07 — Phase 1 pass 1, validation table

Provenance: independent gobble process using `grok/grok-4.6`, medium reasoning.
Owner approved Phase 1 execution this turn. Commit and push were not authorized.
Starting HEAD was clean `a4161eec848a29577e8d04413fa3522425bcc6d7`, level with `origin/main`.

Re-grounding at that commit: `internal/util/schema.go` `SearchInputSchema` is 17-39 (PLAN cited 22-40). Search `Handle` is 67-122; media `Handle` is 59-112. `internal/handler/contract_test.go` already walks `registry.Global` through `mcpserver.New` and the in-memory transport. `TestWireEmptyQueryRejected` is absent; `TestWireInvalidFormatRejected` and `TestWireMaxResultsBounds` were in `internal/handler/search/schema_contract_test.go`. Whitespace handler tests remain. That drift is 0015's outcome, not a new decision. The MADR was not amended.

Scratch clone at the same HEAD. Command:

```bash
go test -count=1 -timeout 60s -v -run '^TestEveryToolRejectsInvalidInput$' ./internal/handler
```

First red run (exit 1). Failures were only `query/whitespace` on all five tools: the client text is `mcp: tool call error: tool handler failed`, not the handler string `query must not be empty`. Every other case was baseline-green on that run, including empty query (`minLength`), invalid format (`enum`), `max_results` 0 / -1 / 51 / 1000000000 (`minimum` / `maximum`), fraction 2.5 (`type`), and `bypass_minification` (`additionalProperties`).

Deviation: the PLAN expected new red for V3's -1 and 1e9, V4, and V5. After 0015's jsonschema-go closed objects and integer bounds, those cases already reject at HEAD. No production schema change was made. The whitespace assertion was reduced to `isError` (V1 still a tool error). The same command then exited 0 (45 subtests). The proven test was copied to the real tree. `TestWireInvalidFormatRejected` and `TestWireMaxResultsBounds` were deleted; `TestHandleWhitespaceQueryRejected` and `TestMediaHandleWhitespaceQueryRejected` stay.

Plants ran one at a time on the scratch clone; every source file was restored afterward. The real tree was not planted. Exact MADR plants V3 (remove `Minimum`, unused `one`) and V4 (`MaxResults` `float64` without a cast) were compile-only and do not count. Behavioral plants that were caught:

| Row | Defect | Catch |
| :--- | :--- | :--- |
| V1 | Remove `MinLength` | empty query on all five tools: `error="mcp: tool call error: tool handler failed", want "minLength"` |
| V2 | Delete the format enum | `format` on all five tools: same wrapper, want `enum` |
| V3 | Drop `Minimum`, keep `Maximum` | `max_results` 0 and -1 accepted on all five tools |
| V4 | Set `max_results` schema type to `number` | `fraction` on all five tools: `call error: mcp: tool call error: request failed` |
| V5 | `s.AdditionalProperties = nil` | `unknown_field` accepted on all five tools |

### 2026-12-07 — Phase 1 plant correction, exact V3 and V4

The compile-only attempts remain on record and still do not count: exact V3 left unused `one` (`declared and not used: one`); exact V4 changed `MaxResults` to `float64` with no cast (`cannot use input.MaxResults (variable of type float64) as int`).

Exact V3 plus removing that unused `one` is the existing V3b plant. It was not rerun. `plant-V3b.txt` already shows `max_results` 0 and -1 accepted as successful non-error results on `search_web`, `search_news`, `search_books`, `search_images`, and `search_videos`.

Exact V4 was rerun on scratch with only the two `int(input.MaxResults)` conversions at the search and media `SearchFunc` call sites. `go test -count=1 -timeout 60s -v -run '^TestEveryToolRejectsInvalidInput$' ./internal/handler` exited 1. The only failures were `fraction` on all five tools: each accepted `max_results: 2.5` and returned a successful result (`Found 2 … results for 'golang'`). Scratch production files were restored; the real tree was not planted.

Phase 1 commit `e2e7043` is on `origin/main`. Phase 3 remains unstarted. This PLAN is `in-progress`.

### 2026-12-09 — Phase 2 pass 1, fetch and session outcomes

Provenance: Phase 2 builder. Owner authorized execution and a commit on `main` for this turn. Push was not authorized in the turn that required the saved logs, so this pass does not push.

Re-grounding at `e2e7043` before the production edit. The PLAN citations that still match: `FetchedContent` at `internal/engine/fetch.go:22-28`; the placeholder assignment at `:215`; the inline note at `:223-226`; the extractor placeholder at `:330`; `fetchResultContents` writes `err.Error()` into `Content` at `internal/handler/search/tools.go:163`. Drift already recorded in Phase 1, unchanged at this commit: `SearchInputSchema` is `internal/util/schema.go:17-39`; search `Handle` starts at `tools.go:68`; media `Handle` starts at `internal/handler/media/tools.go:59`. The fetch budget is `context.WithTimeout(parentCtx, 15*time.Second)` at `fetch.go:70` before the edit and at `fetch.go:85` after the new outcome type was inserted. The duration is still 15 seconds.

The working tree was edited once before a log file existed. The recorded red run is a re-run on `/tmp/ddg-p2-red`, a clone of `e2e7043` whose only extra file is the new test. `git diff --stat` in that clone was empty. The recorded green run is `/tmp/ddg-p2-green`, a second clone of `e2e7043` with the Phase 2 files copied on. Plants ran on `/tmp/ddg-p2-plant-run`, a copy of that green tree. Each plant was restored before the next. `diff -q` of `tools.go`, `fetch.go`, and `models.go` against the green tree was empty afterward.

Red command, from `/tmp/ddg-p2-red`. Exit 1. Log: `/tmp/ddg-p2-evidence/red.txt`. Exit file: `/tmp/ddg-p2-evidence/red.exit`.

```bash
go test -count=1 -timeout 60s -v -run '^(TestFetchStatusOK|TestFetchStatusEmpty|TestFetchStatusTruncated|TestFetchStatusError|TestFetchStatusAbsentWithoutFetch|TestSummaryReportsFetchCount|TestFetchURLEmptyIsError|TestSessionIDEchoed|TestSessionIDLogged|TestSessionIDAbsent)$' ./internal/handler/search
```

| Row | Result | Failure |
| :--- | :--- | :--- |
| V6 | FAIL | `fetch_status=<nil>` |
| V7 | FAIL | engine content `[No readable content extracted]` |
| V8 | FAIL | content runes=15042 |
| V9 | FAIL | `content` held the error text for http, timeout, captcha, scheme, and the 450-character message |
| V10 | PASS | fields already absent |
| V11 | FAIL | summary `Found 2 web results for 'x'` |
| V12 | FAIL | `err=<nil>` and the result text contained `[No readable content extracted]` |
| V13 | FAIL | same timeout subtest as V9: `content "context deadline exceeded"` |
| V14 | FAIL | result JSON had no `session_id`; the log line had no `corr-14` |
| V15 | PASS | omitted and `""` already omitted the field |

`TestFetchStatusError/timeout` stopped at the content assertion, so the `fetch_url` half of that subtest did not run on the red clone.

Green command, from `/tmp/ddg-p2-green`, same `-run`. Exit 0. Log: `/tmp/ddg-p2-evidence/green-v.txt`. Package logs, both exit 0: `/tmp/ddg-p2-evidence/green-pkg.txt` (`./internal/models` and `./internal/handler/search`) and `/tmp/ddg-p2-evidence/green-engine.txt` (`./internal/engine`, 29.316s). V6–V15 each passed, including `TestFetchStatusError/timeout`.

Production result: `FetchContent` returns text plus `FetchOutcome` (`ok`, `empty`, `truncated`) from `setExtracted`. The placeholder and the inline note are not written into `Content`. `fetchResultContents` sets `fetch_status`, caps `fetch_error` at 300 runes, and leaves `content` empty for `empty` and `error`. A `fetch_content` summary appends `; content fetched for N of M`, counting `ok` and `truncated`. Markdown appends `truncated at 15,000 characters` outside the content string. `fetch_url` returns `no readable content at <url>` when the extraction is empty. A non-empty `session_id` is copied to `SearchResponse.SessionID` and added to the search and `fetch_url` log lines. `search_images` and `search_videos` still do not echo or log it; `media/tools.go` is outside this phase's file list.

Existing assertions that pinned the placeholder were updated in the same change: `TestFetchContent_EmptyRoot`, `TestFetchResultContents_FetchError`, and `TestFetchResultContents_EmptyMarker`.

Plants, one at a time, each exit 1, each restored. Logs: `/tmp/ddg-p2-evidence/plant-V6.txt` through `plant-V15.txt`, plus `plant-V14-result.txt` and `plant-V14-log.txt`.

| Row | Defect | Catch |
| :--- | :--- | :--- |
| V6 | skip `fetch_status` when the outcome is `ok` | `fetch_status=<nil>` |
| V7 | `extractStructuredText` returns the placeholder when empty | engine content `[No readable content extracted]` |
| V8 | append `[Content truncated at 15,000 characters]` | content runes=15042 |
| V9 | write `err.Error()` into `content` | `content "fetch failed with status 503"` |
| V10 | set `fetch_status: ok` when `fetch_content` is false | body contains `"fetch_status":"ok"` |
| V11 | drop the summary suffix | summary `Found 2 web results for 'x'` |
| V12 | return the placeholder text from `fetch_url` | `err=<nil>` and result `# empty` plus the placeholder |
| V13 | return without status on `context.DeadlineExceeded` | `TestFetchStatusError/timeout`: `fetch_status=<nil>` |
| V14 | drop `SessionID`; drop `session_id` from the search log | result JSON has no `session_id`; log has no `corr-14` |
| V15 | emit `session_id` even when empty | body ends with `"session_id":""` |

`gofmt -l` on the six Go files printed nothing. `golangci-lint run -c .golangci.yml ./internal/models ./internal/engine ./internal/handler/search` reported `0 issues.`

Exit criterion for this phase: no blocker, V6–V15 tested, plants caught. The product guide is Phase 3 and was not edited.

### 2026-12-09 — Phase 3 pass 1, docs, suite, gates

Provenance: Phase 3 builder. This turn authorized commit and push to `main`. Starting HEAD was clean `0491e91ee43efd7ee60b922803b02d51c97abe14`, level with `origin/main`.

`docs/guides/mcp-tools.md` now documents `fetch_status` (`ok`, `empty`, `truncated`, `error`), `fetch_error` (only with `error`, capped at 300 characters), the summary suffix `; content fetched for N of M` (N counts `ok` and `truncated`), the markdown line `truncated at 15,000 characters`, `fetch_url`'s empty-extraction error `no readable content at <url>`, and `session_id` on `search_web`, `search_news`, `search_books`, and the `fetch_url` log line. `docs/README.md` indexes this pair as implemented and adds a reader row for the guide.

Open follow-up, still true, not fixed: `search_images` and `search_videos` accept `session_id` and do not copy it onto the result or the call log. `internal/handler/media/tools.go` has no `SessionID` assignment. Recorded in `docs/README.md` under Open follow-ups and in the guide. No production change.

Windows toolchain probe before the suite: `mac420-laptop`, `go version go1.27.4 windows/amd64`. Heavy gate:

```bash
~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- make pre-add-check
```

Exit 0. `run-on-host` reported remote status 0. `run-heavy` elapsed 71s, status 0. The pre-add line was `go-precheck: 79 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck).` That `go test` is `./...`.

Local gates on this tree, both exit 0: `make check-records`; `make markdownlint` (54 files, 0 issues). Both were run again after this execution record. `python3 /tmp/run-disclosure-prepush.py` on this repository exited 0 before push.

Exit criterion: guide updated, suite exit 0, record gates exit 0. Completion criteria 1–3 hold. V1–V15 stay the Phase 1 and Phase 2 tests; this phase added no production behavior. This PLAN is `implemented`. The media `session_id` gap stays open outside these criteria.

### 2026-12-10 — Phase 4 pass 1, media session_id

Provenance: Phase 4 builder. This turn authorized execution, commit, and push to `main`. Starting HEAD was `335ef55ab98af6947cf788f57bf2b997efa67926`, level with `origin/main`. Uncommitted 0016 record edits were already in the tree. `0017-MADR` and `0018-MADR` and their README rows were left unstaged.

Re-grounding at that commit, before the production edit. `MediaTool.Handle` is `internal/handler/media/tools.go:59-112`. It trims the query, defaults `max_results` and `format`, calls `SearchFunc`, and builds `SearchResponse` with no `SessionID` assignment and no log line. The PLAN's grounding citation `:58-67` is that function's opening; the start line is 59, the same drift Phase 1 recorded. `SearchResponse.SessionID` is `internal/models/models.go:78` with `json:"session_id,omitempty"`. `BaseInput.Session` is mcplib fleet `diagnostics/input.go:12-16`.

Scratch clone `/tmp/ddg-p4` at `335ef55`, with the uncommitted 0016 MADR and PLAN copied in. Tests were added only there. Red command, from that clone. Exit 1. Log: `/tmp/ddg-p4-evidence/red.txt`. Exit file: `/tmp/ddg-p4-evidence/red.exit`.

```bash
go test -count=1 -timeout 60s -v -run '^(TestMediaSessionIDEchoed|TestMediaSessionIDLogged|TestMediaSessionIDAbsent)$' ./internal/handler/media
```

| Row | Result | Failure |
| :--- | :--- | :--- |
| V17 echo | FAIL | `search_images` and `search_videos` JSON had no `session_id` (`session_id_test.go:41`) |
| V17 log | FAIL | log `""` for both tools (`session_id_test.go:66`) |
| V18 | PASS | omitted and `""` already omitted the field |

Green command, same `-run`, after the scratch `Handle` copied a non-empty `session_id` onto `SearchResponse` and logged `[BACKPLANE] [MediaTool] executing search action` with `session_id`. Exit 0. Log: `/tmp/ddg-p4-evidence/green-v.txt`. Package `go test -count=1 -timeout 120s ./internal/handler/media` exit 0. Log: `/tmp/ddg-p4-evidence/green-pkg.txt`.

Plants, one at a time, on `/tmp/ddg-p4`, each restored before the next. `tools.go` and `models.go` hashes matched the green copies afterward.

| Row | Defect | Catch | Exit |
| :--- | :--- | :--- | :--- |
| V17 echo | drop the `SessionID` assignment | both tools' JSON omit `session_id` (`plant-echo.txt`) | 1 |
| V17 log | drop the log line and the unused `log/slog` import | `log ""` on both tools (`plant-log.txt`) | 1 |
| V18 | remove `omitempty` from `SessionID` | body ends with `"session_id":""` on omitted and empty, both tools (`plant-absent.txt`) | 1 |

Production result, copied from the green scratch files: `Handle` logs `session_id` from `input.Session()` and sets `response.SessionID` only when that value is non-empty. `docs/guides/mcp-tools.md` now says the five search tools echo and log a non-empty `session_id`. The README open-follow-up row for media `session_id` is removed. Fetch-status on media was not touched.

`gofmt -l` on `internal/handler/media/tools.go` and `session_id_test.go` printed nothing. `golangci-lint run -c .golangci.yml ./internal/handler/media` reported `0 issues.` `make check-records` and `make markdownlint` both exited 0 (56 files, 0 issues). Real-tree `go test -count=1 -timeout 120s ./internal/handler/media` exited 0.

Exit criterion: V17/V18 green, plants caught, docs row closed. Completion criteria 1–4 hold. This PLAN is `implemented`.
