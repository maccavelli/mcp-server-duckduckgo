---
status: accepted
date: 2026-12-07
decision-makers: repository owner
consulted: "this repository at 0c11bc5; mcp-server-magictools at 7f7d955; go-sdk v1.8.0, mcplib v1.6.0 and jsonschema-go v0.4.3 module source; go-mcp-lib at d3e08cc (read only)"
informed: "callers of the five search tools, directly and through the magictools gateway"
---

# Make `format` authoritative with one representation per format and one result shape for every search tool

## Context and Problem Statement

GitHub issue #2 ("format is not authoritative") measured `search_web` with
`max_results: 2` on the v1.4.0 binary over raw stdio: `json` 1890 B (the same
JSON twice), `markdown` 715 B, `hybrid` 4724 B (the rendering twice plus the
data). Issue #1 finding 4 adds that `search_images` returns a different JSON
shape from the other tools. This record decides the response shape. Input
validation and per-result outcomes are
[0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md](0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md).

### Findings re-verified at `0c11bc5` (2026-12-05)

`git diff --stat v1.4.0..HEAD -- internal` touches only `internal/engine/news.go`,
so every handler line the issue cites is unchanged.

| Finding | Status at HEAD | Evidence |
| :--- | :--- | :--- |
| D1 `json` sends the payload twice | holds | `internal/util/schema.go:95-105` sets `Content` and returns `out`; go-sdk v1.8.0 `mcp/server.go:468` puts `out` in `StructuredContent` and synthesises text only when `res.Content == nil` (`:477-480`). The issue cited `:466-484`; the lines drifted, the behaviour did not |
| D2 `hybrid` is the most expensive | holds | `internal/handler/search/tools.go:116-118` and `internal/handler/media/tools.go:116-118`: `ResultsMD` is set, then the whole object is serialised into the text block and into `structuredContent` |
| D3 the rendered-field name is shared by nobody | holds, with one correction | `results_md` at `internal/models/models.go:35,68`; the gateway reads `markdown_payload` (`mcp-server-magictools` `internal/handler/proxy_handlers.go:682-690`). `docs/guides/mcp-tools.md:13` does name `results_md`, but only as a field, not as a contract |
| D4 no lever for one representation | holds | no argument selects a single representation; mcplib v1.6.0 `hardened.go:180-183` turns a nil `Content` into an empty slice, which is why 0013 added the explicit fallback |
| D5 enum-as-prose moved | holds; its test criterion is already met | the enum is set at `internal/util/schema.go:27-29`; `internal/handler/search/schema_contract_test.go:70-117` and the media contract test already assert a real `enum` and no `,enum=` suffix. The remaining stale text is magictools report 0014 F6, amended under that repository's 0031 record |
| #1.4 two JSON shapes | holds | `SearchResponse` (`models.go:33-41`, `data.type`, `url`, `image_url`, `thumbnail`) versus `SearchResponse20` (`models.go:66-74`, `data.version: "2.0"`, `page_url`, `media_url`, `thumbnail_url`); videos copy `url` into `media_url` (`media/tools.go:84-87`) |
| #1.7 trailing `{}` | not this repository | a scratch replay through magictools `PostProcessResponse` (scratch clone, throwaway test) produced the `{}` block from mcplib v1.6.0 `signal.go:46-53` (an appended `{"__orchestrator_signal":…}` text block when `MCP_ORCHESTRATOR_OWNED=true`) after magictools `internal/handler/proxy_postprocess_helpers.go:69-81` deletes the key and re-marshals the empty map. Decided in magictools 0030 |

### What the module source gives for free

* go-sdk v1.8.0 typed tools: `mcp.AddTool[In, Out]` (`mcp/server.go:603-609`)
  infers `outputSchema` from a concrete `Out` (`:387-393`), validates every
  structured result against it (`:464-467`), and stores the marshalled bytes as
  `StructuredContent` (`:468`). With `Out = any` no output schema is declared,
  which is today's case: both handlers return `any`.
