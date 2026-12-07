---
status: proposed
date: 2026-12-07
associated-madr: "0015-MADR-make-format-authoritative-with-one-shared-result-shape.md"
---

# Implement the authoritative `format` and the shared result shape

Associated MADR: [0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](0015-MADR-make-format-authoritative-with-one-shared-result-shape.md)

## Goal

All five search tools register one typed result (`models.SearchResponse`) that
declares an `outputSchema`. `format` is a typed enum whose values each produce
one representation per view, and no rendering travels inside
`structuredContent`. Every decided row (R1–R19 and R22–R24) has a test. New assertions are seen failing first; preserved behavior is recorded as baseline-green and then fails on its plant.

## Scope

In: `internal/models/models.go`, `internal/util/schema.go`,
`internal/handler/search/tools.go`, `internal/handler/media/tools.go`, the
handler tests, a new `internal/handler/contract_test.go` package-level test (or
the equivalent under `internal/registry`) that walks every registered search
tool, `testdata/result_shape.golden`, `docs/guides/mcp-tools.md`,
`docs/architecture.md`, `docs/README.md`.

Out: input-validation and fetch-outcome rows (0016), except format states decided by R23, and any magictools file. The approved pilot migration is in scope: `go-mcp-lib` `v0.1.0`, `fleet/v0.1.0`, and the startup and test files required by R6 and R22–R24.

## Grounding Reference

Re-ground every line at HEAD before Phase 1, and record any drift as a dated
deviation:

* `internal/models/models.go:8-22` (`SearchResult`), `:33-41`
  (`SearchResponse`, `results_md` at `:35`), `:66-74` (`SearchResponse20`,
  `:68`), `:96-104` (`MediaResult20`).
* `internal/util/schema.go:22-40` (`SearchInputSchema`, enum at `:27-29`),
  `:95-105` (`JSONTextResult`).
* `internal/handler/search/tools.go:47-53` (`Input`), `:67-122` (`Handle`;
  format default `:78-83`; switch `:111-121`).
* `internal/handler/media/tools.go:41-46` (`MediaInput`), `:58-122` (`Handle`;
  video `media_url` copy `:84-87`; switch `:111-121`).
* go-sdk v1.8.0 `mcp/server.go:387-393` (output schema from `Out`), `:425-433`
  (Go error → error result), `:446-452` (zero value for a nil pointer `Out`),
  `:464-468` (validate, store), `:477-485` (text synthesis).
* jsonschema-go v0.4.3 `jsonschema/infer.go:26-42` (`TypeSchemas`), `:248`
  (closed objects).
* mcplib v1.6.0 `hardened.go:95-102`, `:180-183`.

## Prerequisites

* The MADR is `accepted` (2026-12-05). The owner ruled SC, DDG-1, DDG-2 and
  SEQ as recommended; the phases below implement those rulings (R17–R19, R21).
* The owner approves this PLAN. It stays `proposed` until then.
* ~~SEQ: build on go-sdk v1.8.0 and mcplib v1.6.0 only.~~ Superseded 2026-12-07: use published `go-mcp-lib` `v0.1.0` and `fleet/v0.1.0`, without a local replace.
* Unit tests green at HEAD: `go test ./internal/handler/... ./internal/util
  ./internal/models` passed on 2026-12-05 (five packages `ok`).
* No new dependency. `jsonschema-go` is already a direct requirement.

## Phase 1 — typed result and format type (red first)

1. Re-ground the lines above.
2. On a scratch clone at HEAD, write the R1–R16 tests and run them, then record
   each failure below. Expected red: R1 passes today (the existing JSON shape);
   R2, R3, R4, R6, R7, R8, R9, R10, R11, R13, R14, R15 and R16 fail. Copy the
   tests into the tree only after the red run is recorded.
3. `models`: replace `SearchResponse`/`SearchResponse20`/`MediaResult20` with
   one flat `SearchResponse` and one `SearchResult` per the MADR's shape. Add the
   `Format` string type with the constants `FormatJSON`, `FormatMarkdown` and
   `FormatStructured`, plus `FormatValues()`. Keep one `ToMarkdown` that
   renders images and videos through the same `SearchResult` fields.
