---
status: accepted
date: 2026-12-05
decision-makers: repository owner
consulted: "this repository at 0c11bc5; mcplib v1.6.0 and jsonschema-go v0.4.3 module source"
informed: "callers of the search tools and of fetch_url"
---

# Pin input validation on every search tool and report fetch and session outcomes in the result

## Context and Problem Statement

GitHub issue #1 ("Input validation gaps and inconsistent output") exercised all
five search tools through the magictools gateway and listed seven findings. Each
is re-verified at `0c11bc5` on 2026-12-05 below. Finding 4 (two JSON shapes) is
decided in
[0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](0015-MADR-make-format-authoritative-with-one-shared-result-shape.md),
whose result type this record extends.

| Finding | Status at HEAD | Evidence |
| :--- | :--- | :--- |
| 1 Empty `query` accepted | gone — fixed in `738b253` (v1.4.0) under 0013 | schema `minLength: 1` (`internal/util/schema.go:35-38`); trim and reject (`internal/handler/search/tools.go:69-74`, `internal/handler/media/tools.go:59-64`); `TestWireEmptyQueryRejected` and `TestHandleWhitespaceQueryRejected` pass (`go test` run 2026-12-05) |
| 2 Invalid `format` falls back | gone — same fix | real `enum` at `schema.go:27-29`; `TestWireInvalidFormatRejected`. The prose enum the reporter saw came from a stale gateway schema (magictools 0031) and a sub-server older than v1.4.0, which answered `Found 0 web results for ''` |
| 3 `max_results: 0` means default | gone — same fix | `minimum: 1`, `maximum: 50`, `default: 5` (`schema.go:30-34`); `TestWireMaxResultsBounds` covers 0 and 51. Negative, very large and fractional values are untested |
| 5 `fetch_content` failures only in the content string | holds | an error string replaces the content (`search/tools.go:160-164`); the engine writes the placeholder `[No readable content extracted]` (`internal/engine/fetch.go:215,330`) and the inline note `[Content truncated at 15,000 characters]` (`:223-226`); the summary never mentions fetches (`search/tools.go:97-99`) |
| 6 `session_id` not echoed | holds | accepted through mcplib v1.6.0 `UniversalBaseInput` (`input.go:6-8`, aliased at `internal/util/mcp_helpers.go:6`); no handler reads it |
| 7 Trailing `{}` | not this repository | origin pinned in 0015's findings table: mcplib `signal.go:46-53` plus magictools `proxy_postprocess_helpers.go:69-81`; decided in magictools 0030 |
| Not tested: `search_videos` with `json`/`hybrid` | covered by 0015 R10 | one assertion over all five tools |
| Not tested: slow or unreachable fetch URLs | covered by row V13 below | existing 15 s fetch budget (0013) |

## Decision Drivers

* Validation is the same on every tool and is pinned by one shared assertion,
  not by one test per tool written by copy-paste.
* A failed or empty fetch is data the caller can test, not prose inside
  `content`.
* Presentation stays out of the data: a truncation note belongs in the markdown
  rendering, not inside a JSON string.
* Correlation identifiers either round-trip or are not accepted.
* No backward-compatibility engineering.

## Considered Options

* Structured per-result fetch status and an echoed `session_id`
* A response-level error list, leaving the per-result content unchanged
* Leave fetch outcomes in `content`, and document the placeholders
* For `session_id` (DDG-3): echo it and log it; log it only; or stop accepting it

## Decision Outcome

Chosen option: "Structured per-result fetch status and an echoed `session_id`",
because it puts each outcome next to the result it describes, removes the
placeholder strings from data, and makes the issue's correlation check possible
from the client side. The owner accepted this record on 2026-12-05 and ruled
DDG-3 (row V14).

