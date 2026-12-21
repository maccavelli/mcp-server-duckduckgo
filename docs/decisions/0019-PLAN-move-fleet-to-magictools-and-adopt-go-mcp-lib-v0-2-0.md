---
status: implemented
date: 2026-12-21
associated-madr: "0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md"
---

# Implement the fleet move to magictools fleet v0.2.0 on Go 1.27.5, then go-mcp-lib v0.2.0 and the release

*Title amended 2026-12-19 (record pass 4): it read "… then go-mcp-lib v0.2.0 and the release". The slug and filenames
keep `v0-2-0`.* *Title restored 2026-12-20 (record pass 6): go-mcp-lib withdrew `v0.1.1`.*

Associated MADR: [0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md](0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md)

Record pass 2 (2026-12-18): the review's ten defects fixed and the owner's rulings applied; see the MADR's "Record
passes".

Record pass 3 (2026-12-18): the owner's answers to the five questions pass 2 left applied, and nothing else; see the
MADR's "Record passes".

Record pass 4 (2026-12-19): the owner's ruling "Cut go-mcp-lib v0.1.1 now (Recommended)" applied: Phase 2 takes
go-mcp-lib `v0.1.1`, not `v0.2.x`; rows Q0a, Q0b, Q12b, Q15 and F12 (open) added; see the MADR's "Record passes".

Record pass 5 (2026-12-19): the owner's ruling on F12, "Newest fleet tag on core v0.1.x (Recommended)", applied to
Phase 2 step 0 and its plants; rows F12a and F12b added; go-mcp-lib's same-day ruling that `v0.1.1` declares
`go 1.27.5` noted. No MADR row is open.

