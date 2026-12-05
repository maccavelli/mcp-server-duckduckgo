---
status: proposed
date: 2026-12-05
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

Not started.