4. `util`: derive the enum through `jsonschema.ForOptions{TypeSchemas:
   {reflect.TypeFor[models.Format](): {Type: "string", Enum: FormatValues()…}}}`;
   delete the literal list at `schema.go:27-29`. Delete `JSONTextResult`.
5. Handlers: the signature becomes `(…) (*mcp.CallToolResult,
   *models.SearchResponse, error)`. Errors return a Go `error` (R16). The
   switch: `json` → `Content` holds the compact JSON; `markdown` → `Content`
   holds the rendering; `structured` → `Content: []mcp.Content{}`. Every branch
   returns the result as `Out`. `results` is never nil (R15).
6. Validate `DDG_DEFAULT_FORMAT` once at start-up against `FormatValues()` and
   fail start with an error naming it (R6).
7. R21 gate: `go list -m all` shows `github.com/modelcontextprotocol/go-sdk
   v1.8.0` and no `go-mcp-lib` module.
8. Exit criterion: allocated R1–R19 and R22–R24 checks green; plants caught; `make pre-add-check FILES="…"` passes. Engine production files stay untouched; the existing engine test is migrated with the model change.

## Phase 2 — the shared assertion, bytes and golden

1. `TestEveryToolSameShapePerFormat` and `TestOutputSchemaSharedAcrossTools`
   walk `registry.Global` and register every search tool on one in-memory
   server.
2. `TestFormatWireBytes` marshals each `CallToolResult` for the fixed
   two-result fixture and asserts R11's inequalities. The PLAN records the
   measured bytes.
3. `TestResultShapeGolden` writes and compares `testdata/result_shape.golden`
   (regenerated only with `UPDATE_GOLDEN=1`), one fixture per tool.
4. Plants: apply each plant from the MADR table on a scratch copy and record that
   its test fails. Never plant in the tree.
5. Exit criterion: every plant caught, every row green.

## Phase 3 — docs, gates, records

1. `docs/guides/mcp-tools.md`: rewrite the format section. List the three
   formats and the blocks each sends; state that no field carries a rendering
   and that `format` with its `enum` is the key the gateway reads (contract SC);
   give the result shape and the removal of `hybrid`. `docs/architecture.md`:
   update the response description.
2. Full suite through `~/.agents/skills/available-dev-hosts/scripts/pick-host`
   and `scripts/run-on-host` (a heavy run: one at a time per host).
3. `make check-records`, `make markdownlint`, `make pre-add-check` on every
   touched Go file, the disclosure check over the outgoing commits.
4. Owner step (live): after the owner installs the build, one `search_web` per
   format through the gateway, recording the block layout and whether the host
   shows `structuredContent` to the model. This answers the MADR's markdown-cost
   question. Agents never run a built magictools binary.
5. Exit criterion: no blocker, every decided row tested, plants caught,
   execution record written.

## Verification

* Red output before each fix and green output after, recorded per phase.
* Suite exit 0 on the picked host; gates exit 0.

## Rollback

Each phase is one commit. Reverting Phase 1 restores the old shapes and
`hybrid`; nothing persists a response, so there is no data to migrate. The
gateway half (magictools 0030) keys on the declared `format` property, which
exists before and after, so either repository can roll back alone.

## Completion Criteria

1. R1–R19 and R22–R24 each map to a green test or gate, with new assertions seen red and preserved behavior pinned by plants.
2. R20 stays referenced to magictools 0030 P9.
3. `docs/guides/mcp-tools.md` documents the contract; `docs/README.md` lists this pair.
4. This PLAN moves to `complete` only when every criterion above is met.

## Execution Record

Not started. The MADR was accepted on 2026-12-05; this PLAN awaits the owner's approval.

### 2026-12-07 — readiness amendments

The owner approved the assessed migration recommendation and the record amendments. This PLAN now includes the published-tag pilot and R22–R24. No source implementation has started.