Record pass 6 (2026-12-20): go-mcp-lib's owner ruled "Switch to v0.2.0 (Recommended)", withdrawing `v0.1.1`. Phase 2
takes the highest unretracted go-mcp-lib `v0.2.x` again and the newest fleet release tag (F12's narrowing withdrawn);
its entry gate, selection, plants and exit criterion are amended below. Phase 1's CI result is recorded. No MADR row
is open.

## Goal

* Phase 1: `main` builds on go1.27.5 with `golang.org/x/net v0.64.0` and imports
  the fleet packages from `github.com/maccavelli/mcp-server-magictools/fleet
  v0.2.0`; govulncheck is clean; CI is green.
* Phase 2: `main` requires the highest unretracted go-mcp-lib ~~`v0.2.x`~~ ~~`v0.1.N`, N of at
  least 1 (*amended 2026-12-19*)~~ `v0.2.x` (*restored 2026-12-20*), and the newest magictools fleet tag ~~(F12 open)~~ ~~that still requires go-mcp-lib core `v0.1.x` (*F12, ruled 2026-12-19*)~~ (*F12's narrowing withdrawn 2026-12-20; F10 checks its core requirement*); a param-less and a null-params `ping` succeed through
  `mcpserver.New` at protocol revisions `2025-06-18` and `2025-11-25`; the live gateway
  stops respawning this server every 30 seconds.
* Phase 3: release `v1.5.0` carries all of it, with the break and the Windows risk in
  its notes.
* Every decided row of the MADR's state table has its test or gate, seen failing
  on a broken input.

## Scope

In, Phase 1: `go.mod`, `go.sum`, `Makefile:1`, the seven Go files of row F1
(import lines only), a new `cmd/mcp-server-duckduckgo/pins_test.go`,
`docs/guides/developing.md`, `docs/guides/mcp-tools.md`,
`docs/guides/connecting-a-client.md` (D3), `docs/README.md`, and
`docs/decisions/0007-PLAN-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md`
(frontmatter and one dated line).

In, Phase 2: `go.mod`, `go.sum`, the `core_module` and `fleet_module` expectations in
`pins_test.go`, a new `internal/mcpserver/server_test.go`, and, only under Q13 when the
evidence puts the cause in this server, the files its dated deviation entry names.

In, Phase 3: the tag, the release and its notes, written as the release is created (L8); this PLAN's execution record;
`go.mod` and `go.sum` only for a G6 raise.

Out: `.github/workflows/ci.yml` (C1: the owner made go-shared public instead, on
2026-12-18), any other source or test change, any new module, `VERSION` (D7), the 0007
MADR (D6), 0017 and 0018 (D8), `docs/guides/releasing.md` (L6), anything in
another repository (including the magictools change Q9b waits on), the MCP
configuration, and every installed binary. Agents never run an installed binary of
this server, magictools, gobble or mcremote.

## Grounding Reference

Every line the MADR cites, to re-ground at HEAD (or at the named revision) before each
phase (step 0); drift is a dated entry in the execution record.

This repository:

* `go.mod:3,5,11,12,19,26,35`; `go.sum:39-40`; `Makefile:1,122-124,126-132` (`vuln` at `:129-130`); `VERSION:1`;
  `selfupdate-release.json`.
* The F1 lines: `cmd/mcp-server-duckduckgo/serve.go:13-15`,
  `cmd/mcp-server-duckduckgo/serve_test.go:8`,
  `internal/handler/search/format_contract_test.go:9`,
  `internal/handler/system/tools.go:4`, `internal/handler/system/tools_test.go:6`,
  `internal/mcpserver/server.go:9`, `internal/util/mcp_helpers.go:3`.
* The fleet identifiers: `cmd/mcp-server-duckduckgo/serve.go:36,66,79,90,148`,
  `cmd/mcp-server-duckduckgo/serve_test.go:22,35`,
  `internal/handler/search/format_contract_test.go:156`,
  `internal/handler/system/tools.go:11,16,22`, `internal/handler/system/tools_test.go:12`,
  `internal/mcpserver/server.go:25-26`, `internal/util/mcp_helpers.go:6`.
* `cmd/mcp-server-duckduckgo/serve.go:72,123,132`; `internal/mcpserver/server.go:15-31`
  (`:16-21`, `:25-29`); `internal/handler/contract_test.go:103-140`.
* `cmd/mcp-server-duckduckgo/release_test.go:210-258` (`TestReleaseWorkflowPin`),
  `:260-290` (`TestMakefileVerify`), `:292-309` (`moduleRoot`).
* `.github/workflows/ci.yml:13-15,17-28,29-31,36-43,41,48-56`.
* `scripts/go-precheck.sh:45,73-75,225-227`.
* `docs/guides/developing.md:7`, `docs/guides/mcp-tools.md:188-189`,
  `docs/guides/connecting-a-client.md:9`, `docs/guides/releasing.md:5`,
  `docs/README.md:19-20,41-42,62` (`:60` at `18e0310`, before this pair's index rows).
* `docs/decisions/0006-PLAN-scaffold-agent-workspace.md:18`,
  `docs/decisions/0009-MADR-reorganize-the-documentation-tree.md:88`,
  `docs/decisions/0007-PLAN-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md:2,132-137`,
  `docs/decisions/0007-MADR-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md:126-131`,
  `docs/decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md:235,239`
  (R21, R25), `docs/decisions/0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md:88,458`.

Outside:

* The proxy and checksum database: fleet `v0.2.0` (`.info`, `.mod`, `@v/list`), x/net
  `v0.64.0`, go-mcp-lib `@v/list`, and (Phase 2) the selected core and fleet versions.
* go-mcp-lib `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md:37-46`;
  `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md:2,248,251`;
  commit `53010eb`. *Added 2026-12-19:* that 0019 MADR's amendment of 2026-12-19 (rows ~~R1 to R23~~ *R1 to R29; corrected 2026-12-19, text-only fix pass*) and its PLAN's
  Phase 5; go-mcp-lib `go.mod:3,5` and `transport/transport.go:46` at `v0.1.0`; the proxy's `@v/list`,
  `@v/v0.1.1.info` and the checksum-database entry for `v0.1.1`. *Added 2026-12-20 (record pass 6):* that 0019
  MADR's record pass 5 (the withdrawal of `v0.1.1`); go-mcp-lib `go.mod` at `main` (what `v0.2.0` tags); the proxy's
  `@v/list`, `@v/v0.2.0.info` and the checksum-database entry for `v0.2.0`; 0024 V25 and V28.
* magictools `docs/decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md:131`;
  `docs/reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md:24-49`
  (`:33-37`), `:186-192`, `:242`; `fleet/go.mod:3,5` at tag `fleet/v0.2.0`.
* go-shared `docs/decisions/0001-MADR-scaffold-go-shared-workspace.md:66,151`.
* go-selfupdate-lib at `70358cb`: `internal/cmd/selfupdate-release/plan.go:23`;
  `.github/workflows/build-selfupdate-release.yml:274-316`;
  `.github/workflows/publish-selfupdate-release.yml:358,405,419-435`.
* The coordinator's `ledger/follow-ups.md:468` (the magictools 0048 notice) and `:493`
  (the 2026-12-15 Go pin ruling).
* CI runs 49951817135, 50290988575 and 48558589295; the gateway's `ddg-search` stderr
  log and debug log (counts only, read-only).

## Prerequisites

* The MADR is `accepted` and this PLAN approved, and the owner has said `proceed`,
  `execute the plan` or `do phase N` for the phase. A `proposed` record is not
  enough. *Amended 2026-12-19:* ~~the MADR has one open row, F12, so it stays `proposed`
  until the owner answers it.~~ *(struck 2026-12-19, text-only fix pass, owner ruling
  "Text-only fix, I re-check (Recommended)": F12 was ruled in record pass 5, below)*
  Phase 2's entry waits on go-mcp-lib `v0.1.1` (Q0), which
  waits on that repository's 0019 Phase 5 ~~and its four open questions~~. *Amended
  2026-12-19 (record pass 5):* F12 is ruled and no row is open; the MADR stays
  `proposed` until the owner accepts it. go-mcp-lib's four questions are settled and its
  0019 ~~now has two open rows of its own (R24, R29), which its Phase 5 waits on~~
  *(text-only fix pass: R24 and R29 were ruled in its pass 3, verbatim "One adapted backport
  commit (Recommended)" and "Backport 494cf94's fix (Recommended)"; it has no open row and
  stays `proposed` until its owner accepts it, which its Phase 5 waits on)*. *Amended 2026-12-20 (record pass 6):*
  go-mcp-lib withdrew `v0.1.1` ("Switch to v0.2.0 (Recommended)"), so the wait on its 0019 Phase 5 above is void;
  Phase 2's entry waits on go-mcp-lib `v0.2.0` (Q0), which waits on that repository's 0024 and 0025 joint gates and
  tag, and, before them, its 0027 npm pin move. Phase 1 is done (below). Phase 2's last step also waits on magictools 0040's row S11 and Phase 7 being
  built and installed (Q9b). Phase 3 also waits on a publish step that accepts the
  release notes up front (L8).
* `main` is clean and level with `origin/main` except for the owner's own record
  commits.
* Shell runs one command at a time; edits that must land exactly, the plant
  harness, the CI log classifier and the log count are Python 3.12 standard-library
  scripts in a scratch directory, each asserting an anchor's count before it replaces
  it. Nothing is planted in the tree. Downloaded module zips go into their own empty
  directory and are read, never built or run, by a script kept elsewhere.
* Heavy runs go through `~/.agents/skills/available-dev-hosts/scripts/run-on-host`
  or `run-heavy`, one at a time per host. Single-package `go test` may run on this
  macOS machine directly. A new test that runs goroutines is repeated with
  `-race -count=50` under `GOMAXPROCS=2` on the Linux machine and this macOS
  machine before commit.
* Commits use `git commit --no-edit`, one per phase, after the pre-add checks, on
  the owner's word. Each push and the tag need the owner's word in that turn.

### CI failure classification

Before any re-run, every failed job's log (`gh run view <run-id> --log-failed` into a
scratch file) goes through one classifier script, in this order (MADR "Terms used by
the table"):

1. A line with the L2 crash signature: **stop, no re-run** (C5, H2).
2. The publish job, failed for any reason: **stop**, and never re-run, whatever
   step 4 would say (L7, confirmed in record pass 3; C7).
3. A first failing step of `Fetch go-shared`: run C1's visibility check; `PRIVATE` is
   **stop** (C1); `PUBLIC` falls through to 4.
4. An infrastructure failure (runner lost or cancelled, or a setup step failing
   before any build or test step): **re-run once** with `gh run rerun <run-id>
   --failed`, if this run has not been re-run already; otherwise **stop** (C7).
5. Anything else: **stop**.

The classifier is planted in Phase 1 step 8 with five scratch logs (signature, lost
runner, `Fetch go-shared` with a stubbed `PRIVATE`, a test failure, and a failed
publish job whose first failing step is a setup step, which must still be "stop", not
"re-run once"); each must get its expected answer. Every classification and re-run is recorded with run ID, attempt, job,
step and the deciding log line.

## Phase 1 — Go 1.27.5, x/net, fleet move, docs

1. **Step 0, re-ground and probe.** Re-ground every line in the Grounding Reference
   at HEAD. Re-run the read-only proxy checks for fleet `v0.2.0` (`.info`, `.mod`,
   checksum database) and x/net `v0.64.0`; a non-200 answer or a changed hash
   stops the phase. Probe each gate host without writing to it: `go version` and
   `go env GOTOOLCHAIN` (H3), golangci-lint `v2.15.0` at `$(go env GOPATH)/bin`,
   `python3`, `npx` (Linux and this macOS machine), Git Bash (Windows), and a go-shared
   checkout containing `scripts/check_disclosure.py` (Linux and this macOS machine;
   record the Linux path in the execution record as a description, not verbatim). A
   missing item stops the phase (H1); a Go below go1.27.5 with a `GOTOOLCHAIN` that
   allows no download stops it (H3).
2. **Red.** In a scratch clone at HEAD, add `cmd/mcp-server-duckduckgo/pins_test.go`
   and run
   `go test -count=1 -run 'TestModulePins|TestNoRetiredFleetPath|TestGuidesAgreeWithModule' ./cmd/mcp-server-duckduckgo`.
   Expected at `18e0310`, exactly:
   * **red**: `TestModulePins/go_directive`, `TestModulePins/no_toolchain_line`,
     `TestModulePins/x_net_floor`, `TestModulePins/fleet_module`,
     `TestNoRetiredFleetPath/go_sources`, `TestNoRetiredFleetPath/guides`,
     `TestGuidesAgreeWithModule/developing_go_line`,
     `TestGuidesAgreeWithModule/orchestrator_owned`;
   * **green**: `TestModulePins/core_module`, `TestModulePins/makefile_mod_version`
     (both `1.27.0` at HEAD), `TestModulePins/no_replace` (no `replace`, no
     `github.com/maccavelli/` pseudo-version at HEAD). Their red comes from the plants
     in step 8.

   Record each failure line. Any other split stops the phase.
3. **Module change**, in the tree, through this sequence:

   ```bash
   go get github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0 golang.org/x/net@v0.64.0
   ```

   then rewrite the seven import lines (a Python script asserting nine old
   occurrences across the seven files and zero after), then:

   ```bash
   go mod edit -go=1.27.5 -toolchain=none
   go mod tidy
   ```

   Assert in `go.mod`: `go 1.27.5`; no `toolchain` line; the fleet line is
   `github.com/maccavelli/mcp-server-magictools/fleet v0.2.0`; no
   `go-mcp-lib/fleet`; `github.com/maccavelli/go-mcp-lib v0.1.0`; `golang.org/x/net
   v0.64.0`; no `replace`; the go-spew and go-difflib lines unchanged. Record the full
   `git diff -- go.mod`. A module that appears and is not a requirement of the two
   upgrades, or a raise beyond what they require, stops the phase. If a host downloads
   go1.27.5, record the `go: downloading` line (H3).
4. `Makefile:1` becomes `MOD_VERSION := 1.27.5` (G3).
5. Docs and records: `developing.md:7` per D1 (states `go 1.27.5`, that `go.mod` has no
   `toolchain` line, and that CI's `setup-go` reads `go.mod`); `mcp-tools.md:189` per
   D2; `connecting-a-client.md:9` per D3 (`orchestrator.Owned()` from
   `github.com/maccavelli/mcp-server-magictools/fleet/orchestrator`); `docs/README.md:62`
   per D4; the 0007 PLAN per D5 (frontmatter
   `status: superseded by 0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md`,
   `date: <execution date>`, and an execution-record line naming this pair as the
   current floor).
6. **Vulnerabilities (G5).** `make vuln` on this macOS machine through `run-heavy`.
   Exit 0 ends the step. Otherwise apply G5's rule: raise an already-required module
   to the lowest fixed version govulncheck names and record a dated deviation entry
   (GO ID, module, from, to); anything else stops the phase.
7. **Green.** `go test -count=1 ./cmd/mcp-server-duckduckgo` and the F4 packages
   (`./internal/handler/system ./internal/handler/search ./internal/handler
   ./internal/mcpserver ./internal/util`) on this macOS machine. `go_sources` passing
   with `pins_test.go` present shows the walk does not match its own file (F1).
8. **Plants.** A scratch-copy harness applies each plant of the "Phase 1 plants" table,
   one at a time, and prints `FAIL <row>` for any plant its test does not catch, then
   goes on. It must report every plant caught. The W1 plant runs as one scratch clone on
   the Windows laptop through `run-on-host --need windows --with-git`.
9. **Gates (H1 to H4, C4).** One per host:
   * `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make verify` on this
     macOS machine;
   * `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --no-wsl --with-git -- make verify GO_SHARED=<that host's go-shared checkout>`;
   * `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows --with-git -- make pre-add-check`.

   Capture each exit status before any filter. `make lint` must say `0 issues.`;
   `make vuln` must exit 0. The Windows log must hold `go-precheck: N file(s) clean
   (gofmt, golangci-lint, go vet, go test, govulncheck).` with N at least 1; `no Go
   files to check` fails it (H4). The L2 crash signature in any log stops the phase (H2).
10. **Pre-add and records.** `make pre-add-check FILES="<staged Go files>"`,
    `make check-records`, `make markdownlint`; the global disclosure guard over the
    outgoing commit. Commit on the owner's word.
11. **CI (C1, C2, C3, C5, C7).** Before asking for the push:
    `gh repo view maccavelli/go-shared --json visibility` must say `PUBLIC`; if not,
    the phase stops. After the owner's push, one bounded
    `gh run watch <run-id> --exit-status`; record the run ID, the setup step's Go
    version (must be 1.27.5) and the conclusion. A failure goes through "CI failure
    classification"; a re-run is watched the same way.
12. **Exit criterion.** No blocker; G1-G5, F1-F5, C1-C5, C7, H1-H4, W1, D1-D5 and S1
    each tested or gated; every plant caught; CI green on the pushed commit;
    execution record written. No install (S1).

### Phase 1 tests

`cmd/mcp-server-duckduckgo/pins_test.go`, package `main`, reusing `moduleRoot`. It
parses `go.mod`, `go.sum` and `Makefile` as text (no new module). The retired path is
one constant built by concatenation (`"github.com/maccavelli/go-mcp-lib" + "/fleet"`),
used by every subtest; the file holds no literal of it. Every walk takes paths relative
to the module root through `filepath.ToSlash` before comparing (W1), and skips the
directories whose slash form is `dist` or `.git` or whose name is `testdata`.

| Test | Row | Asserts |
| :--- | :--- | :--- |
| `TestModulePins/go_directive` | G1, G7, Q8 | exactly one `go 1.27.5` line |
| `TestModulePins/no_toolchain_line` | G2 | no `toolchain` line |
| `TestModulePins/makefile_mod_version` | G3 | `Makefile:1` is `MOD_VERSION := <v>`, where `<v>` is the `go` line's version |
| `TestModulePins/x_net_floor` | G4 | `golang.org/x/net` required at `v0.64.0` or higher (numeric compare of `vMAJOR.MINOR.PATCH`) |
| `TestModulePins/fleet_module` | F2 (Phase 1), F8 (Phase 2) | `github.com/maccavelli/mcp-server-magictools/fleet v0.2.0` required; the retired path absent from `go.mod` and `go.sum`; Phase 2 sets the version F8 selects |
| `TestModulePins/no_replace` | F3 | no `replace` directive; no requirement whose module starts with `github.com/maccavelli/` has a pseudo-version (`-0.` followed by a 14-digit timestamp and a 12-hex suffix); other modules' pseudo-versions (`go.mod:26`, `:35`) are allowed |
| `TestModulePins/core_module` | F5 (Phase 1), Q1, Q12, F10 (Phase 2) | `github.com/maccavelli/go-mcp-lib v0.1.0`; Phase 2 sets the version Q12 selects |
| `TestNoRetiredFleetPath/go_sources` | F1, F11 | no `.go` file under the module root contains the retired path |
| `TestNoRetiredFleetPath/guides` | D2, F11, W1 | no `.md` file outside `docs/decisions/` and `docs/reports/` contains the retired path |
| `TestGuidesAgreeWithModule/developing_go_line` | D1 | `docs/guides/developing.md` contains `` `go <v>` `` with `<v>` read from `go.mod`, and no `toolchain go1.` string |
| `TestGuidesAgreeWithModule/orchestrator_owned` | D3 | `docs/guides/connecting-a-client.md` contains `orchestrator.Owned()`, and no `.md` file outside `docs/decisions/` and `docs/reports/` contains `IsOrchestratorOwned` |

Gates, not tests: G5 (`make vuln`), F3 (`go mod verify`), F4 (existing tests), C1
to C5, C7, H1 to H4, D4 and D5 (`make check-records`), as the MADR's table says.

### Phase 1 plants

| Row | Plant (scratch copy) | Must fail |
| :--- | :--- | :--- |
| G1 | `go 1.27.4` | `go_directive` |
| G7 | `go 1.27.6` | `go_directive` |
| G2 | add `toolchain go1.27.4` | `no_toolchain_line` |
| G3 | `MOD_VERSION := 1.27.0` | `makefile_mod_version` |
| G4 | require `golang.org/x/net v0.63.0` | `x_net_floor` |
| F1 | restore one retired import | `go_sources` |
| F2 | add `github.com/maccavelli/go-mcp-lib/fleet v0.1.0` | `fleet_module` |
| F3 | add a `replace` for the fleet module | `no_replace` |
| F3 | require go-mcp-lib at a pseudo-version of `53010eb` | `no_replace` |
| F5 | the same pseudo-version | `core_module` |
| D1 | leave `go 1.26.11` in the guide | `developing_go_line` |
| D1 | add `toolchain go1.27.4` to the guide | `developing_go_line` |
| D2 | restore the retired path in `mcp-tools.md` | `guides` |
| D3 | restore `mcplib.IsOrchestratorOwned` | `orchestrator_owned` |
| D5 | misspell the 0007 PLAN's `superseded by` target | `check_records.py` exit 1 |
| W1 | remove `filepath.ToSlash`, run on the Windows laptop | `guides` |
| H4 | a log holding only `go-precheck: no Go files to check.` | the H4 line read |
| C5, C7, C1, L7 | the five classifier logs of "CI failure classification" | a wrong answer on any |

## Phase 2 — go-mcp-lib ~~v0.2.x~~ ~~v0.1.1~~ v0.2.x, the newest fleet tag, and the ping test

*Amended 2026-12-19 (record pass 4):* every `v0.2.0` and `v0.2.x` in this phase's
entry gate, selection and module change reads `v0.1.1` and `v0.1.N` (N of at least 1),
as below; adopting `v0.2.0` is a later pass (MADR row Q15).

*Amended 2026-12-20 (record pass 6; owner ruling "Switch to v0.2.0 (Recommended)"; MADR rows Q0, Q0a, Q0b, Q12,
Q12b, Q15, F8, F10, F12):* the pass-4 note above is withdrawn. Every `v0.1.1` and `v0.1.N` in this phase reads
`v0.2.0` and `v0.2.N` again, and the fleet selection takes the newest release tag with no walk by core line; each
place carries its dated amendment below. The version move to `v0.2.x` is this phase; there is no later core pass.

1. **Step 0, entry gate (Q0, Q0a, Q0b), selection and re-ground.** The proxy answers HTTP 200 for
   ~~`https://proxy.golang.org/github.com/maccavelli/go-mcp-lib/@v/v0.2.0.info`~~
   `https://proxy.golang.org/github.com/maccavelli/go-mcp-lib/@v/v0.1.1.info` with
   origin ref ~~`refs/tags/v0.2.0`~~ `refs/tags/v0.1.1`, and the checksum database returns an entry for
   ~~`github.com/maccavelli/go-mcp-lib@v0.2.0`~~ `github.com/maccavelli/go-mcp-lib@v0.1.1`
   (`go mod download -json` in an empty scratch module exits 0 with `Sum` and
   `GoModSum`). A non-200 answer or a lag gets one bounded 300-second wait and one more
   request (Q0a, Q0b); a second failure, or a verification error, stops. Otherwise Phase 2 does not start.
   *Amended 2026-12-20 (record pass 6, Q0):* the URL is
   `https://proxy.golang.org/github.com/maccavelli/go-mcp-lib/@v/v0.2.0.info`, the origin ref `refs/tags/v0.2.0`, and
   the checksum-database entry `github.com/maccavelli/go-mcp-lib@v0.2.0`. Then, read-only:
   * **Q12, Q12b.** From go-mcp-lib's `@v/list`, the highest ~~`v0.2.N`~~ `v0.1.N` (N of
     at least 1) release version not
     covered by the `retract` directives of the highest listed version's `.mod` (a
     `v0.2.x` if one is listed), with a checksum-database entry; never a `v0.2.x`, never
     a prerelease; none qualifying stops. The selection is a scratch Python script over
     the saved list and `.mod`; its two plants (MADR Q12b) run before it is used. Record
     the list and the choice. *Amended 2026-12-20 (record pass 6, Q12 and Q12b re-decided):* the highest `v0.2.N`
     release version not covered by the `retract` directives of the highest listed version's `.mod`, with a
     checksum-database entry; never a version off the `v0.2` line (a `v0.1.x` or a `v0.3.x` is recorded and not
     selected), never a prerelease; none qualifying stops.
   * **F8.** From `github.com/maccavelli/mcp-server-magictools/fleet/@v/list`, the highest
     release version, never a prerelease (Q12, F8 confirmed in record pass 3); ~~if its own
     `.mod` retracts it, stop.~~ *(struck 2026-12-19, text-only fix pass, owner ruling
     "Text-only fix, I re-check (Recommended)": superseded by F12b, in the amendment below)*
     Record it. A prerelease tag in either list is recorded
     and skipped. *Amended 2026-12-19, record pass 5 (F8 narrowed by F12, owner ruling
     "Newest fleet tag on core v0.1.x (Recommended)"; F12a; F12b):* walk the release
     versions from the highest down, reading each `.mod` from the proxy; select the
     first whose `github.com/maccavelli/go-mcp-lib` requirement is a `v0.1.x` version;
     skip, and record with its requirement, every higher version on core `v0.2.x`, with
     no core requirement, or with one off both lines (F12a); none qualifying stops.
     ~~if its own `.mod` retracts it, stop~~ Read the `retract` directives from the
     `.mod` of the highest listed release version (possibly a skipped one); if they
     cover the selection, stop (F12b). The selection is a scratch Python script beside
     Q12's, over the saved list and `.mod` files; its plants (step 7) run before it is
     used. *Amended 2026-12-20 (record pass 6; F8 restored, F12 re-decided, F12a superseded, F12b stands):* the
     walk by core line is withdrawn. Select the highest fleet release version in the list, never a prerelease; read
     its `.mod` from the proxy; if its own `retract` directives (it is the highest listed release, so this is F12b's
     `.mod`) cover it, stop. Record every version listed and the selected version's core requirement.
   * **F10, Q8.** Read both selected `.mod` files: a `go` line above `1.27.5` stops; the
     fleet version's core requirement above Q12's version, or outside ~~`v0.2.x`~~
     `v0.1.x`, stops (~~F12, open, may change this for a fleet tag built on core
     `v0.2.x`~~ *F12 ruled 2026-12-19: a tag off `v0.1.x` is skipped by the F8 step
     above, so here only a `v0.1.x` requirement above Q12's version stops*). go-mcp-lib
     `v0.1.1` declares `go 1.27.5` (its 0019 R8, ruled 2026-12-19), which does not stop.
     *Amended 2026-12-20 (record pass 6, F10 re-decided):* the fleet version's core requirement at or below Q12's
     version, on `v0.1.x` or `v0.2.x`, continues; above it, or off both lines, stops; no core requirement
     continues. Core `v0.2.x` declares `go 1.27.5` (0024 V25), which does not stop.
   * **F9.** If F8's version is not `v0.2.0`: fetch both fleet zips from the proxy into
     an empty scratch directory and record, for the nine identifiers of the MADR's facts
     table, the declaration and any `Deprecated:` comment in each version.
   * Re-ground the Grounding Reference at the Phase 1 commit and re-run Phase 1 step 0's
     host probes (H1, H3). Record whether Q9b's magictools build is installed yet (it is
     needed at step 9, not here).
2. **Red.** In a scratch clone of the Phase 1 commit (core `v0.1.0`), add
   `internal/mcpserver/server_test.go` and run
   `go test -count=1 -run TestLegacyPingThroughProductionServer ./internal/mcpserver`.
   Expected: the eight `absent_params` and `null_params` subtests (two modes, two
   revisions) fail with `-32602` and `canonical request rejected`; the four
   `empty_params` subtests pass (Q4's control); every `initialize` reply carries the
   revision sent (Q2a). Any other outcome stops the phase.
3. **Module change.**

   ```bash
   go get github.com/maccavelli/go-mcp-lib@<Q12 version> github.com/maccavelli/mcp-server-magictools/fleet@<F8 version>
   go mod tidy
   ```

   Assert: go-mcp-lib at Q12's version, fleet at F8's version, `go 1.27.5`, no
   `toolchain`, no `replace`, no `github.com/maccavelli/` pseudo-version. Record
   `git diff -- go.mod`. A module that appears and is not a requirement of the two
   upgraded modules, or a raise beyond what they require, stops the phase (Q14). A build
   failure (Q6) or a higher `go` line (Q8) stops it. Update `TestModulePins/core_module`
   and `TestModulePins/fleet_module` to the two versions (Q1, F8).
4. **Vulnerabilities (G6).** `make vuln` through `run-heavy` on this macOS machine; G5's
   rule as Phase 1 step 6.
5. **Import paths (F11).** `go list` of `github.com/maccavelli/mcp-server-magictools/fleet/diagnostics`,
   `…/orchestrator` and `…/stdio` exits 0; `TestNoRetiredFleetPath` passes.
6. **Green.** The new test, `./cmd/mcp-server-duckduckgo` and `./internal/mcpserver`
   on this macOS machine; then `-race -count=50` with `GOMAXPROCS=2` for
   `TestLegacyPingThroughProductionServer` on this macOS machine and on the Linux
   machine (through `run-on-host --need linux --no-wsl --race`). If an `absent_params`
   or `null_params` subtest is still red, apply Q13: run the three-server scratch harness
   (bare `mcp.NewServer`; plus `orchestrator.Middleware()`; `mcpserver.New`) over the same
   lines, paste its output, and stop or fix as Q13 says. A fix in this server gets its own
   red-first test and a dated deviation entry naming the cause, the evidence and the
   files added, before this step is re-run. Green at the bare server and red with
   `orchestrator.Middleware()` is the fleet middleware's fault (Q13, record pass 3):
   Phase 2 stops here with the harness output recorded, the fix goes to magictools'
   fleet, and Phase 2 resumes from step 0 on a fleet tag carrying it (F8's newest
   release tag; a retracted one stops; ~~*amended 2026-12-19: as narrowed by F12, the
   newest on core `v0.1.x`*~~ *narrowing withdrawn 2026-12-20, record pass 6*).
7. **Plants.** On a scratch copy:
   * pin core `v0.1.0` again: `core_module` and every `absent_params` and `null_params`
     subtest fail, and every `empty_params` subtest still passes (Q1, Q2, Q3, Q4, Q5);
   * send `2025-06-18` in the `2025-11-25` cases: the `protocolVersion` assertion fails
     (Q2a);
   * lower the fleet line one version in `go.mod` text: `fleet_module` fails (F8);
   * raise the core line above Q12's version in `go.mod` text: `core_module` fails (F10);
   * restore one retired import: `go_sources` fails (F11).
   * *Added 2026-12-19:* the step-0 selection script on a saved list holding `v0.1.1`
     and `v0.2.0` selects `v0.1.1`, and on a list where `v0.2.0`'s `.mod` retracts
     `v0.1.1` (and no `v0.1.2` exists) stops (Q12b); a request for `@v/v0.1.9.info`
     is classed "not served" (Q0a). These run at step 0, before the script is used.
   * *Added 2026-12-19, text-only fix pass (owner ruling "Text-only fix, I re-check
     (Recommended)"):* **Q0b:** the same `go mod download -json` in an empty scratch module
     for `github.com/maccavelli/go-mcp-lib@v0.1.9`, a version no tag names, exits non-zero
     and prints no `Sum`, so the Q0b gate "exits 0 with `Sum` and `GoModSum`" reports FAIL.
     Seen failing on the scratch module at execution, never in the tree.
   * *Added 2026-12-19, record pass 5:* the fleet selection script on a saved list
     `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` requires core `v0.2.0` selects `v0.2.0`,
     and with `v0.3.0` on core `v0.1.1` selects `v0.3.0` (F12); a `.mod` with no core
     requirement is skipped (F12a); `v0.3.0`'s `.mod` retracting `v0.2.0` stops (F12b).
     These run at step 0, before the script is used.
   * *Amended 2026-12-20, record pass 6 (the MADR's replaced plants; the pass-4 and pass-5 selection plants above
     are withdrawn with `v0.1.1`):* **Q12b:** the core selection script on a saved list `v0.1.0`, `v0.1.2`,
     `v0.2.0`, `v0.3.0` selects `v0.2.0`, and on a list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` retracts `v0.2.0`
     stops. **Q0a, Q0b:** a request for `@v/v0.2.9.info` is classed "not served", and `go mod download -json
     github.com/maccavelli/go-mcp-lib@v0.2.9` in an empty scratch module exits non-zero with no `Sum`. **F12, F10:**
     with Q12's selection `v0.2.0`, the fleet script on `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` requires core
     `v0.2.0` selects `v0.3.0` and passes F10, and with `v0.3.0` on core `v0.2.1` selects `v0.3.0` and stops at F10.
     **F12a:** a selected fleet `.mod` with no core requirement passes F10; one requiring core `v1.0.0` stops at
     F10. **F12b:** a list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` retracts `v0.3.0` stops and does not fall
     through to `v0.2.0`. These run at step 0, before either script is used.

   The harness prints `FAIL <row>` for any miss and goes on.
8. **Gates, pre-add, records, commit, push, CI.** The three host gates of Phase 1 step 9
   (Q6, Q7, H1 to H4), then Phase 1 steps 10 and 11, including the go-shared visibility
   check (C1) and "CI failure classification" (C5, C7).
9. ~~**Owner step, then the log count (Q9, Q9a, Q9b).**~~ *Moved 2026-12-21 to "Post-release step 1" (Phase 3,
   below), by the dated deviation in the execution record; Phase 2 exits without it.* ~~Precondition (Q9b): the owner names
   the installed magictools build that names the server on every `canonical request
   rejected` line, that is, magictools 0040's row S11 / Phase 7 (committed in magictools
   at `a5da3f2`, proposed and not executed there), built and installed. Until then Phase
   2 stops here. The owner then runs `make install` on
   this macOS machine and restarts magictools, and says so with the restart time. No
   agent installs, restarts or runs a binary. At least 10 minutes later, a read-only
   Python script counts, from the restart time on: `[BACKPLANE] SPAWN
   mcp-server-duckduckgo` lines in the `ddg-search` stderr log and their `version`;
   gateway debug-log lines carrying both `"server":"ddg-search"` and
   `"reason":"ping_failures"`; and `canonical request rejected` lines, by server field.
   Pass (Q9a): at least one SPAWN line, every SPAWN line with the Phase 2 build's `git
   describe` version, zero `ping_failures` lines for `ddg-search`, and zero `canonical
   request rejected` lines naming `ddg-search`. A `canonical request rejected` line with
   no server field stops the phase (Q9b); lines naming another server are recorded. Any
   other result stops the phase for the owner.~~
10. **Exit criterion.** No blocker; Q0-Q9b, Q12-Q14, F3, F8-F11, G6, G7, C1, C5, C7 and
    H1-H4 each tested or gated (*amended 2026-12-19:* and Q0a, Q0b, Q12b; F12 ruled; *record pass 5:* F12, F12a and F12b tested by the selection script's plants; *record pass 6:* by the replaced plants of step 7, and Q15 met by this phase); every plant caught; the race repetition clean on both
    hosts; CI green on the pushed commit; ~~the log count passes;~~ execution record written. *Amended 2026-12-21
    (deviation below): the log count is not a Phase 2 exit item; it is "Post-release step 1". The race repetition on
    the Linux machine and CI on the pushed commit are met in the pre-push run and after the push.*

### Phase 2 tests

`internal/mcpserver/server_test.go`, package `mcpserver`. The harness builds the
server with `New("ping-test", "1")`, connects it to a newline-framed pipe through
go-mcp-lib's `transport.IO`, writes raw JSON-RPC lines, and reads the responses by
`id`, with `t.Context()` and no wall-clock deadline deciding the result. Each case
sends `initialize` at its revision (`2025-06-18` or `2025-11-25`), asserts the reply's
`protocolVersion` equals it, then sends `notifications/initialized`. The `orchestrated`
group sets `MCP_ORCHESTRATOR_OWNED=true` with `t.Setenv` and asserts
`orchestrator.Owned()` before `New`.

| Test | Row | Request | Asserts |
| :--- | :--- | :--- | :--- |
| `TestLegacyPingThroughProductionServer/standalone/<revision>/absent_params` | Q2, Q2a | `{"jsonrpc":"2.0","id":2,"method":"ping"}` | a `result` of `{}` and no `error` |
| `…/standalone/<revision>/null_params` | Q3, Q2a | the same with `"params":null` | the same |
| `…/standalone/<revision>/empty_params` | Q4, Q2a | the same with `"params":{}` | the same, at `v0.1.0` and at the selected version |
| `…/orchestrated/<revision>/absent_params`, `…/null_params`, `…/empty_params` | Q5, Q2a | as above | as above |
| `TestModulePins/core_module` | Q1, Q12, F10 | — | go-mcp-lib at Q12's version |
| `TestModulePins/fleet_module` | F8 | — | fleet at F8's version |

`<revision>` is `2025-06-18` and `2025-11-25`: twelve ping subtests.

## Phase 3 — the release

1. **Step 0.** Re-ground `ci.yml:48-56`, `selfupdate-release.json`,
   `docs/guides/releasing.md`, and go-selfupdate-lib's
   `publish-selfupdate-release.yml:358,405,419-435` at the pin. Two checks, each a stop:
   no `CHANGELOG.md` exists in the tree (L1: the break goes in the release notes only);
   and the publish step accepts the release notes up front (L8). At `70358cb` it does
   not (`:358` passes only `--generate-notes`; the file has no notes input), so unless
   the pin has moved to a go-selfupdate-lib whose publish workflow takes a notes file,
   Phase 3 stops here, before any tag exists, and the owner decides how the pin moves.
   Recorded 2026-12-18 (record pass 3), on the owner's ruling "Add a notes input to
   go-selfupdate-lib (Recommended)": Phase 3 waits for a go-selfupdate-lib release that
   carries the optional `release-notes-file` input to `publish-selfupdate-release.yml`,
   decided in go-selfupdate-lib
   `docs/decisions/0048-MADR-accept-release-notes-in-the-publish-workflow.md` (proposed;
   release `v1.27.0`, tagged by the owner). **Step 0a, the pin move:** once that tag
   exists, move both go-selfupdate-lib workflow pins (`ci.yml:41`, `:56`) to its commit
   (from `git ls-remote`), and set `release-notes-file` in the `release` job's `with:` to
   the notes file step 6 writes. The notes check of this step then passes.
   Amended 2026-12-18 (record pass 3), a defect found in review: this pin move is the one
   `ci.yml` change L3 allows after the Phase 2 commit (MADR row L3, amended the same
   day); step 2's "only `docs/` or a G6 raise" check admits exactly that commit and no
   other change to `ci.yml`.
2. **L3.** Record the `origin/main` tip SHA. Check that it descends from the Phase 2
   commit (`git merge-base --is-ancestor`), that every commit after the Phase 2 commit
   changes only `docs/` or is a G6 raise, and that `gh run list --commit <sha>` shows
   conclusion `success`. Any failure stops the phase. This SHA is the one tagged.
3. **G6 at the tag.** `make vuln` through `run-heavy` at that SHA. A finding takes G5's
   rule; a raise lands as its own commit through Phase 1 steps 6, 7, 9, 10 and 11, and
   step 2 is redone on the new SHA.
4. **C6, L4.** Immediately before the push, `gh repo view maccavelli/go-shared --json
   visibility` must say `PUBLIC`; otherwise nothing is pushed and the phase stops. On the
   owner's word in that turn: an annotated tag `v1.5.0` at the step-2 SHA. Its push, also
   on the owner's word in that turn, starts the publish job. One bounded
   `gh run watch <run-id> --exit-status`; a failure goes through "CI failure
   classification" (C5, C7; L7 for the publish job). A `vuln` failure in the tag's own run
   stops for the owner; the tag is not deleted or moved (G6, L7).
5. **L5, L7.** `gh release view v1.5.0 --json assets,isDraft` lists the six asset names
   and `false`. Anything else stops the phase with the state recorded; no tag deletion,
   re-tag, release deletion, release edit or re-run without the owner's ruling.
6. **L8.** Amended 2026-12-18 (record pass 3), three defects found in review. (i) The
   workflow reads the notes file at the tagged commit, so it is written and committed
   before step 2 records the SHA to tag, not only before the push of step 4; the file's
   path is under `docs/`, so L3 admits its commit. (ii) The file holds only the two
   statements below and no generated body: go-selfupdate-lib 0048-MADR row N5 (C1,
   prepend) puts the caller's file first, and GitHub adds the generated compare link
   after it. (iii) Step 2's L3 check, step 0a's pin move and this commit order are one
   sequence: step 0a, then this file, then step 2. Write the notes file the publish
   step takes: the two statements, the break since `v1.4.0` (L1:
   `hybrid` removed; `data`, `results_md` and `version` removed from the result) and the
   Windows risk (L2: the binary is built with go1.27.5 and can crash on a machine with
   AMX when it handles a Windows exception, golang/go#81238; the pin moves at Go
   1.27.6). The release is created with those notes; no `gh release edit` is run. After
   the publish job, read `gh release view v1.5.0 --json body` and assert both statements
   are in it; a script check on a scratch notes file without the risk text must fail.
7. **Exit criterion.** No blocker; L1-L5, L7, L8, C5-C7, G6 and G7 met; the PLAN's status
   set to `implemented` and the MADR's to `accepted` if not already.

### Post-release step 1 (added 2026-12-21; the moved Phase 2 step 9)

Owner ruling 2026-12-21, "Move the live check after release (Recommended)". After step 5 (the release is published
and its assets verified), the owner installs the released `mcp-server-duckduckgo`, restarts magictools (the build the
owner has installed; no S11 build is needed) and gives the restart time. No agent installs, restarts or runs a
binary. At least 10 minutes later a read-only Python script counts, from the restart time on: `[BACKPLANE] SPAWN
mcp-server-duckduckgo` lines in the `ddg-search` stderr log and their `version`; gateway debug-log lines carrying both
`"server":"ddg-search"` and `"reason":"ping_failures"`; and `canonical request rejected` lines, by server field.
Pass (Q9a as amended): at least one SPAWN line carrying the released version, zero `ping_failures` lines for
`ddg-search`, and zero `canonical request rejected` lines that name `ddg-search`. A rejected line with no server field
is recorded, not a stop; lines naming another server are recorded. Any other result goes to the owner. The count is
pasted into the execution record. Magictools 0040 S11 is a magictools follow-up, not a gate here. Plant: the script
on a scratch log holding one `ping_failures` line for `ddg-search`, and on one holding a `canonical request
rejected` line naming `ddg-search`, must report a failure.

### Phase 3 build additions (2026-12-21)

* **Step 0a, done in the tree (pass 1).** Both workflow pins moved to go-selfupdate-lib `v1.27.0`, commit
  `3bc0f45a663c5b2b0a476de0c707054725a09640` (`git ls-remote` on its origin: tag object `9771c5e…` peels to
  `3bc0f45…`); `release-notes-file: docs/release-notes/v1.5.0.md` is set in the `release` job's `with:`. The `go.mod`
  library requirement stays at `v1.26.4` (the pins are workflows, not the module). The publish workflow at `3bc0f45`
  carries the `release-notes-file` input (`publish-selfupdate-release.yml:56`, read at `:285-308`): L8's check passes.
* **Step 6, done in the tree (pass 1).** `docs/release-notes/v1.5.0.md` holds the two statements and nothing else.
  `scripts/check_release_notes.py` checks both statements in a file; it runs on the notes file now and, after the
  publish job, on the release body (`gh release view v1.5.0 --json body --jq .body` to a file). `TestReleaseNotesFile`
  and the amended `TestReleaseWorkflowPin` pin the pins, the input, the file and the absence of `CHANGELOG.md`.
* **Version bump:** none. The version is the tag (`buildinfo.version` is stamped from it, Makefile); `go.mod` carries
  no module version.
* **Steps 2 to 5** (L3 SHA, G6 at the tag, C6/L4 visibility check and tag, L5/L7 asset check) wait for the commit,
  the push, CI and the owner's word for the tag.

## Verification

* Each phase's red output, plant catches, classifier answers and gate exit statuses
  are pasted into the execution record, not summarised.
* The identifier scan of every outgoing commit finds no hostname, account name or
  real-machine path.

## Rollback

* Phase 1 and Phase 2 are one commit each; rollback before a tag is a revert
  commit. Reverting Phase 2 restores core `v0.1.0` and the restart loop; the owner
  reinstalls the reverted build. Reverting Phase 1 returns to the retired fleet path,
  which still resolves, and to go1.27.4 and x/net `v0.63.0`, which bring back the four
  called vulnerabilities (GO-2026-7052, GO-2026-7051, GO-2026-7049, GO-2026-7038):
  `make vuln` and CI go red again.
* A published release is not deleted; a fault in it is fixed by a later tag (L7).
* No history is rewritten.

## Completion Criteria

1. Every decided row (G1-G7, F1-F5, F8-F11, C1-C7, H1-H4, W1, D1-D5, S1, Q0-Q9b,
   Q12-Q14, L1-L5, L7, L8; *added 2026-12-19:* Q0a, Q0b, Q12b, and F12 once ruled; *record pass 5:* F12, F12a, F12b; *record pass 6:* Q15) maps to a green test or gate, with each plant seen caught.
2. No `CHANGELOG.md` exists (L1), and the release notes were supplied at creation
   (L8), with no edit after publication.
3. CI is green on `main`, release `v1.5.0` is published with both statements in its
   notes, and the restart loop count (Post-release step 1, moved 2026-12-21) passes.
4. This PLAN moves to `implemented` only when all of the above hold.

## Execution Record

~~Nothing executed.~~ *(Phase 1 executed 2026-12-19; see "Phase 1, build pass 1" below.)*

* **Record pass 2, 2026-12-18.** Records only: the review's ten defects fixed and the
  owner's rulings applied (MADR "Record passes"). A read-only emulation of the Phase 1
  subtest rules over `18e0310` gave the red and green split of Phase 1 step 2.
* C1's precondition was met on 2026-12-18: `gh repo view maccavelli/go-shared --json
  visibility` reported `PUBLIC` after the owner changed it.
* Phase 1 waits on the MADR's acceptance, this PLAN's approval and the owner's word to
  proceed. Phase 2 also waits on the go-mcp-lib ~~`v0.2.0`~~ `v0.1.1` (*amended
  2026-12-19*) tag (Q0; the proxy listed
  `v0.1.0` only on 2026-12-18 and on 2026-12-19), and its last step on the magictools build Q9b names.
  Its last step also waits on magictools 0040 S11 / Phase 7 (`a5da3f2`). Phase 3 also
  waits on a publish step that accepts the release notes up front (L8); at `70358cb` it
  does not.
* **Record pass 3, 2026-12-18.** Records only: the owner's answers applied. L1 "Release
  notes only (Recommended)"; Q13 "Take it to magictools"; L8 "Write the notes before
  publishing (Recommended)"; Q12 and F8 "Confirm both (Recommended)"; L7 the same
  answer (no automatic re-run of a failed publish job); and the S11 / Phase 7 wait.
* **Record pass 4, 2026-12-19.** Records only: the owner's ruling "Cut go-mcp-lib v0.1.1
  now (Recommended)" applied (replaces D2). Phase 2's entry, selection, module change and
  plants now name go-mcp-lib `v0.1.1` and the `v0.1` line; Q0a, Q0b, Q12b and Q15 added;
  F12 open. Evidence (read-only, scratch copies): magictools `fleet/v0.2.0` requires core
  `v0.1.0`; `53010eb` adds no exported API; go-mcp-lib's ping tests go three red to six
  green from `v0.1.0` to the cherry-pick. Nothing executed.
* **Record pass 5, 2026-12-19.** Records only: the owner's ruling on F12, "Newest fleet
  tag on core v0.1.x (Recommended)", applied to Phase 2 step 0 (the fleet selection walks
  down to the newest tag on core `v0.1.x`) and step 7 (its plants); F12a and F12b added
  from the missing-case review. go-mcp-lib's same-day rulings on its 0019 (R6 tag only;
  R8 `v0.1.1` declares `go 1.27.5`) noted; they change no step here. No MADR row is
  open. Nothing executed.

### Phase 1, build pass 1 (2026-12-19)

Owner's word: "Accept both; start v0.1.1 (Recommended)", with Phase 1 started on the coordinator's brief the same day.
Base `2692059` (`18e0310` plus this pair's record commit). Status set to `in-progress`. Nothing staged or committed;
steps 10 (commit) and 11 (push, CI) wait for the owner.

* **Step 0.** Every Grounding Reference line re-read at HEAD; no drift. The retired-path search finds the 15 hits the
  MADR lists plus 4 in this pair's own records. Proxy: fleet `v0.2.0` `.info` HTTP 200, origin hash
  `f26781a36b6cee19…`, ref `refs/tags/fleet/v0.2.0`; `.mod` HTTP 200, `go 1.27.5`, requires go-mcp-lib `v0.1.0`;
  `@v/list` is `v0.2.0` only; the checksum database answers `h1:ykUNQHFnr6DWUyqsW33x0C+47iysjp+yONtFKcinfus=`, as
  recorded. x/net `v0.64.0` `.info` HTTP 200. Hosts (read only): this macOS machine, the Linux machine and the
  Windows laptop each report `go1.27.5` with `GOTOOLCHAIN=go1.27.5` and golangci-lint `2.15.0` in `$(go env GOPATH)/bin`;
  Python 3 on all three; `npx` on this macOS machine and the Linux machine; Git Bash (MINGW64) on the Windows laptop;
  a go-shared checkout holding `scripts/check_disclosure.py` beside this repository on this macOS machine and under the
  Linux machine's repository root (`$DEV_HOST_REPOS/go-shared`). No host downloaded a toolchain (H3: no
  `go: downloading go1.` line in any log).
* **Step 2, red** (scratch clone at HEAD plus `pins_test.go`). Exactly the expected split. Red:
  `go_directive` (`go directives = ["1.27.0"], want exactly one go 1.27.5`), `no_toolchain_line`
  (`["go1.27.4"]`), `x_net_floor` (`v0.63.0, want v0.64.0 or higher`), `fleet_module` (fleet `required at []`; the
  retired path in `go.mod` and `go.sum`), `go_sources` (the seven files), `guides` (`docs/guides/mcp-tools.md`),
  `developing_go_line` (does not name `` `go 1.27.0` ``; names a `toolchain go1.` line), `orchestrator_owned` (no
  `orchestrator.Owned()`; names `IsOrchestratorOwned`). Green: `makefile_mod_version`, `no_replace`, `core_module`.
* **Step 3.** `go get …fleet@v0.2.0 golang.org/x/net@v0.64.0` printed `upgraded go 1.27.0 => 1.27.5`, `removed
  toolchain go1.27.4`, `added …/fleet v0.2.0`, `upgraded golang.org/x/net v0.63.0 => v0.64.0`. The import script
  found 9 old occurrences across the 7 files and left 0; `gofmt -w` then re-sorted the imports in five of them
  (import lines only: every changed source line names a `github.com/maccavelli/` import). `go mod edit -go=1.27.5
  -toolchain=none` and `go mod tidy` exited 0. `git diff -- go.mod`: `go 1.27.0` and `toolchain go1.27.4` become
  `go 1.27.5`; `go-mcp-lib/fleet v0.1.0` is replaced by `mcp-server-magictools/fleet v0.2.0`; x/net `v0.63.0` becomes
  `v0.64.0`. Nothing else moves (Q14's rule: no module added, no raise beyond the two upgrades); go-mcp-lib stays
  `v0.1.0`; go-spew and go-difflib unchanged; no `replace`. `go.sum` swaps the two fleet and two x/net lines.
  *Code review note, 2026-12-20:* `go list -m all` also shows `golang.org/x/crypto` `v0.59.0` → `v0.60.0`, a
  requirement of x/net `v0.64.0` (`go mod graph`: `golang.org/x/net@v0.64.0 golang.org/x/crypto@v0.60.0`). It is in
  neither `go.mod` nor `go.sum`, and `go mod why -m` reports the main module does not need it; step 3's rule ("a
  requirement of the two upgrades") allows it.
* **Steps 4 and 5.** `MOD_VERSION := 1.27.5`; D1, D2 and D3 guide lines; `docs/README.md:62` points at this record
  with 0015 and 0007 as history, and the PLAN row reads `(in progress)`; the 0007 PLAN is `superseded by
  0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md`, dated 2026-12-19, with a closing note.
* **Step 6 (G5).** `run-heavy -- make vuln` on this macOS machine: `No vulnerabilities found.`, exit 0. No raise.
* **Step 7.** `go test -count=1` of `./cmd/mcp-server-duckduckgo` and the F4 packages: all `ok` (`internal/mcpserver`
  has no test files), exit 0. `go_sources` passes with `pins_test.go` present.
* **Step 8, plants** (scratch copies; the test binary built once from the tree, run against each planted copy). Both
  controls pass (the unplanted copy's three tests; `check_records.py` exit 0). Every plant caught, 0 `FAIL` lines:
  G1 and G7 fail `go_directive` (`["1.27.4"]`, `["1.27.6"]`); G2 fails `no_toolchain_line`; G3 fails
  `makefile_mod_version` (`"MOD_VERSION := 1.27.0", want "MOD_VERSION := 1.27.5"`); G4 fails `x_net_floor`; F1 (the
  retired import restored in `format_contract_test.go`) fails `go_sources`; F2 fails `fleet_module`; F3 (a `replace`
  of the fleet module) and F3 (go-mcp-lib at `v0.1.1-0.20261211155501-53010eb8a814`) fail `no_replace`; F5 (the same
  pseudo-version) fails `core_module`; D1 (`go 1.26.11`; `toolchain go1.27.4`) fails `developing_go_line`; D2 fails
  `guides`; D3 fails `orchestrator_owned`; D5 makes `check_records.py` exit 1 (`… does not name an existing PLAN`); H4's
  no-files log fails the read (`no-files line present (vacuous run)`) while a clean log passes. The classifier gives
  each of the five logs its answer: signature `stop-no-rerun` (rule 1), lost runner `rerun-once` (rule 4), `Fetch
  go-shared` with a stubbed `PRIVATE` `stop` (rule 3), test failure `stop` (rule 5), failed publish job at `Set up job`
  `stop` (rule 2); three extra legs also hold (a second attempt `stop`; a public `Fetch go-shared` `rerun-once`; a
  signature in a setup step `stop-no-rerun`). Each classifier copy with rule 1, 2 or 3 removed answers at least one
  case wrongly. W1 (scratch clone without `filepath.ToSlash`, `run-on-host --need windows --with-git`): `guides` fails
  on `docs\decisions\0015-PLAN-…`, `…0019-MADR-…` and `…0019-PLAN-…`, `go_sources` passes, exit 1.
* **Step 9, gates.** First runs on this macOS machine and the Linux machine exited 2 at `markdownlint`:
  `docs/guides/connecting-a-client.md:9:201 error MD013/line-length` (250 characters), a line this build wrote (D3).
  The line was wrapped; nothing else changed. Second runs:

  | Host | Command | Exit | Evidence |
  | :--- | :--- | :--- | :--- |
  | this macOS machine | `run-heavy -- make verify` | 0 | `0 issues.`; `No vulnerabilities found.`; markdownlint `0 issues in 0 files`; `disclosure: 154 files scanned, 0 finding(s)` |
  | the Linux machine | `run-on-host --need linux --no-wsl --with-git -- sh -c 'make verify GO_SHARED="$DEV_HOST_REPOS/go-shared"'` | 0 | the same four lines |
  | the Windows laptop | `run-on-host --need windows --with-git -- make pre-add-check` | 0 | `go-precheck: 80 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck).`; the H4 read passes |

  No log holds the L2 crash signature (H2). `make verify` does not run `-race`, so no `--race` flag.
* **Step 10, pre-add and records** (no staging). `run-heavy -- make pre-add-check FILES="<the eight changed Go
  files>"`: `go-precheck: 8 file(s) clean (…)`, exit 0. `make check-records` and `make markdownlint` exit 0 on the
  final tree. C1 re-checked: `gh repo view maccavelli/go-shared --json visibility` reports `PUBLIC`.
* **Deviations.** None from a row. One gate defect of this build's own making (the MD013 line above), fixed in pass 1.
* **Open for the owner.** Step 10's commit, step 11's push and CI watch (C2, C3, C5, C7); the classifier script is
  ready for step 11. No install (S1). *(Done 2026-12-20; see "Phase 1, steps 10 and 11" below.)*

### Phase 1, steps 10 and 11 (2026-12-20)

* **Step 10.** Phase 1 was committed as `709b1a6` ("build(deps): move fleet to magictools v0.2.0 and bump go to
  1.27.5"), on top of the two record commits `18e0310` and `2692059`, after a code review that returned PASS WITH
  NOTES; both minor notes were fixed before the commit (the coordinator's report).
* **Step 11.** The owner pushed the three commits (verbatim: "i pushed them"); `main` equals `origin/main` at
  `709b1a6`. CI run 50634712524 (event `push`, head `709b1a6c856b…`, 2026-12-20) concluded `success`:

  | Job | Conclusion |
  | :--- | :--- |
  | `validate` | success |
  | `Build release / build` | success |
  | `Build release / identity (mcp-server-duckduckgo, linux/amd64)` | success |
  | `Build release / identity (mcp-server-duckduckgo, darwin/arm64)` | success |
  | `Build release / identity (mcp-server-duckduckgo, windows/amd64)` | success |
  | `Publish self-update release` | skipped (not a tag) |

  C2: the `validate` and `build` setup steps log `Setup go version spec 1.27.5` and `go version go1.27.5
  linux/amd64`. C4: `validate` logs `0 issues.`; G5 in CI: `No vulnerabilities found.`. C5: no line of the run's log
  carries the L2 crash signature (a search for both signature strings, with a control string that matched). No job
  failed, so no classification or re-run was needed (C7). C3 is met. Read with `gh run view 50634712524 --json` and
  `--log`, read only.
* **Phase 1 exit criterion: met** (no blocker; every row of step 12 tested or gated; every plant caught in pass 1;
  CI green on the pushed commit). No install (S1).

* **Record pass 6, 2026-12-20.** Records only: go-mcp-lib's owner ruled "Switch to v0.2.0 (Recommended)", withdrawing
  `v0.1.1` before any tag (go-mcp-lib 0019, record pass 5). The Goal, the Prerequisites, the Grounding Reference and
  Phase 2's entry gate, selection, plants and exit criterion are amended back to core `v0.2.x` and the newest fleet
  release tag; Q15 is met by Phase 2. Read only on 2026-12-20: go-mcp-lib's `origin` holds `v0.1.0` and
  `fleet/v0.1.0` only; the proxy's `@v/list` is `v0.1.0` only and `@v/v0.2.0.info` answers 404 (Q0 is not yet met);
  go-mcp-lib `main`'s `go.mod` says `go 1.27.5` and requires the versions `v0.1.0` requires. Phase 2 is not started.

### Phase 2, build pass 1 (2026-12-21)

Owner's word, as quoted in the coordinator's brief: "Resume duckduckgo so we can cut the release". Base `709b1a6`
(= `origin/main`). Records were `accepted` (MADR) and `in-progress` (PLAN) with no open row. Nothing staged or
committed; steps 8 (commit, push, CI) and 9 (owner step, log count) wait. Gates ran on this macOS machine only, through
`run-heavy`, per the owner's phase-gate rulings of 2026-12-20; the three-host run waits for the pre-push run.

* **Step 0, entry gate and selection.** go-mcp-lib `@v/v0.2.0.info` HTTP 200, origin ref `refs/tags/v0.2.0`, hash
  `bc047aad5ce7…`; `go mod download -json github.com/maccavelli/go-mcp-lib@v0.2.0` in an empty scratch module exits 0
  with `Sum` `h1:nrVfdahzaDWms/RC2vsUf1zq6WjuddsXUJjWmstC6vw=` and `GoModSum`
  `h1:PLTNJ9AvjxzkjVAFCXdC6OvpeeTj6RA6QRsmq+9TRaI=` (Q0, no wait needed). Q12: go-mcp-lib `@v/list` is `v0.1.0`,
  `v0.2.0`; its `.mod` has no `retract`; selected `v0.2.0` (`go 1.27.5`). F8: fleet `@v/list` is `v0.2.0`; the newest
  pushed tag on magictools' origin is `fleet/v0.2.0` (peels to `f26781a36b6c…`); its `.mod` has no `retract`, requires
  go-mcp-lib `v0.1.0` and `go 1.27.5`. F10: core requirement `v0.1.0` is at or below `v0.2.0`; continues. F9: skipped
  (F8's version is `v0.2.0`). The fleet selection does not change. Selection script `select.py` with its plants, all
  caught, 0 `FAIL`: Q12b (list `v0.1.0,v0.1.2,v0.2.0,v0.3.0` selects `v0.2.0`; `v0.3.0` retracting `v0.2.0` stops);
  Q0a (`@v/v0.2.9.info` is HTTP 404, "not served"); Q0b (`go mod download -json …@v0.2.9` exits 1, `Error: unknown
  revision v0.2.9`, no `Sum` field); F12 and F10 (`v0.3.0` on core `v0.2.0` selects `v0.3.0` and passes; on `v0.2.1`
  selects `v0.3.0` and stops at F10); F12a (no core requirement passes; a core requirement of `v1.0.0` stops); F12b
  (`v0.3.0` retracting itself stops, no fall-through). Live run: core `v0.2.0`, fleet `v0.2.0`. Grounding Reference
  re-read at `709b1a6`: no drift. Host probes as Phase 1 step 0 (this machine only).
* **Step 2, red** (scratch clone at `709b1a6`, core `v0.1.0`, plus `server_test.go`). 8 subtests fail, the 4
  `empty_params` pass: `error -32602 "mcp: protocol error: canonical request rejected"` on each of the `standalone` and
  `orchestrated` × `2025-06-18` and `2025-11-25` × `absent_params` and `null_params` (8 `canonical request rejected`
  lines); no `protocolVersion` failure, so every `initialize` reply carries the revision sent (Q2a). Red run twice:
  once before a lint-driven refactor of the test (a helper extracted: gocognit 58 > 50 at `make lint`, a defect of
  this build's own making), once after; same result.
* **Step 3, module change.** `go get github.com/maccavelli/go-mcp-lib@v0.2.0
  github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0` printed one line, `upgraded github.com/maccavelli/go-mcp-lib
  v0.1.0 => v0.2.0`; `go mod tidy` and `go mod verify` exit 0. `git diff -- go.mod` is exactly one line:
  `github.com/maccavelli/go-mcp-lib v0.1.0` becomes `v0.2.0`. `go.sum` swaps the two go-mcp-lib lines. No module added,
  no `go` or `toolchain` change, no `replace`, no pseudo-version. `TestModulePins/core_module`'s `wantCore` is
  `v0.2.0`; `wantFleet` stays `v0.2.0`.
* **Step 4 (G6).** `run-heavy -- make verify` includes `make vuln`: `No vulnerabilities found.`
* **Step 5 (F11).** `go list` of `…/fleet/diagnostics`, `…/orchestrator`, `…/stdio` exits 0 each.
* **Step 6, green.** `go test -count=1 -v -run 'TestLegacyPing|TestModulePins|TestNoRetired' ./internal/mcpserver
  ./cmd/mcp-server-duckduckgo`: `ok` both, 0 `FAIL`, all 12 ping subtests pass. `run-heavy -- env GOMAXPROCS=2 go test
  -race -count=50 -run TestLegacyPingThroughProductionServer ./internal/mcpserver`: `ok`, exit 0, 18.6 s. The Linux
  machine's race repetition is not run in this pass (the owner's rulings put it in the pre-push host run). Q13's harness
  was not needed: no `absent_params` or `null_params` subtest is red.
* **Step 7, plants** (scratch copies, `plants.py`; the test binaries built once from the tree and run in each copy, except
  where the module graph changes). Controls pass. All caught, 0 `FAIL`: core re-pinned to `v0.1.0` (real `go mod edit` and
  `tidy`): `core_module` fails and the 8 `absent_params` and `null_params` subtests fail while the 4 `empty_params` still
  pass (Q1 to Q5); `2025-06-18` sent in the `2025-11-25` cases: the six `2025-11-25` leaves fail with `initialize reply
  protocolVersion = …` and no `2025-06-18` leaf fails (Q2a); fleet line lowered to `v0.1.9` in `go.mod` text:
  `fleet_module` fails (F8); core line raised to `v0.2.1`: `core_module` fails (F10); one retired import restored:
  `go_sources` fails (F11).
* **Step 8, gates** (this macOS machine; no staging, commit or push): `run-heavy -- make verify` exit 0 (`go mod verify`
  all verified, lint clean, `No vulnerabilities found.`, `check_records` ok, markdownlint `0 issues in 0 files`,
  `disclosure: 155 files scanned, 0 finding(s)`); `run-heavy -- make pre-add-check FILES="internal/mcpserver/server_test.go
  cmd/mcp-server-duckduckgo/pins_test.go"` exit 0 (`go-precheck: 2 file(s) clean …`). The first `make verify` exited 2 at
  `lint` (gocognit on the new test), fixed by extracting `checkPing`; the second exited 0. The Linux and Windows host runs,
  the go-shared visibility check (C1), the commit, the push and CI are not done in this pass.
* **Deviations.** None from a row. Open: step 9 (Q9, Q9a, Q9b: the owner's installed magictools build, `make install`,
  restart and the log count); Phase 2's exit criterion waits on the pre-push host runs, the Linux race repetition, CI on
  the pushed commit and that count.

### Deviation, 2026-12-21: Phase 2 step 9 moves after the release

* **Found.** Phase 2 step 9's live count needs a magictools build that names the server on every `canonical request
  rejected` line (magictools 0040 S11 / Phase 7, recorded and not built), so Phase 2, and with it the release, could
  not proceed.
* **Decision (owner, 2026-12-21):** "Move the live check after release (Recommended)". Step 9 is struck through and
  becomes "Post-release step 1" (Phase 3): the count runs against the released ddg with the owner's currently
  installed magictools. Pass: zero `ping_failures` lines for `ddg-search` and zero `canonical request rejected` lines
  that name `ddg-search`. A rejected line with no server field is recorded, not a stop. Magictools 0040 S11 becomes a
  magictools follow-up.
* **Phase 2 exit.** Phase 2 exits without the log count, by this ruling. Its other exit items remain: the race
  repetition on the Linux machine (pre-push run) and CI green on the pushed commit (after the push). Step 10 and
  Completion Criterion 3 are amended in place.
* **Records amended.** MADR rows Q9, Q9a, Q9b and its pass 7 entry (same date). Files added to scope: none.

### Phase 3, build pass 1 (2026-12-21)

Owner's word: the ruling above, with Phase 3's build (up to, not including, any push, tag or CI step) on the
coordinator's brief. Base `9b99615` (unpushed; `origin/main` is `709b1a6`). Gates ran on this macOS machine only,
through `run-heavy`; the three-host run, the Linux race repetition, C1, the disclosure guard, the push and the tag wait.
Nothing staged or committed.

* **Step 0 (L8).** go-selfupdate-lib `origin` `v1.27.0`: tag object `9771c5eaa682…`, peeled `3bc0f45a663c5b2b0a476de0c707054725a09640`
  (`git ls-remote`). The publish workflow at that commit has `release-notes-file` (`:56`) and the checks at `:285-308`.
  No `CHANGELOG.md` in the tree (L1; `TestReleaseNotesFile` asserts it).
* **Step 0a.** Both pins in `ci.yml` moved to `3bc0f45…` (`# v1.27.0`); `release-notes-file:
  docs/release-notes/v1.5.0.md` added. This is the one `ci.yml` change L3 allows after the Phase 2 commit.
* **Step 6.** `docs/release-notes/v1.5.0.md` written (the two statements only). `scripts/check_release_notes.py` and
  `scripts/check_release_notes_test.py` added (7 cases, 0 `FAIL`, including a notes text without the risk statement and
  one without the break statement, both exit 1). `docs/guides/releasing.md`, `docs/architecture.md` and the
  `docs/README.md` row updated.
* **Version bump.** None (the tag is the version).
* **Tests and plants** (scratch copies, `plants.py` in the evidence directory; control passes, 5 of 5 caught):
  old pin restored fails `TestReleaseWorkflowPin` (`workflow missing …@3bc0f45… # v1.27.0`); `release-notes-file` line
  removed fails it; risk text removed fails `TestReleaseNotesFile` (`release notes missing go1.27.5`, `AMX`);
  `CHANGELOG.md` present fails it (`CHANGELOG.md exists (L1 …)`); notes file missing fails it (`no such file`).
* **Gates** (this macOS machine, `run-heavy`): first `make verify` exit 2 at `markdownlint` (MD013 on
  `docs/guides/releasing.md:27` and `docs/release-notes/v1.5.0.md:1`, lines this build wrote); both wrapped. Second `make
  verify` exit 0 (`No vulnerabilities found.`, `0 issues in 0 files`, `disclosure: 156 files scanned, 0 finding(s)`).
  `make pre-add-check FILES=cmd/mcp-server-duckduckgo/release_test.go` exit 0 (`go-precheck: 1 file(s) clean`).
  `check-records` and `markdownlint` ran inside `make verify`.
* **Deviations.** The one above (step 9 moved); no other. Open: Phase 3 steps 2 to 5 and the post-release count.

*Approved 2026-12-19 (owner: "Accept both; start v0.1.1 (Recommended)"). Status stays `proposed` until Phase 1 starts.*

### Phase 3, release (2026-12-21)

- Pre-push run (owner rulings "Commit on one host; three hosts at push", fleet `rulings.md`): `make verify` exit 0 on this macOS machine and on the Linux machine; the native Windows laptop's `make pre-add-check` on `cmd/mcp-server-duckduckgo/release_test.go` exit 0 with the H4 read passing (one file clean); `scripts/check_release_notes_test.py` 7 cases, 0 failed, on Linux and Windows; no L2 crash signature in any log; the Linux race repetition of `TestLegacyPingThroughProductionServer` (`GOMAXPROCS=2 -race -count=50`) `ok` in 40.9 s, no DATA RACE; C1 `{"visibility":"PUBLIC"}`; the disclosure guard over `709b1a6..1264584` exit 0.
- Owner "Push main (Recommended)": `main` pushed `709b1a6..1264584`; CI run 50908619712 `success` on `1264584`.
- Step 2 (L3, as amended 2026-12-21): `1264584` descends from the Phase 2 commit `9b99615`; `git diff --name-only 9b99615..1264584` lists only `docs/` files, `.github/workflows/ci.yml`, `cmd/mcp-server-duckduckgo/release_test.go` and `scripts/check_release_notes*.py`. Step 3 (G6): `make vuln` exit 0, "No vulnerabilities found". Step 4: C1 PUBLIC again; owner "Tag and publish v1.5.0 (Recommended)"; annotated `v1.5.0` (message `v1.5.0`, like `v1.4.0`) on `1264584`, the guard over the tag line exit 0, pushed; `git ls-remote` shows the tag peeled to `1264584`.
- Step 5 (L5): publish run 50911380984 `success`; `gh release view v1.5.0` lists the six assets (`install.ps1`, `install.sh`, the darwin-arm64, linux-amd64 and windows-amd64.exe binaries, `SHA256SUMS`), `isDraft` false, `isPrerelease` false. Step 6 (L8): the release body checked with `scripts/check_release_notes.py`: exit 0.
- Not done yet: Post-release step 1 (the live log count; Q9, Q9a, Q9b as amended 2026-12-21) waits for the owner to install `v1.5.0`, restart magictools and give the restart time.

### Post-release step 1, the live count (2026-12-21)

- The owner installed `v1.5.0` and reported the server's uptime as 13 minutes at 16:37 CST. The gateway registers the server as `duckduckgo` (log `mcp_duckduckgo_stderr.log`; the earlier `ddg-search` entry was turned off), so the count reads that log and the gateway debug log for either name. Read-only Python, by timestamp.
- Before the switch (16:20:00 to 16:22:52 CST, build `1.4.0-14-g4d5e189`): a SPAWN every 30 s, each followed by three `ping failed` lines and a `ping-restart`/`orchestrateRestart` with `reason=ping_failures`, the red baseline's restart loop.
- From the first `v1.5.0` SPAWN (16:23:01 CST) to 16:37:52 CST, about 15 minutes: SPAWN lines `{"1.5.0": 2}` (16:23:01 and 16:23:11, the second with no failure between), 0 `ping_failures` lines for the server, 0 `canonical request rejected` lines of any server. Pass per Q9a as amended. Scripts and output: the coordinator's scratch `ddg-v150-prepush/live_count.py`, `timeline.py`, `live_count.out`.
- 0019 is complete: every Completion Criterion is met, the PLAN's status moves to `implemented`.