* A pointer `Out` returned as nil is replaced by the zero value of its element
  type (`:446-452`), and that branch does not look at `IsError`. A handler that
  returns `res.SetError(...)` with a nil `*Out` therefore ships a zero-valued
  `structuredContent` on an error result. Returning a Go `error` takes the
  `:425-433` path, which builds an error result with no structured content.
* jsonschema-go v0.4.3 closes every struct object (`additionalProperties:
  false`, `jsonschema/infer.go:248`) and treats the `jsonschema` tag as a
  description only. `ForOptions.TypeSchemas` (`infer.go:26-42`) maps a Go type to
  a schema, so a typed `Format` string can carry its own `enum`.
* mcplib v1.6.0 `HardenedAddTool` is a thin wrapper over the generic
  `mcp.AddTool` (`hardened.go:95-102`), so a typed `Out` works through it today.
* The MCP 2025-06-18 tools specification (cited at go-sdk `server.go:472`):
  when a tool declares an output schema, servers MUST return conforming
  structured results; a tool that returns structured content SHOULD also return
  the serialised JSON as text. Declaring `outputSchema` therefore puts
  `structuredContent` on every success, including a markdown one.
* go-mcp-lib 0016 (accepted, `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`)
  names this repository as its pilot consumer and keeps the same typed-tool
  behaviour (FA01, FA28), injects no text for a structured-only result (FA06),
  omits `structuredContent` on `isError` (FA27) and moves the orchestrator
  signal into `_meta` (FA17). The design below is written against that shared
  API so the later dependency change does not reshape it. Both published
  `v0.1.0` module manifests declare `go 1.27.0`; R25 records the resulting
  floor change.

### Shared presentation contract (identical in both repositories)

This block appears word for word in mcp-server-duckduckgo
`docs/decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`
and mcp-server-magictools
`docs/decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md`.
A change to one is a change to both. Owner decision **SC**: decided on
2026-12-05 by the owner, who chose "A tool that declares a 'format' enum owns
its presentation; the gateway passes it through (Recommended)", which is
Option A below.

Question: when a sub-server offers its caller a presentation choice, who renders
the response on its way to the agent, and which field, if any, marks a response
as already rendered?

* **Option A (chosen): the declaring tool owns presentation; no rendered
  field.** A tool declares that it renders its own output by declaring an input
  property named `format` whose schema has an `enum`. For such a tool the gateway
  forwards `content` and `structuredContent` as received, whether the call set
  `format` or left the tool to apply its own default. It applies only its byte cap
  and raw-payload offload, never `transformToHybrid` and never a prepended block.
  A tool that declares no such property gets the gateway's rendering, which
  replaces the text block that serialises `structuredContent` instead of
  prepending to it. A rendering travels only in `content` text. No field inside
  `structuredContent` carries one, so the fleet documents no rendered-field name;
  duckduckgo removes `results_md`. The key the contract depends on is the `format`
  property with its `enum`: duckduckgo pins it in a `tools/list` schema test, and
  magictools pins the rule with one fixture tool that declares `format` and one
  that does not. Cost: the gateway reads the stored input schema on each call,
  which `ResolveToolSchema` already does (magictools `internal/db/badger.go:1356`).
  A third-party tool whose `format` means something else is forwarded unrendered;
  nothing is lost. The gateway's `markdown_payload` fast path stays for its
  current producers (brainstorm and go-modernizer, per `proxy_handlers.go:679-681`)
  until a record in those repositories retires it.
* **Option B (considered, not chosen): the gateway owns presentation; one
  standard field, `markdown_payload`.** Sub-servers return data. A server that pre-renders puts the
  rendering in a top-level `markdown_payload` string inside `structuredContent`,
  the key the gateway already reads. duckduckgo renames `results_md` to
  `markdown_payload`, and `format` stops having any effect behind the gateway.
  Cost: the rendering stays in the data channel, which D2 identifies as the
  defect, and `format: json` still comes back as markdown through the gateway
  (M4 unresolved).
