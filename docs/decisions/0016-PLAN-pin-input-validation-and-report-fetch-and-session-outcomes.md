---
status: in-progress
date: 2026-12-07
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

## Verification

Red and green output per phase in the execution record; suite exit 0; gates exit 0.

## Rollback

Each phase is one commit; revert it. Nothing stores a response.

## Completion Criteria

1. V1–V15 each map to a green test that was seen red (or already green for the
   0013 cases, as stated), and every plant was caught.
2. The guide is updated and the docs index lists this pair.
3. The MADR is `accepted`, and this PLAN is `implemented` only when every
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

Phases 2 and 3 remain unstarted. This PLAN is `in-progress`.