Each `SearchResult` gains `fetch_status` (`ok`, `empty`, `truncated` or `error`)
and `fetch_error` (set only with `error`, bounded to 300 characters). Both are
present only when `fetch_content` is true. The summary reports the count, for
example `Found 2 news results for 'x'; content fetched for 0 of 2`. `fetch_url`
treats an empty extraction as a tool error.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| V1 | `query` is `""` or whitespace, any of the five tools | decided — tool error (held since 0013) | `TestEveryToolRejectsInvalidInput/query` (table over the registry; replaces the per-tool copies) | remove `MinLength` |
| V2 | `format` outside the enum, any tool | decided — tool error naming the enum | `TestEveryToolRejectsInvalidInput/format` | delete the enum |
| V3 | `max_results` is 0, -1, 51 or 1000000000 | decided — tool error | `TestEveryToolRejectsInvalidInput/max_results` | remove `Minimum` |
| V4 | `max_results` is 2.5 | decided — tool error (`integer`) | same test, case `fraction` | make the field `float64` |
| V5 | unknown argument (for example `bypass_minification`) | decided — tool error (`additionalProperties: false`, jsonschema-go `infer.go:248`) | same test, case `unknown_field` | set `AdditionalProperties` to nil |
| V6 | `fetch_content` true, page extracted | decided — `fetch_status: ok`, `content` set | `TestFetchStatusOK` | omit the status |
| V7 | `fetch_content` true, extraction empty | decided — `fetch_status: empty`, `content` omitted; the placeholder string is gone from the engine | `TestFetchStatusEmpty` | keep the placeholder |
| V8 | `fetch_content` true, content over 15,000 characters | decided — `fetch_status: truncated`, `content` holds the first 15,000 characters with no inline note; the markdown rendering prints "truncated at 15,000 characters" | `TestFetchStatusTruncated` | keep the inline note |
| V9 | `fetch_content` true, fetch fails (HTTP error, timeout, CAPTCHA, refused scheme) | decided — `fetch_status: error`, `fetch_error` holds the message capped at 300 characters, `content` omitted | `TestFetchStatusError` (fake engine for each failure kind) | write the error into `content` |
| V10 | `fetch_content` false or omitted | decided — neither field present | `TestFetchStatusAbsentWithoutFetch` | always emit the status |
| V11 | `fetch_content` true | decided — the summary states fetched-of-total | `TestSummaryReportsFetchCount` | old summary |
| V12 | `fetch_url`, extraction empty | decided — tool error `no readable content at <url>` | `TestFetchURLEmptyIsError` | return the placeholder text |
| V13 | `fetch_url` or a result fetch exceeds the existing 15 s budget | decided — error result or `fetch_status: error` with a timeout message; the budget is unchanged | `TestFetchStatusError/timeout` | swallow the timeout |
| V14 | `session_id` supplied (non-empty) (DDG-3) | decided 2026-12-05, decision-maker: owner — "Echo it in the response and log it (Recommended)": the value appears as top-level `session_id` in the result and in the call's log line | `TestSessionIDEchoed`, `TestSessionIDLogged` | drop it from the result; drop it from the log |
| V15 | `session_id` absent or `""` | decided — no field in the result | `TestSessionIDAbsent` | emit `""` |
| V16 | trailing `{}` | out of scope — magictools 0030 P9 | — | — |
| V17 | `session_id` supplied (non-empty) on `search_images` or `search_videos` | decided 2026-12-09, decision-maker: owner — option A: same as V14 (echo in the result and log it) on both media tools | `TestMediaSessionIDEchoed`, `TestMediaSessionIDLogged` | leave media without echo/log |
| V18 | `session_id` absent or `""` on `search_images` or `search_videos` | decided 2026-12-09 — same as V15: no field in the result | `TestMediaSessionIDAbsent` | emit `""` |

### Confirmation

Every test is written first and run on a scratch clone at HEAD. V1–V5 already
pass for the cases 0013 covered; the PLAN shows each new case failing (V3's -1 and
1e9, V4, V5 on media), and shows each plant caught. V6–V15 fail on today's code
by construction.

Amendment 2026-12-09, execution of Phase 2 at `e2e7043`: V10 and V15 already
matched the decided outcome, because `fetch_status`, `fetch_error`, and
`session_id` were absent. `TestFetchStatusAbsentWithoutFetch` and
`TestSessionIDAbsent` passed on the pre-edit scratch clone. The other eight
rows failed there. The V10 and V15 plants were caught. This does not change
the outcomes.

Amendment 2026-12-09, owner option A: V14/V15 apply to `search_images` and
`search_videos` as well (rows V17/V18). The original PLAN left
`internal/handler/media/tools.go` out of scope; that carve-out is closed by
PLAN Phase 4.

Amendment 2026-12-10, execution of Phase 4 at `335ef55`: V18 already matched
the decided outcome, because media results had no `session_id` field.
`TestMediaSessionIDAbsent` passed on the pre-edit scratch clone. V17 failed
there: the result JSON had no `session_id`, and the call log was empty. The
V17 and V18 plants were caught. This does not change the outcomes.

## Consequences

* Good, because a client can count fetch failures without parsing prose.
* Good, because one table-driven test covers validation on every tool.
* Good, because the issue's correlation check works from the client side.
* Neutral, because 15,000 characters stays the content cap; only the note moves.
* Bad, because a caller that greps `content` for the placeholder strings breaks;
  nothing does.

## Pros and Cons of the Options

### Structured per-result fetch status and an echoed `session_id`

* Good, because each outcome sits on its result.
* Bad, because it adds two optional fields to the shared result type.

### A response-level error list

* Good, because results stay untouched.
* Bad, because the caller must join errors to results by URL, and `content`
  still carries placeholders.

### Leave outcomes in `content`

* Good, because it costs nothing.
* Bad, because it is the defect the issue reports.

### `session_id`: log only (considered for DDG-3, not chosen)

* Good, because the result shape does not change.
* Bad, because the client still cannot confirm correlation, which is the issue.

### `session_id`: stop accepting it (considered for DDG-3, not chosen)

* Good, because nothing is accepted that is not used: dropping
  `UniversalBaseInput` lets the closed schema reject it.
* Bad, because it breaks with the fleet base input that magictools tools and
  mcplib share.

## More Information

### Owner ruling, 2026-12-05

Decision-maker: owner. **DDG-3** (V14): "Echo it in the response and log it
(Recommended)". The options not chosen are under Pros and Cons above.

Contract SC, DDG-1, DDG-2 and SEQ are in 0015. This record's PLAN runs after
0015's Phase 1, because both change `models.SearchResult`.