* **Option C (considered, not chosen): per-call steering plus one standard
  field (the issue author's M4 (c)+(b)).** The gateway skips re-rendering only when the call carries a value for
  the tool's declared `format`. `markdown_payload` is the standard key for servers
  without `format`, and duckduckgo renames `results_md`. Cost: a call that omits
  `format` is still rendered twice, the contract has two mechanisms, and a
  rendering still sits in `structuredContent` for servers that use the key.

Why A: it makes `format` authoritative from end to end, including
when it is omitted. It needs no vocabulary beyond one property name, keeps
renderings out of the data channel, and meets every acceptance criterion in
duckduckgo #2 and magictools #2.

### Fleet standard this record builds toward

mcp-server-magictools
`docs/decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md`
adopts (owner ruling, 2026-12-05) declared schemas derived from Go types as the fleet contract: typed
`In`/`Out`, enums as typed constants, a declared `outputSchema`, and a gateway
that stores, revalidates, serves and trusts those schemas without importing any
server's types. The rows below make this repository the first server to meet
that standard.

## Decision Drivers

* One representation per view. No byte crosses the wire twice inside one view,
  and no rendering travels in the data channel.
* `format` means the same thing directly and behind the gateway (contract SC).
* Go types are the single source of truth for the input schema, the output
  schema, and the enum values.
* One result shape for all five search tools, pinned by one shared assertion
  rather than by copy-paste.
* No backward-compatibility engineering: the owner is the only caller, so names
  and shapes change cleanly, with no aliases and no readers for the old format.
* Every decided row has a test that is seen failing on the unfixed tree.

## Considered Options

* Typed result, declared `outputSchema`, `format` selects only the text view
* No output schema; three formats with one shape each (the issue's proposed shape)
* Typed result, declared `outputSchema`, `format` removed

## Decision Outcome

Chosen option: "Typed result, declared `outputSchema`, `format` selects only
the text view", because it gives the gateway a declared output contract to store,
serve and validate (the fleet standard in magictools 0033). It also matches the
go-mcp-lib API this repository adopts next (FA28), and a caller gets the
rendering it asked for with no duplicated bytes. The owner accepted this record
on 2026-12-05 and ruled on SC, DDG-1, DDG-2 and SEQ; each ruling is a row of the
state table (R17–R19, R21).

### Shape after this record

Before (search, `format: hybrid`), one object serialised into the text block and
again as `structuredContent`:

```json
{"summary": "Found 2 web results for 'golang'", "results_md": "# web Search Results…",
 "data": {"type": "web", "metadata": {"query": "golang", "total_count": 2, "search_type": "web"},
          "results": [{"title": "…", "url": "https://go.dev/", "description": "…"}]}}
```

Before (images): `data.version: "2.0"` and results carrying `page_url`,
`media_url` and `thumbnail_url`.

After, for all five tools, the `structuredContent` of every success (`Out =
models.SearchResponse`):

```json
{"summary": "Found 2 images results for 'gopher'",
 "query": "gopher", "search_type": "images", "endpoint": "DuckDuckGo", "total_count": 2,
 "results": [{"title": "…", "url": "https://page.example/", "media_url": "https://img.example/a.png",
              "thumbnail_url": "https://img.example/t.png", "source": "…"}]}
```

* `data`, `data.type` (a duplicate of `search_type`), `version` and
  `results_md` are removed. `url` is always the page; `media_url` is set only when
  it differs from `url`; `thumbnail` and `image_url` become `thumbnail_url` and
  `media_url`.
* `format` is the typed `models.Format` with the constants `json`, `markdown`
  and (DDG-2) `structured`. Its schema `enum` comes from the type through
  `ForOptions.TypeSchemas`, not from a list repeated in `SearchInputSchema`.

| `format` | `content` | `structuredContent` | 2-result wire, from the issue's sizes |
| :--- | :--- | :--- | :--- |
| `json` | the compact JSON text (the spec's SHOULD fallback, kept deliberately) | data | about 1862 B |
| `markdown` | the markdown rendering | data (the spec's MUST, since an output schema is declared) | about 1646 B |
| `structured` (DDG-2) | empty array, set explicitly so the SDK adds nothing (`server.go:477`) | data | about 931 B |

`hybrid` is removed: with a declared output schema, `markdown` is what `hybrid`
meant. The issue's criterion "hybrid ≤ json + a small constant" is carried by
`markdown`.

### Consequences of the outcome

* This record amends two rows of
  [0013-MADR-harden-tool-schemas-and-repair-engine-defects.md](0013-MADR-harden-tool-schemas-and-repair-engine-defects.md):
  "`format` is `hybrid`, `json`, or `markdown`" (the enum changes) and
  "Success with `format=json` or `hybrid`" (`hybrid` is removed; the `json`
  text fallback stays). 0013 is not rewritten.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| R1 | `format: json` | decided — text block is the compact JSON of the result; `structuredContent` is the same data; JSON-equal | `TestFormatJSONShape` | drop the text block |
| R2 | `format: markdown` | decided (DDG-1 a) — text block is the markdown rendering; `structuredContent` is the data | `TestFormatMarkdownShape` | return a nil `Out` |
| R3 | `format: structured` | decided (DDG-2 a, amended by R22) — raw `content` is `[]` in standalone and orchestrated modes; `structuredContent` is the data | `TestFormatStructuredOnly` | inject telemetry into `content` |
| R4 | `format: hybrid` or any other string | decided — the schema enum rejects it as a tool error that names the enum | `TestWireRemovedFormatRejected` | add `hybrid` back to the constants |
| R5 | `format` omitted | decided — `DDG_DEFAULT_FORMAT`, else `json` (0013's precedence kept) | existing `TestHandleFormatEnvPrecedence`, extended to all five tools | ignore the variable |
| R6 | `DDG_DEFAULT_FORMAT` set to a value outside the enum | decided — start-up fails with an error naming the variable and the allowed values; no silent fallback to `json` | `TestDefaultFormatEnvValidated` | fall back to `json` |
| R7 | `tools/list` for any search tool | decided — declares an `outputSchema`, identical across the five tools (one Go type) | `TestOutputSchemaSharedAcrossTools` | give media its own `Out` |
| R8 | any success | decided — no key inside `structuredContent` holds a rendering (`results_md` is gone) | `TestNoRenderingInStructuredContent` | restore `ResultsMD` |
| R9 | the result's JSON keys | decided — the shape above, pinned by a golden of one fixture per tool | `TestResultShapeGolden` (`testdata/result_shape.golden`) | rename `url` to `page_url` in media |
| R10 | the same `format` on web, news, books, images and videos | decided — same shape and same block layout, through one table-driven assertion over the registry | `TestEveryToolSameShapePerFormat` | keep media's own format switch |
| R11 | fixed 2-result fixture, bytes on the in-memory wire | decided — `markdown` total ≤ `json` total; `structured` total ≤ half the `json` total + 64 B; `json` text JSON-equal to `structuredContent` | `TestFormatWireBytes` | put the markdown inside `structuredContent` |
| R12 | the `format` property in `tools/list` | decided — a real `enum` of exactly the `models.Format` constants; no `,enum=` prose (D5 criterion, already met, kept) | `TestSearchToolSchemaContract`, `TestMediaToolSchemaContract` (extended) | delete the `TypeSchemas` entry |
| R13 | a `models.Format` constant the handler does not handle | decided — impossible: one switch over the constants, with a test that calls every constant | `TestEveryFormatHandled` | add a constant without a case |
| R14 | video result whose media URL equals the page URL | decided — `media_url` omitted | `TestVideoMediaURLNotDuplicated` | restore the `media/tools.go:84-87` copy |
| R15 | search with zero hits | decided — `results` is `[]`, never `null`; output validation passes | `TestZeroResultsEmptyArray` | return a nil slice (go-sdk then fails output validation with a JSON-RPC error) |
| R16 | engine or validation error | decided — the handler returns a Go `error`, so the result is `isError` with no `structuredContent` (`server.go:425-433`) | `TestErrorResultHasNoStructuredContent` | return `res.SetError` with a nil `*Out` (`:446-452` ships a zero struct) |
| R17 | gateway presentation rule (SC) | decided 2026-12-05, decision-maker: owner — "A tool that declares a 'format' enum owns its presentation; the gateway passes it through (Recommended)". This repository keeps the `format` property with its `enum` (R12) and puts no rendering in `structuredContent` (R8) | `TestSearchToolSchemaContract`, `TestMediaToolSchemaContract`; gateway side magictools 0030 P1, P2 | rename the `format` property |
| R18 | output-schema choice (DDG-1) | decided 2026-12-05, decision-maker: owner — "Declare it; formats json and markdown (plus a structured-only value) (Recommended)" | `TestOutputSchemaSharedAcrossTools`, `TestFormatMarkdownShape` | return `Out = any` |
| R19 | one-representation lever (DDG-2) | decided 2026-12-05, decision-maker: owner — "A 'structured' format value that sends no text block (Recommended)" | `TestFormatStructuredOnly` | leave `Content` nil |
| R20 | trailing `{}` through the gateway | out of scope — magictools 0030 row P9; the source-side cure is the metadata signal in R22 | — | — |
| R21 | order against go-mcp-lib adoption (SEQ) | superseded 2026-12-07 by R22 — the owner approved the clean pilot migration after readiness assessment | consumer adoption pair and Phase 0 gate | import an untagged go-mcp-lib commit |
| R22 | orchestrated `structured` output | decided 2026-12-07, decision-maker: owner — raw `content` is empty in standalone and orchestrated modes; telemetry uses result metadata, never content | `TestStructuredEmptyWhenOrchestrated` | append a signal text block |
| R23 | explicit empty, null, wrong-typed or whitespace format input | decided 2026-12-07 — rejected as a tool error naming the allowed values; omitted remains R5 | `TestMalformedFormatRejected` | accept an empty string |
| R24 | recovered handler panic | decided 2026-12-07 — sanitized `isError`, no structured output, subsequent calls continue | `TestRecoveredPanicHasNoStructuredContent` | propagate the panic value |
| R25 | published go-mcp-lib pilot on the declared Go floor | decided 2026-12-06, decision-maker: owner — use `go-mcp-lib v0.1.0` and `fleet/v0.1.0` without a local replace; both declare `go 1.27.0`, so this module's floor and `MOD_VERSION` become `1.27.0`, superseding 0007's `1.26.11` floor | `go list -m all`, `go mod tidy -diff`, `go.mod` and `Makefile` assertions | restore `go 1.26.11` while retaining either dependency |
| R26 | Windows lock setup or release fails | decided 2026-12-07, decision-maker: owner — check open, lock, close, truncate, write and unlock errors; failed setup closes the file; release always closes and clears `globalLock`; use the cleaned caller-supplied lock path with owner-only permissions, matching non-Windows behavior | `TestWindowsLockErrors`, existing `TestTryLock`; Windows `go test ./internal/lifecycle` and pre-add lint | discard any error or leave `globalLock` pointing at a closed file |
| R27 | retry-body tests run slowly enough that their two-second test context expires | decided 2026-12-07, decision-maker: owner — retain the three-response closure assertion but remove the artificial two-second parent deadline: one- and two-second backoffs mean attempt 3 cannot begin before that deadline. Use `t.Context()`; production request and retry budgets do not change | `TestFetchRetryClosesEveryBody`, `TestVQDRetryClosesEveryBody`; repeated runs and Windows pre-add | restore `context.WithTimeout(..., 2*time.Second)` in either test |

### Confirmation

Each test above is written first and run against `0c11bc5` to show it failing,
on a scratch clone, never by dirtying the tree. The PLAN records the failure
text. `docs/guides/mcp-tools.md` states the contract: the formats, the shape,
the absence of a rendered field, and the `format` property as the key the
gateway reads.

## Consequences

* Good, because `json` carries one serialisation plus the documented spec
  fallback, `markdown` carries one rendering plus the data, and `structured`
  carries the data once.
* Good, because the gateway can store, serve and validate a declared output
  schema, and every tool shares it.
* Good, because the enum, the schema and the handler switch come from one Go type.
* Neutral, because `hybrid` disappears; its meaning lives on as `markdown`.
* Bad, because a `markdown` success now also carries the data (about 931 B more
  than today's 715 B for two results). Whether the host shows `structuredContent`
  to the model decides whether this costs tokens or only wire bytes; the PLAN
  records that observation when the owner runs the live check.
* Bad, because every caller that parses the old keys breaks; by the standing
  principle, nothing reads the old shape.

## Pros and Cons of the Options

### Typed result, declared `outputSchema`, `format` selects only the text view

* Good, because it gives an output contract the gateway can validate (magictools 0033).
* Good, because it matches go-mcp-lib FA28, so adoption is a dependency change.
* Bad, because the markdown-only response (715 B) no longer exists.

### No output schema; three formats with one shape each

* Good, because `markdown` stays the cheapest response, as the issue proposed.
* Bad, because the output shape is pinned only by tests and prose; the gateway
  has nothing to validate against or serve.
* Bad, because `hybrid` and `markdown` differ only in whether data is attached,
  which is the lever DDG-2 gives more cleanly.

### Typed result, declared `outputSchema`, `format` removed

* Good, because it is the smallest contract: every success is markdown plus data.
* Bad, because a caller can no longer get a JSON text view or a structured-only
  response, and contract SC loses the property it keys on.

## More Information

### Owner rulings, 2026-12-05

Decision-maker: owner. Each ruling is a state-table row; the options not chosen
stay under Considered Options and Pros and Cons, and in the shared contract
block.

* **SC** (R17): "A tool that declares a 'format' enum owns its presentation;
  the gateway passes it through (Recommended)".
* **DDG-1** (R18): "Declare it; formats json and markdown (plus a
  structured-only value) (Recommended)".
* **DDG-2** (R19): "A 'structured' format value that sends no text block
  (Recommended)".
* **SEQ** (R21): "Build now on go-sdk v1.8.0, using only the typed API
  go-mcp-lib keeps (Recommended)". Superseded on 2026-12-07 by R22 after the owner approved the assessed migration recommendation.

### Owner rulings, 2026-12-07

Decision-maker: owner. The migration assessment recommended a clean pilot on published `go-mcp-lib` `v0.1.0` and `fleet/v0.1.0`. The owner said "proceed", which approves that recommendation and these amendments:

* **R22:** raw `content` is empty for `structured` in both standalone and orchestrated modes. Telemetry uses result metadata, not content.
* **R23:** explicit empty, null, wrong-typed and whitespace format values are rejected. An omitted value remains R5.
* **R24:** a recovered panic is a sanitized error result without structured output, and later calls continue.

Issue texts: GitHub issues #1 and #2 of this repository, and issue #2 of
mcp-server-magictools. Related records: mcp-server-magictools
`docs/decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md`
(gateway half),
`docs/decisions/0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md`
(stale schemas), and
`docs/decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md`
(fleet standard).

### Amendment 2026-12-06 — execute Phase 1 on the published migration

The owner approved this PLAN's Phase 1 and authorized its commit and push to
`main`: "both recommended options. both plans approved both madr accepted.
approved to commit and push to main this session". R25 resolves the migration
prerequisite: the local and published module manifests require Go 1.27.0. The
old Phase 1 gate that asserted no go-mcp-lib dependency contradicted the
approved pilot and is replaced by a positive version and floor gate. R1–R19
and R22–R25 are pinned by Phase 1's red-first tests and plants; the shared
assertion, wire-byte measurements, golden fixtures and Phase 3 suite remain in
their existing phases. R26, added on 2026-12-07, includes the Windows lock
repairs required by the selected Windows pre-add run. R27, added the same day
on the owner's "find and fix the flake amend the madr and plan. proceed"
instruction, corrects the retry tests' artificial two-second deadline without
changing production retry or request budgets.
