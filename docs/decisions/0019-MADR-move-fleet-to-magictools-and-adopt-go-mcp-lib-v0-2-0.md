---
status: accepted
date: 2026-12-20
decision-makers: repository owner
consulted: "this repository at 18e0310; the Go module proxy and checksum database (read only); mcp-server-magictools tag fleet/v0.2.0; go-mcp-lib at its local main and tag v0.1.0 (read only); go-selfupdate-lib at 70358cb (read only); CI runs 49951817135 and 50290988575; the magictools gateway's logs on this macOS machine (read only); a read-only assessment of 2026-12-18 with two scratch clones; a missing-case review of record pass 1 (2026-12-18); record pass 4 (2026-12-19): go-mcp-lib at 5fe2224 and v0.1.0, a scratch copy of the cherry-pick of 53010eb onto v0.1.0, the proxy (read only); record pass 5 (2026-12-19): go-mcp-lib's 0019 pair as amended that day (uncommitted); record pass 6 (2026-12-20): go-mcp-lib's 0019 record pass 5 (the withdrawal of v0.1.1), go-mcp-lib's main go.mod and tags, the proxy (read only), CI run 50634712524"
informed: "the magictools gateway, which spawns this server; go-mcp-lib's 0019 patch-release stream and its 0024 release stream"
---

# Move the fleet import to magictools fleet v0.2.0 on Go 1.27.5, then adopt go-mcp-lib v0.2.0 to stop the ping restart loop

*Title amended 2026-12-19 (record pass 4): it read "… then adopt go-mcp-lib v0.2.0 to stop the ping restart loop". The
slug and filenames keep `v0-2-0`.* *Title restored 2026-12-20 (record pass 6): go-mcp-lib withdrew `v0.1.1`, so it
reads "… adopt go-mcp-lib v0.2.0 …" again, as it did before record pass 4 and as the slug does.*

Record pass 2 (2026-12-18). Pass 1 was reviewed for missing cases the same day; this pass fixes the defects that review
found and records the owner's rulings on every row it left open (see "Record passes" under More Information).
Record pass 3 (2026-12-18) applies the owner's answers to the five questions pass 2 left (rows L1, L7, L8, Q12, Q13, F8,
C7), and records Q9b's dependency on magictools 0040 S11.
Record pass 4 (2026-12-19) applies the owner's ruling "Cut go-mcp-lib v0.1.1 now (Recommended)", which replaces ruling
D2: Phase 2 takes go-mcp-lib `v0.1.1`, a patch release of `v0.1.0` carrying only `53010eb`, and the move to `v0.2.0`
becomes a later pass (row Q15). It re-decides Q0, Q12, F10, Q7, Q8, Q10 and G1's reason, adds Q0a, Q0b, Q12b and Q15,
and leaves one row open, F12.
Record pass 5 (2026-12-19) records the owner's ruling on F12, verbatim: "Newest fleet tag on core v0.1.x
(Recommended)", which narrows F8, and adds F12a and F12b from its missing-case review. It also carries a fact that
changed upstream the same day: go-mcp-lib's owner ruled its 0019 R8, verbatim: "Backport the 1.27.5 pin move
(Recommended)", so `v0.1.1` declares `go 1.27.5` with no `toolchain` line, not `go 1.27.0` (G1, Q7, Q8 and the facts
of 2026-12-19 are annotated). No row is open.
Record pass 6 (2026-12-20) applies the owner's ruling "Switch to v0.2.0 (Recommended)", which withdraws go-mcp-lib
`v0.1.1` (go-mcp-lib 0019, record pass 5): Phase 2 takes the highest unretracted go-mcp-lib `v0.2.x` again. Q0, Q0a,
Q0b, Q12, Q12b, Q15, F8, F10 and F12 are re-decided, mostly by returning to the owner's 2026-12-18 rulings, which were
made for `v0.2.x`; F12a and F12b are annotated; G1, Q7, Q8, Q10 and Q13 are annotated. Phase 1 is done and green in
CI (run 50634712524 on `709b1a6`; the PLAN's execution record). No row is open.

## Context and Problem Statement

Three things are wrong with this repository on 2026-12-18, and one more is due.

1. **The live server restarts every 30 seconds.** The magictools gateway
   health-checks each sub-server with `ping`. go-mcp-lib `v0.1.0` answers a
   legacy `ping` whose `params` are absent or `null` with `-32602 mcp: protocol
   error: canonical request rejected` (go-mcp-lib
   `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`,
   observed table at lines 37-46). After three failures the gateway restarts this
   server (magictools
   `docs/decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md`
   row S6, line 131). The gateway's per-server stderr log for `ddg-search`
   (`mcp_ddg-search_stderr.log` in magictools' cache directory) holds one
   `[BACKPLANE] SPAWN mcp-server-duckduckgo` line per spawn, written at
   `cmd/mcp-server-duckduckgo/serve.go:72`: 2881 on 2026-12-16, 2880 on
   2026-12-17 (one per 30 s), and 1848 on 2026-12-18 up to 15:23 local time, every
   one with `"version":"1.4.0-14-g4d5e189"`. The gateway's debug log
   (`magictools_debug.log`, same directory) holds 20,430 `canonical request
   rejected` lines and, for 2026-12-18 alone, 7,395 lines that contain
   `ping_failures`; the latest is a `ddg-search` restart with
   `"reason":"ping_failures"`. The fix is go-mcp-lib commit `53010eb` ("fix(mcp):
   accept legacy ping with absent or null params"), on go-mcp-lib `main` and in no
   tag. go-mcp-lib
   `docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`
   (accepted, line 2) row V28 (line 251) ships it in core `v0.2.0`. On 2026-12-18 the
   proxy's version list for `github.com/maccavelli/go-mcp-lib` is `v0.1.0` only.
   *Amended 2026-12-19 (record pass 4):* the owner ruled a patch release, `v0.1.1`,
   cut from `v0.1.0` with only `53010eb`, recorded in go-mcp-lib
   `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`
   (amendment of 2026-12-19, rows ~~R1 to R23; proposed, four open questions~~ *R1 to R29;
   proposed, no row open: corrected 2026-12-19, text-only fix pass, owner ruling "Text-only
   fix, I re-check (Recommended)", no decision changed*) and its
   PLAN's Phase 5. On 2026-12-19 the proxy's list is still `v0.1.0` only, and
   `@v/v0.1.1.info` answers 404. *Amended 2026-12-19 (record pass 5):* that record's
   second pass recorded its owner's rulings on R6 ("Tag only (Recommended)": a tag, no
   release branch), R8 ("Backport the 1.27.5 pin move (Recommended)": `v0.1.1` also
   carries go-mcp-lib 0020's move to `go 1.27.5`) and R19 (S5 moved to its 0026); it
   has two open rows of its own, R24 (how the pin move is carried) and R29 (the
   generator's fresh-clone state), and stays `proposed`. *Amended 2026-12-19 (text-only fix
   pass; that record's pass 3 ruled both, so ~~two open rows~~ no row is open):* R24, verbatim
   "One adapted backport commit (Recommended)", and R29, verbatim "Backport 494cf94's fix
   (Recommended)". The record stays `proposed` until its owner accepts it.
   *Amended 2026-12-20 (record pass 6):* ~~the patch release `v0.1.1`~~ go-mcp-lib's owner ruled, verbatim,
   "Switch to v0.2.0 (Recommended)": `v0.1.1` is withdrawn, never tagged, and the fix ships in core `v0.2.0` under
   0024 V28 as first planned (go-mcp-lib 0019, record pass 5, section "Withdrawal of `v0.1.1`"). On 2026-12-20 the
   proxy's list is still `v0.1.0` only, and `@v/v0.2.0.info` answers 404.
2. **CI on `main` is red, for two causes.** *(Amended 2026-12-20, record pass 6: both are cleared; Phase 1's push of
   `709b1a6` is green, run 50634712524.)* Run 49951817135 (`197ca8b`,
   2026-12-17) failed `make verify` at `vuln` (`Makefile:129-130`): govulncheck
   v1.10.0 reported four vulnerabilities the code calls, GO-2026-7052,
   GO-2026-7051, GO-2026-7049 and GO-2026-7038, all fixed in go1.27.5; the first
   two also name `golang.org/x/net@v0.63.0`, fixed in `v0.64.0`. The same run said
   it found "2 vulnerabilities in packages you import" that the code does not call.
   Run 50290988575 (`1c8642e`, 2026-12-18) failed earlier, at `Fetch go-shared`
   (`.github/workflows/ci.yml:17-28`), with `fatal: could not read Username for
   'https://github.com'`: earlier on 2026-12-18 `gh repo view maccavelli/go-shared`
   reported `"visibility":"PRIVATE"`. go-shared
   `docs/decisions/0001-MADR-scaffold-go-shared-workspace.md` lines 66 and 151
   decided it public. Later the same day the owner made it public again (ruling
   D1); `gh repo view maccavelli/go-shared --json visibility` then reported
   `"visibility":"PUBLIC"`. The last green run is 48558589295 on `320409b`.
3. **The fleet module moved.** The seven files below import
   `github.com/maccavelli/go-mcp-lib/fleet/{diagnostics,orchestrator,stdio}`, pinned at
   `go.mod:12` (`fleet v0.1.0`). go-mcp-lib removed its copy; `fleet v0.1.0` stays
   resolvable, and CI run 50290988575 still passed `go mod download` after the
   removal. The replacement is `github.com/maccavelli/mcp-server-magictools/fleet`
   `v0.2.0`, with the same three packages and API (the magictools 0048 notice in the
   coordinator's follow-ups ledger, `ledger/follow-ups.md:468`). Its `go.mod`
   declares `go 1.27.5` and `require github.com/maccavelli/go-mcp-lib v0.1.0`
   (magictools `fleet/go.mod:3,5` at tag `fleet/v0.2.0`).
4. **No release carries the current code.** The latest release is `v1.4.0`
   (2026-11-29, tag `738b253`). Since then
   [0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](0015-MADR-make-format-authoritative-with-one-shared-result-shape.md)
   removed `hybrid` and flattened the result shape, and
   [0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md](0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md)
   added validation and outcome fields.

This record decides how the repository gets back to green CI, onto the moved fleet
module, off the restart loop, and into a release.

### Facts grounded at `18e0310` (2026-12-18)

| Item | At HEAD | Evidence |
| :--- | :--- | :--- |
| Go floor and toolchain | `go 1.27.0` (`go.mod:3`), `toolchain go1.27.4` (`go.mod:5`) | `go.mod` |
| `MOD_VERSION` | `MOD_VERSION := 1.27.0` (`Makefile:1`); no recipe expands it (whole-tree search: one hit, the assignment) | `Makefile` |
| Core and fleet | `github.com/maccavelli/go-mcp-lib v0.1.0` (`go.mod:11`), `github.com/maccavelli/go-mcp-lib/fleet v0.1.0` (`go.mod:12`) | `go.mod` |
| x/net | `golang.org/x/net v0.63.0` (`go.mod:19`) | `go.mod` |
| Upstream pseudo-versions | `github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect` (`go.mod:26`) and `github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect` (`go.mod:35`); the assessment's tidied clone keeps both. No `github.com/maccavelli/` requirement is a pseudo-version, and there is no `replace` | `go.mod` |
| Retired fleet path in Go | 7 files: `cmd/mcp-server-duckduckgo/serve.go:13-15`, `cmd/mcp-server-duckduckgo/serve_test.go:8`, `internal/handler/search/format_contract_test.go:9`, `internal/handler/system/tools.go:4`, `internal/handler/system/tools_test.go:6`, `internal/mcpserver/server.go:9`, `internal/util/mcp_helpers.go:3` | tracked-file search for the literal path: 15 hits, these 9 Go lines plus `go.mod:12`, `go.sum:39-40`, `docs/guides/mcp-tools.md:189` and `docs/decisions/0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md:88,458` |
| Fleet identifiers this server uses | `diagnostics.NewBuffer`, `diagnostics.BufferOptions`, `diagnostics.Buffer`, `diagnostics.RegisterTool`, `diagnostics.BaseInput`, `orchestrator.Owned`, `orchestrator.Middleware`, `orchestrator.MetaKey`, `stdio.ExpectedShutdown` (imported as `fleetstdio`) | tracked Go files: `serve.go:36,66,79,90,148`, `serve_test.go:22,35`, `format_contract_test.go:156`, `system/tools.go:11,16,22`, `system/tools_test.go:12`, `mcpserver/server.go:25-26`, `util/mcp_helpers.go:6` |
| Retired names in guides | `docs/guides/mcp-tools.md:188-189` names the old `diagnostics` path; `docs/guides/developing.md:7` says `go 1.26.11` and `toolchain go1.27.4`; `docs/guides/connecting-a-client.md:9` names `mcplib.IsOrchestratorOwned`, a function of the module 0015 removed (the code calls `orchestrator.Owned()`, `serve.go:36`) | the files |
| Production constructor | `internal/mcpserver/server.go:15-31` `New`: `mcp.NewServer` with an `Implementation` and a `Diagnostics` hook (`:16-21`), then `orchestrator.Middleware()` when `orchestrator.Owned()` (`:25-29`); `serve.go:123` calls it and `serve.go:132` wraps stdio in `transport.IO` | the files |
| In-memory test harness | `internal/handler/contract_test.go:103-140` builds `mcpserver.New` plus `transport.InMemory()` | the file |
| CI | `setup-go` with `go-version-file: go.mod` (`ci.yml:13-15`); go-shared fetched at pinned SHA `3e92bda…` (`ci.yml:17-28`); `make verify GO_SHARED=…` (`ci.yml:29-31`); the `Build release` job calls go-selfupdate-lib's build workflow on every ref (`ci.yml:36-43`); the publish job runs only on a tag (`ci.yml:48-56`). `TestReleaseWorkflowPin` (`cmd/mcp-server-duckduckgo/release_test.go:210-258`) pins the fetch step's text | the files |
| Setup-go follows the `toolchain` line | run 49951817135's setup step found Go 1.27.4 in the runner's tool cache while `go.mod` said `go 1.27.0`, `toolchain go1.27.4` | CI log |
| Windows pre-add wrapper | `scripts/go-precheck.sh:45` needs a git work tree; with no files it prints `go-precheck: no Go files to check.` and exits 0 (`:73-75`); a full pass prints `go-precheck: N file(s) clean (…)` naming the checks that ran (`:225-227`) | the file |
| No CHANGELOG | the repository has no `CHANGELOG.md`; 0006 and 0009 left it out on purpose (`0006-PLAN-scaffold-agent-workspace.md:18`, `0009-MADR-reorganize-the-documentation-tree.md:88`) | the files |
| 0007 PLAN | frontmatter `status: in-progress` (`0007-PLAN-…:2`); its 2026-12-06 note (`:132-137`) says 0015 R25 superseded the floor | the file |
| `VERSION` | `3.2.0` (`VERSION:1`); nothing in the tree reads the file | whole-tree search |
| The Go-floor index row | `docs/README.md:60` at HEAD; `:62` in the tree this pair ships with, after its two index rows (`:41-42`) | the file |

### Facts outside this repository, checked 2026-12-18

* The proxy serves `github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0`:
  `.info` HTTP 200, time `2026-12-15T17:54:44Z`, origin hash `f26781a36b6c…`,
  ref `refs/tags/fleet/v0.2.0`; `.mod` HTTP 200 with `go 1.27.5`. The checksum
  database has `h1:ykUNQHFnr6DWUyqsW33x0C+47iysjp+yONtFKcinfus=` for it. No
  `replace` is needed. The proxy's `@v/list` for the fleet module is `v0.2.0` only,
  and the local magictools clone has one fleet tag, `fleet/v0.2.0`.
* `golang.org/x/net@v0.64.0` is on the proxy (2026-12-08).
* In a scratch clone the assessment rewrote the seven imports, required fleet
  `v0.2.0` through a local `replace` onto `git archive fleet/v0.2.0`, and set `go
  1.27.5` plus `toolchain go1.27.5`. `go mod tidy`, `go build ./...`, `go vet
  ./...` and `go test -count=1` of the five affected packages each exited 0. The
  tidied `go.mod` had **no** `toolchain` line: tidy drops a `toolchain` equal to
  the `go` line. Not run there: the full suite, lint, govulncheck, the proxy form.
* golang/go#81238 (open): on windows/amd64, exception dispatch can write below a
  goroutine stack and corrupt the heap, on hosts whose exception frame exceeds the
  4 KiB reserve, which includes AMX hosts. The 1.27 backport, golang/go#82978, is
  milestoned for Go 1.27.6, which is not tagged. Go 1.27.5 turns the overwrite into
  `fatal error: exception dispatched below goroutine stack bottom`, often followed by
  `unsafe.Slice: len out of range` in `runtime.hexdumpWords`. It was reproduced on
  GitHub-hosted Windows Server 2025 runners. The fleet's only Windows host has no AMX.
  Sources: magictools
  `docs/reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md`
  (lines 24-49, 186-192, 242) and the coordinator's follow-ups ledger entry of
  2026-12-15, "Move the fleet Go pin to the release that fixes golang/go#81238"
  (`ledger/follow-ups.md:493`).
* **CI runs the windows/amd64 binary on `windows-2025` on every push.** go-selfupdate-lib
  at `70358cb` (the pin at `ci.yml:41`) maps windows/amd64 to `windows-2025`
  (`internal/cmd/selfupdate-release/plan.go:23`), and its build workflow's `identity`
  job runs each staged program on its own platform's runner
  (`.github/workflows/build-selfupdate-release.yml:274-316`), in rehearsals as well as
  on tags.
* **The publish workflow writes the release notes.** At `70358cb`,
  `.github/workflows/publish-selfupdate-release.yml:358` creates the release with
  `--draft --verify-tag --generate-notes`, `:405` publishes it with `gh release edit
  --draft=false`, and `:419-435` waits for GitHub to mark it immutable; its failure text
  suggests deleting the release and re-running.
* **The live gateway negotiates `2025-11-25`.** In the gateway debug log, the 2,298
  lines that name this server and carry a `protocolVersion` all carry `2025-11-25`;
  none carries another value (the missing-case review, 2026-12-18). go-mcp-lib 0019's
  observation (lines 37-38) was made at `2025-06-18`.
* **One third of the `canonical request rejected` lines name no server.** Of 20,666
  such lines in the gateway debug log, 13,778 carry `"server":"ddg-search"` and 6,888
  are raw `[sub-server-frame]` lines with no server field (the missing-case review,
  2026-12-18).

### Facts outside this repository, checked 2026-12-19 (record pass 4)

*Annotated 2026-12-20 (record pass 6): the `v0.1.1` facts below are history; `v0.1.1` was withdrawn before any tag.
The fleet fact still holds.*

* **Fleet `v0.2.0` builds on core `v0.1.x`.** magictools `fleet/go.mod` at tag
  `fleet/v0.2.0` requires `github.com/maccavelli/go-mcp-lib v0.1.0` (the proxy's `.mod`
  is the same, HTTP 200), so it uses no go-mcp-lib API added after `v0.1.0`; the
  2026-12-18 assessment built this server with fleet `v0.2.0` and core `v0.1.0`
  (above). magictools' `main` still requires `v0.1.0` there. Minimal version
  selection with core `v0.1.1` selects `v0.1.1`.
* **`v0.1.1` adds no API.** `53010eb`'s change to `mcp/middleware_bridge.go` adds three
  unexported functions and a `case "ping"`; no exported declaration changes (go-mcp-lib
  0019 R2). Everything Phase 2's test uses exists at `v0.1.0`: `transport.IO`
  (go-mcp-lib `transport/transport.go:46` at `v0.1.0`; this server calls it at
  `serve.go:132` today), `mcp.NewServer`, and `orchestrator.Owned` /
  `orchestrator.Middleware` from fleet `v0.2.0`. The ping case is keyed on the method,
  not the revision, and `v0.1.0` already negotiates `2025-11-25` with the gateway (the
  2,298 log lines above), so Q2a's two revisions need nothing more.
* **The fix on `v0.1.0`, in a scratch copy.** go-mcp-lib's own ping tests fail three of
  six on `v0.1.0` plus the test file (`canonical request rejected`) and pass six of six
  on the cherry-pick of `53010eb` (go-mcp-lib 0019, facts of 2026-12-19).
* **`v0.1.1`'s `go.mod`.** ~~`go 1.27.0`, `toolchain go1.27.4`,~~ `golang.org/x/sys v0.41.0`,
  `golang.org/x/text v0.14.0`, as at `v0.1.0`. This server's `go 1.27.5` after Phase 1
  (G1) and its `x/sys v0.50.0` and `x/text v0.44.0` (`go.mod:21,63`) stay selected: a dependency's `toolchain` line
  is not inherited, its `go` line is a floor, and minimal version selection keeps the
  higher versions. *Amended 2026-12-19 (record pass 5; go-mcp-lib 0019 R7 and R8,
  re-decided there):* `v0.1.1` says `go 1.27.5` with no `toolchain` line, as go-mcp-lib's
  `main` has since its 0020; `x/sys v0.41.0` and `x/text v0.14.0` are unchanged (two
  requirements become direct, no version is raised). Its `go` line equals this server's
  after Phase 1, so it moves nothing; the `x/` versions above stay selected.

### Facts outside this repository, checked 2026-12-20 (record pass 6)

* **`v0.1.1` is withdrawn.** go-mcp-lib's owner ruled, verbatim: "Switch to v0.2.0 (Recommended)". go-mcp-lib's
  `origin` holds only `v0.1.0` and `fleet/v0.1.0`; the proxy's `@v/list` is `v0.1.0` only, and `@v/v0.2.0.info`
  answers 404 (2026-12-20). go-mcp-lib's 0019 records why: `v0.1.0`'s own gates failed on all three hosts, and a
  passing patch line needed about ten hand-adapted commits, all of whose fixes are already on its `main`.
* **What `v0.2.0` will declare.** It tags go-mcp-lib's `main` (0024 V28). `main`'s `go.mod` says `go 1.27.5` with no
  `toolchain` line, and requires the same versions `v0.1.0` does (go-sdk `v1.8.0`, jsonschema-go `v0.4.3`,
  santhosh-tekuri/jsonschema `v6.0.3`, uritemplate `v3.0.2`, `x/sys v0.41.0`, `x/text v0.14.0`; two moved from
  indirect to direct). This server already selects go-sdk `v1.8.0` and the higher `x/sys v0.50.0` and `x/text
  v0.44.0` (`go.mod:19,31,61`), so a move to `v0.2.0` raises no requirement as `main` stands; Q14 checks it at the tag.
* **Fleet tags.** magictools 0044 P5 moves `fleet/go.mod` to core `v0.2.0` once that tag exists; a fleet tag built on
  it is compatible with a Phase 2 that takes core `v0.2.x`.
* **Phase 1 is done.** Committed as `709b1a6` and pushed by the owner; CI run 50634712524 on it concluded `success`
  (`validate` and the `Build release` rehearsal passed; the publish job was skipped). Details are in the PLAN's
  execution record.

## Decision Drivers

* Stop the live restart loop with the published fix, not a private build of an
  untagged library commit.
* Green CI first: nothing else can be released or trusted while `main` is red.
* The fleet move and the Go bump are independent of go-mcp-lib `v0.2.0`, so they
  must not wait for it.
* No backward-compatibility work and no aliases (fleet rulings, 2026-12-13).
* Every decided row has a test or gate that is seen failing on a broken input.
* No dependency is added: every module change is a move of an existing
  requirement or a version raise of one.

## Considered Options

* One pair in three phases: Go 1.27.5, x/net, fleet move and docs now; go-mcp-lib
  `v0.2.0` and a ping test when that tag exists; then the release
* Require go-mcp-lib `53010eb` as a pseudo-version now, in the same change as the
  fleet move
* Install the `v1.4.0` release binary until go-mcp-lib `v0.2.0` exists
* Pull magictools 0040's gateway tolerance forward so the gateway stops restarting
  a server that fails `ping`
* Two pairs: the move now, the core bump in a later record
* *Added 2026-12-19 (record pass 4):* One pair in three phases, with Phase 2 taking
  go-mcp-lib `v0.1.1`, a patch release of `v0.1.0` carrying only `53010eb`; `v0.2.0`
  in a later pass

## Decision Outcome

~~Chosen option: "One pair in three phases: Go 1.27.5, x/net, fleet move and docs
now; go-mcp-lib `v0.2.0` and a ping test when that tag exists; then the release",
because it is the owner's ruling D3 and it turns CI green and moves the fleet
import without waiting on another repository. It also takes the ping fix only as
the published tag go-mcp-lib's own accepted record (0024 V28) is cutting. Phase 2
is gated on that tag; Phase 3 on Phase 2.~~

*Amended 2026-12-19 (record pass 4).* Chosen option: "One pair in three phases, with
Phase 2 taking go-mcp-lib `v0.1.1`, a patch release of `v0.1.0` carrying only
`53010eb`; `v0.2.0` in a later pass", because the owner ruled it on 2026-12-19,
verbatim: "Cut go-mcp-lib v0.1.1 now (Recommended)", replacing ruling D2. The pair
keeps the shape of ruling D3: Phase 1 turns CI green and moves the fleet import
without waiting on another repository; Phase 2 still takes the ping fix only as a
published tag, now `v0.1.1`, which differs from `v0.1.0` by ~~that one fix and no new
API~~ *(corrected 2026-12-19, text-only fix pass, no decision changed: four commits, go-mcp-lib
0019 R1: `53010eb`, the adapted `9695072` (`go 1.27.5`), `494cf94`'s fix for the fresh-clone
`coverage.json`, and the `[0.1.1]` CHANGELOG entry; still no new exported API, R2)*, so it
carries none of `v0.2.0`'s untested neighbours. Phase 2 is gated on the
`v0.1.1` tag (Q0); Phase 3 on Phase 2. Adopting `v0.2.0` is a later pass (Q15).
*Amended 2026-12-19 (record pass 5):* go-mcp-lib's owner has since ruled that `v0.1.1`
also carries its 0020 move to `go 1.27.5` (its 0019 R8); that adds no API and equals
this server's `go` line after Phase 1, so the choice above stands.

*Amended 2026-12-20 (record pass 6); the pass-4 choice above is withdrawn with `v0.1.1`.* Chosen option: "One pair in
three phases: Go 1.27.5, x/net, fleet move and docs now; go-mcp-lib `v0.2.0` and a ping test when that tag exists;
then the release", again, because go-mcp-lib's owner ruled on 2026-12-20, verbatim: "Switch to v0.2.0
(Recommended)". The option read: "Stop v0.1.1 and record why. Drive go-mcp-lib 0024 P4 and 0025 P0–P3 now, then the
joint gates and tag. ddg 0019 is re-amended so Phase 2 takes v0.2.x (one small record pass). ddg stays broken until
v0.2.0, about a day, unless you turn off ddg-search meanwhile." Phase 1 is done. Phase 2 is gated on the `v0.2.0` tag
(Q0) and takes the highest unretracted `v0.2.x` (Q12) as a version move; Phase 3 on Phase 2. There is no second core
move: Q15's later pass is folded into Phase 2.

### Phases

* **Phase 1 (can run now).** `go 1.27.5` with no `toolchain` line,
  `MOD_VERSION := 1.27.5`, `golang.org/x/net v0.64.0` (plus any raise G5 allows),
  the seven imports moved to `github.com/maccavelli/mcp-server-magictools/fleet`
  `v0.2.0`, the three stale guide lines (D1, D2, D3), the 0007 PLAN status. Gates on
  this macOS machine, the Linux machine and the Windows laptop. CI green after the
  owner's push (go-shared was made public on 2026-12-18; the gate re-checks it).
  *Done 2026-12-20 (record pass 6): committed as `709b1a6`, pushed by the owner, CI run 50634712524 green.*
* **Phase 2 (after the go-mcp-lib ~~`v0.2.0`~~ ~~`v0.1.1`~~ `v0.2.0` tag resolves through the proxy;
  amended 2026-12-19, restored 2026-12-20).** Require the highest unretracted go-mcp-lib ~~`v0.2.x`~~
  ~~`v0.1.N` with N of at least 1~~ `v0.2.x` (Q12; *restored 2026-12-20, record pass 6*) and the newest magictools
  fleet tag (F8; ~~F12 open~~ ~~*as narrowed by F12, ruled 2026-12-19: the newest fleet tag that still requires
  go-mcp-lib core `v0.1.x`*~~ *F12's narrowing withdrawn 2026-12-20 with `v0.1.1`: the newest fleet release tag, as
  ruled 2026-12-18, with F10's check of its core requirement*). A red-first test proves a param-less and a null-params
  `ping` succeed through `mcpserver.New`, at protocol revisions `2025-06-18` and
  `2025-11-25` (Q2a). The owner installs the build and restarts magictools; once a
  magictools build that names the server on every `canonical request rejected` line
  is installed (Q9b), the logs show the 30 s cadence has stopped (Q9a).
* **Phase 3 (the release).** Tag `v1.5.0` (L1) on green `main`, on the owner's word
  in that turn; the windows/amd64 asset is built with go1.27.5 and the release notes
  state the golang/go#81238 risk and the break since `v1.4.0` (L2, L8).

### Relationship to earlier records

* This record supersedes the floor value of
  [0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](0015-MADR-make-format-authoritative-with-one-shared-result-shape.md)
  row R25 (line 239: `go 1.27.0`, `toolchain go1.27.4`). R25's rule stands: published
  modules only, no local `replace`. R21's plant (line 235, "import an untagged
  go-mcp-lib commit") stands too.
* [0007-PLAN-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md](0007-PLAN-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md)
  is closed out as superseded by
  [0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md](0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md),
  which its own 2026-12-06 note already says.
* [0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md](0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md)
  and
  [0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md](0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md)
  are untouched (row D8).

### Terms used by the table

* **The L2 crash signature**: a CI or test log line containing `exception dispatched
  below goroutine stack bottom` or `unsafe.Slice: len out of range` (magictools
  0051-REPORT lines 33-37).
* **An infrastructure failure** (C7): a job whose runner was lost or which was
  cancelled, or a job whose first failing step is a setup step that runs before any
  build or test step (a checkout, `actions/setup-go`, `go mod download`, an artifact
  download, or `Fetch go-shared` while go-shared is public per C1).
* **Slash form**: a path relative to the module root passed through `filepath.ToSlash`.

### State table

Phase is the PLAN phase that pins the row. "Plant" is the deliberate defect,
applied on a scratch copy and never in the tree, that the test must catch.

| ID | Phase | Condition | Outcome | Test or gate | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| G1 | 1 | the `go` line | decided — `go 1.27.5`: fleet `v0.2.0` ~~and go-mcp-lib `v0.2.0` (0024 V25) both declare~~ declares it, and go1.27.5 fixes the four called vulnerabilities. *Amended 2026-12-19 (record pass 4):* go-mcp-lib `v0.1.1`, which Phase 2 takes, declares ~~`go 1.27.0`, a floor below this line~~ *(amended 2026-12-19, record pass 5: `go 1.27.5`, equal to this line, go-mcp-lib 0019 R7 as re-decided under its R8)*, so it does not move it; the outcome is unchanged. *Amended 2026-12-20 (record pass 6):* `v0.1.1` is withdrawn; Phase 2 takes core `v0.2.x`, which declares `go 1.27.5` (0024 V25; go-mcp-lib `main`'s `go.mod`), equal to this line | `TestModulePins/go_directive` | `go 1.27.4` |
| G2 | 1 | the `toolchain` line | decided — none. `go 1.27.5` selects go1.27.5; `go mod tidy` removes a `toolchain` equal to the `go` line (scratch evidence above), so writing one would fail `mod-check` | `TestModulePins/no_toolchain_line`; `make mod-check` (`go mod tidy -diff`) | add `toolchain go1.27.4` |
| G3 | 1 | `MOD_VERSION` at `Makefile:1` | decided — `1.27.5`, in lockstep with the `go` line as 0002, 0007 and 0015 R25 kept it; no recipe reads it | `TestModulePins/makefile_mod_version` (compares it with the `go` line) | `MOD_VERSION := 1.27.0` |
| G4 | 1 | `golang.org/x/net` | decided — `v0.64.0` or higher: GO-2026-7052 and GO-2026-7051 name `v0.63.0`, fixed in `v0.64.0` | `TestModulePins/x_net_floor` | require `v0.63.0` |
| G5 | 1 | govulncheck after G1 to G4 still reports a finding | decided — `make vuln` must exit 0. A finding fixed in a later version of a module already required is cleared by raising that requirement to the lowest fixed version govulncheck names; the PLAN records the GO ID, module and versions as a dated deviation entry. A finding that needs a new module, a major-version change, a Go release after 1.27.5, or has no fix stops the phase for the owner | `make vuln` exit 0 on all three hosts; red evidence is run 49951817135 (exit 3 at HEAD's pins) | HEAD's pins in a scratch clone reproduce exit 3 (no new run needed: run 49951817135 is that red) |
| G6 | 2, 3 | govulncheck reports a new finding after Phase 1: after Phase 2's module change, or on the commit to be tagged | decided 2026-12-18, decision-maker: owner — "Same rule in Phase 2 and at tag (Recommended)". G5's rule applies unchanged in Phase 2 and on the commit L3 names. A raise needed at the tag lands as its own commit through Phase 1's vulnerability, test, gate, pre-add and CI steps, and that commit becomes L3's commit. A finding that first appears in the tag's own CI run, after the push, stops for the owner; the tag is not deleted or moved (L7) | `make vuln` exit 0 in Phase 2 step 4 and in Phase 3 step 3 | as G5 (run 49951817135) |
| G7 | 2, 3 | Go 1.27.6 is tagged before Phase 2 or Phase 3 | decided 2026-12-18, decision-maker: owner (ruling on L2) — stay on `go 1.27.5`; the pin moves to 1.27.6 in its own record. A finding fixed only in a Go release after 1.27.5 stops the phase under G5 and G6 | `TestModulePins/go_directive` (asserts `1.27.5` through Phase 3) | `go 1.27.6` |
| F1 | 1 | the seven Go files that import the retired path | decided — each import becomes `github.com/maccavelli/mcp-server-magictools/fleet/<package>`; no other code change | `TestNoRetiredFleetPath/go_sources` (walks every `.go` file under the module root; its needle is built by concatenation, so `pins_test.go` holds no literal of the retired path and cannot match itself) | restore one old import |
| F2 | 1 | the fleet requirement in `go.mod` | decided — `github.com/maccavelli/mcp-server-magictools/fleet v0.2.0` in Phase 1, the version F8 selects from Phase 2; `github.com/maccavelli/go-mcp-lib/fleet` absent from `go.mod` and `go.sum` | `TestModulePins/fleet_module` | require `go-mcp-lib/fleet v0.1.0` beside it |
| F3 | 1, 2 | how fleet and core are resolved | decided — through the public proxy and checksum database: no `replace` directive anywhere, and no pseudo-version on any `github.com/maccavelli/` requirement. Upstream pseudo-versions are allowed: `go.mod:26` (go-spew) and `go.mod:35` (go-difflib) are indirect requirements this record does not touch | `TestModulePins/no_replace`; `make mod-check` (`go mod verify`) | add a `replace` for the fleet module; require go-mcp-lib at a pseudo-version of `53010eb` |
| F4 | 1 | behaviour of `diagnostics`, `orchestrator` and `stdio` after the move | decided — unchanged: the API is unchanged (magictools 0048 notice) | existing `TestRunSuccess`, `internal/handler/system` tests, `internal/handler/search` format-contract tests, the contract tests; green before and after | none (characterization) |
| F5 | 1 | go-mcp-lib core during Phase 1 | decided — stays `v0.1.0`, the version fleet `v0.2.0` requires | `TestModulePins/core_module` (asserts `v0.1.0` in Phase 1) | require a pseudo-version of `53010eb` |
| F6 | — | fleet packages this server does not import (`recall`) | out of scope — not imported; nothing here changes | — | — |
| F7 | — | adopting new fleet API: the `diagnostics.RegisterTool` deprecation and CSSA (magictools 0046 O5, step 4) | out of scope — its own record. F8 moves the version only; a deprecation or other finding the lint gate reports stops Phase 2 (Q7) rather than being adopted here | — | — |
| F8 | 2 | the fleet version in Phase 2 | decided 2026-12-18, decision-maker: owner — "Take the newest fleet tag"; confirmed 2026-12-18 (record pass 3), decision-maker: owner — "Confirm both (Recommended)": release versions only, never prereleases, and a retracted newest fleet tag stops Phase 2. Phase 2 requires the highest release version in the proxy's `@v/list` for `github.com/maccavelli/mcp-server-magictools/fleet` at Phase 2 step 0 (`v0.2.0` on 2026-12-18, the only one listed). If that version is retracted by the `retract` directives of its own `.mod`, the phase stops for the owner. *Narrowed 2026-12-19 (record pass 5), decision-maker: owner, on F12 — "Newest fleet tag on core v0.1.x (Recommended)":* the version is the highest fleet release version whose own `.mod` requires go-mcp-lib core `v0.1.x` (fleet `v0.2.0` on 2026-12-19); higher fleet tags on core `v0.2.x` are skipped (F12, F12a); retraction is read as F12b says. *Restored 2026-12-20 (record pass 6; go-mcp-lib's owner ruled "Switch to v0.2.0 (Recommended)", which withdraws the `v0.1.1` that F12's narrowing served):* the narrowing is withdrawn and the 2026-12-18 ruling as confirmed applies again: the highest fleet release version in the proxy's `@v/list`, never a prerelease; a retracted selection stops the phase, with retractions read as F12b says. Its core requirement is then checked by F10 | `TestModulePins/fleet_module` (asserts the selected version from Phase 2) | pin the fleet line one version lower in a scratch `go.mod` |
| F9 | 2 | the newest fleet tag's API differs from `v0.2.0` in an identifier this server uses (the nine in the facts table) | decided (implied by F8) — Phase 2 step 0 records, for each of the nine identifiers, its declaration and any `Deprecated:` comment in both versions, read from the module zips the proxy serves. A build or vet break stops the phase; a lint finding stops it (Q7). No new API is adopted (F7) | the recorded declaration table; `go build ./...` and `go vet ./...` inside `make verify` | — (no newer tag exists today; a broken build is Q6's evidence) |
| F10 | 2 | the newest fleet tag's own go-mcp-lib requirement and `go` line | decided (implied by F8) — if its core requirement is at or below the version Q12 selects, minimal version selection keeps Q12's version and Phase 2 continues; a core requirement above it, or outside ~~`v0.2.x`~~ `v0.1.x` (*amended 2026-12-19, record pass 4*), stops the phase for the owner (~~F12 asks whether F8 should instead skip such a tag~~ *F12, ruled 2026-12-19: F8 now skips a fleet tag whose core requirement is outside `v0.1.x`, so this stop is reached only by a `v0.1.x` core requirement above Q12's version*). A `go` line above `1.27.5` stops it (Q8, G7). *Re-decided 2026-12-20 (record pass 6, with Q12 back on `v0.2.x`):* a core requirement at or below Q12's version, on `v0.1.x` or `v0.2.x`, continues (minimal version selection keeps Q12's version; fleet `v0.2.0` requires `v0.1.0`); a requirement above Q12's version, or outside both lines, stops the phase for the owner; a fleet `.mod` with no core requirement imposes none and continues (F12a). The `go`-line stop is unchanged | the tag's `.mod` read from the proxy at step 0; `TestModulePins/core_module` after `go mod tidy` | in a scratch `go.mod`, raise the core line above Q12's version; `core_module` fails |
| F11 | 2 | the import paths after the fleet move | decided (implied by F8) — the import-path checks re-run: `go list` resolves `github.com/maccavelli/mcp-server-magictools/fleet/diagnostics`, `…/orchestrator` and `…/stdio` at the selected version, and `TestNoRetiredFleetPath` stays green | `go list` exit 0 for the three paths; `TestNoRetiredFleetPath` | restore one old import |
| F12 | 2 | the newest fleet release tag requires go-mcp-lib `v0.2.x` (magictools 0044 P5 moves `fleet/go.mod` to core `v0.2.0` once that tag exists; on 2026-12-19 magictools' `main` still requires `v0.1.0`) | ~~**open** (record pass 4) — F8 ("Take the newest fleet tag") and F10 (a core requirement above Q12's version stops) make Phase 2 stop for the owner if such a tag exists at step 0, which brings back the wait the 2026-12-19 ruling removed. Options under "Open question, record pass 4"~~ **decided 2026-12-19 (record pass 5), decision-maker: owner — "Newest fleet tag on core v0.1.x (Recommended)"** (option (a) under "Open question, record pass 4"): F8 narrows to the newest magictools fleet release tag that still requires go-mcp-lib core `v0.1.x` (fleet `v0.2.0` today). At Phase 2 step 0 the fleet `@v/list` is walked from the highest release version down; each version's `.mod` is read from the proxy; the first whose `github.com/maccavelli/go-mcp-lib` requirement is a `v0.1.x` version is selected. A tag on core `v0.2.x` is skipped, not a stop. This server may miss a later fleet fix until its `v0.2.0` pass (Q15). *Re-decided 2026-12-20 (record pass 6), by F12's own logic:* F12 took the newest fleet tag compatible with the core line Phase 2 takes. Phase 2 now takes core `v0.2.x` (Q12), and every fleet tag whose core requirement is at or below Q12's version is compatible with it, which is F8 and F10 as the owner ruled them on 2026-12-18. So the narrowing is withdrawn: a fleet tag on core `v0.2.x` is selected under F8 when it is the newest, and is checked by F10 like any other; nothing is skipped for its core line | the selection recorded at step 0 (every version read and its core requirement); `TestModulePins/fleet_module` asserts the selected version | ~~in a scratch selection script, a list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` requires core `v0.2.0` must select `v0.2.0`; with `v0.3.0` on core `v0.1.1` it must select `v0.3.0`~~ *replaced 2026-12-20:* in the scratch selection script with Q12's selection `v0.2.0`, a fleet list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` requires core `v0.2.0` must select `v0.3.0` and pass F10; with `v0.3.0` on core `v0.2.1` it must select `v0.3.0` and stop at F10 |
| F12a | 2 | the fleet `.mod` of a version F12 reads has no `github.com/maccavelli/go-mcp-lib` requirement, or one that is neither `v0.1.x` nor `v0.2.x` (added 2026-12-19, record pass 5, missing-case review) | decided (F12's rule read literally: only a `v0.1.x` requirement qualifies) — such a version is skipped like a `v0.2.x` one and recorded; if no fleet release version qualifies, the phase stops for the owner. Fleet `v0.2.0` qualifies today (requires core `v0.1.0`). *Superseded 2026-12-20 (record pass 6): F12 no longer skips, so nothing is skipped here; a selected fleet `.mod` with no core requirement imposes none and passes F10, and one off both core lines stops at F10* | the step-0 record | ~~the scratch selection script with a `.mod` that requires no core module: it is skipped~~ *replaced 2026-12-20:* the scratch selection script with a selected fleet `.mod` that requires no core module: it passes F10; with one that requires core `v1.0.0`: it stops at F10 |
| F12b | 2 | the fleet version F12 selects is retracted (added 2026-12-19, record pass 5, missing-case review) | decided (F8's confirmed rule "a retracted newest fleet tag stops Phase 2", read as the go command reads retractions, and as Q12 already reads them for core): the `retract` directives are taken from the `.mod` of the highest listed fleet release version, which may be a skipped core-`v0.2.x` tag, not from the selected version's own `.mod` (F8's wording "its own `.mod`" is annotated by this row). A retracted selection stops the phase for the owner; F12 does not fall through to a lower version. *Annotated 2026-12-20 (record pass 6): the rule stands. With F12's narrowing withdrawn the selection is the highest listed release version, so the `.mod` read for retractions is the selection's own, and F12b and F8's original wording coincide* | the step-0 record names the `.mod` the retractions were read from | ~~the scratch selection script with `v0.3.0`'s `.mod` retracting `v0.2.0`: it stops~~ *replaced 2026-12-20:* the scratch selection script with a list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` retracts `v0.3.0`: it stops, and does not fall through to `v0.2.0` |
| C1 | 1, 2 | CI cannot fetch go-shared (owner ruling D1) | decided 2026-12-18, decision-maker: owner — "Make go-shared public again (Recommended)". The owner changes go-shared's visibility on GitHub; `ci.yml` is unchanged. Precondition of each phase's CI gate: if go-shared is private at that gate, the phase stops. **Precondition met 2026-12-18:** the owner made go-shared public, and `gh repo view maccavelli/go-shared --json visibility` reported `PUBLIC` that day. The gate still re-checks it at run time | `gh repo view maccavelli/go-shared --json visibility` says `PUBLIC` before the push; existing `TestReleaseWorkflowPin` keeps the fetch step | red observed earlier on 2026-12-18: `PRIVATE`, and run 50290988575 failed at `Fetch go-shared` |
| C2 | 1 | the Go version CI uses | decided — follows `go.mod` (`ci.yml:15`), so go1.27.5 after G1; `ci.yml` unchanged | the Phase 1 CI run's setup step names Go 1.27.5 | none (the HEAD run showing 1.27.4 is the control) |
| C3 | 1 | CI on the pushed Phase 1 commit | decided — `validate` and the `Build release` rehearsal succeed; the publish job is skipped (not a tag) | `gh run view` conclusion `success` for that commit. *Met 2026-12-20: run 50634712524 on `709b1a6` (the PLAN's execution record)* | — (red today: runs 49951817135, 50290988575) |
| C4 | 1 | golangci-lint `v2.15.0` under go1.27.5 | decided — the pin does not change. A load failure or a new finding stops the phase; nothing is suppressed or excluded | `make lint` inside `make verify` reports `0 issues.` | none |
| C5 | 1, 2, 3 | a CI job, including the `identity` job on `windows-2025`, fails with the L2 crash signature | decided 2026-12-18, decision-maker: owner (ruling on L2: "A crash with that signature in CI stops for you, with no re-run") — the phase stops for the owner; the run ID, job and signature lines are recorded; no re-run, overriding C7 for that signature | every failed CI job's log is classified before any re-run (PLAN, "CI failure classification") | a scratch log holding the signature must classify as "stop, no re-run" |
| C6 | 3 | go-shared is private again when the tag is pushed (the tag's `validate` fetches it) | decided 2026-12-18, decision-maker: owner — "Re-check before the tag push (Recommended)". Immediately before the tag push, `gh repo view maccavelli/go-shared --json visibility` must say `PUBLIC`; otherwise nothing is pushed and the phase stops | that command's output, recorded | red observed 2026-12-18 (`PRIVATE`) |
| C7 | 1, 2, 3 | CI fails for an infrastructure reason | decided 2026-12-18, decision-maker: owner — "Re-run once automatically". An infrastructure failure (Terms above) gets one automatic re-run of the failed jobs, recorded in the execution record (run ID, attempt, job, step, the log line); a second failure stops the phase. The L2 crash signature never re-runs (C5). A `Fetch go-shared` failure first runs C1's check: `PRIVATE` stops (C1). The publish job is governed by L7: a failed publish job always stops and never gets this re-run (L7, confirmed in record pass 3) | the classification of every failed job's log; the re-run's run attempt recorded | scratch logs of a lost runner and of a test failure must classify as "re-run once" and "stop" |
| H1 | 1, 2 | where the heavy gates run | decided — `make verify` on the Linux machine (`run-on-host --need linux --no-wsl --with-git`, `GO_SHARED` set to that host's go-shared checkout); Windows `make pre-add-check` on the Windows laptop (`run-on-host --need windows --with-git`, native, never WSL; H4); `run-heavy -- make verify` on this macOS machine. One heavy run per host at a time. A missing tool (Go, golangci-lint `v2.15.0`, Python 3, `npx`, a go-shared checkout) found by the PLAN's probe stops the phase; nothing is installed on a host by this record except H3's toolchain download | step-0 probes, then the three gates exit 0 | — |
| H2 | 1, 2 | the Windows laptop's test run hits golang/go#81238 | decided — the Windows laptop has no AMX (magictools 0051-REPORT line 242), so no crash is expected. A log with the L2 crash signature stops the phase for the owner; no retry | Windows `make pre-add-check` exit 0 | — |
| H3 | 1, 2 | a gate host's Go is below go1.27.5 | decided 2026-12-18, decision-maker: owner — "Allow the auto-download". The go command may download go1.27.5 into that host's module cache (`GOTOOLCHAIN=auto`); the host's `go version` inside the module and the run log's `go: downloading go1.27.5 (…)` line are recorded in the execution record. A failed download stops the phase, as does a host whose `GOTOOLCHAIN` allows no download (the gate cannot run) | step-0 probe of `go version` and `go env GOTOOLCHAIN`; the gate log | — |
| H4 | 1, 2 | the Windows pre-add run passes vacuously (no git work tree, no files) | decided 2026-12-18, decision-maker: owner — "--with-git and a 'clean' line (Recommended)". The Windows command carries `--with-git`, and passes only with exit 0 and a line `go-precheck: N file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck).` with N at least 1 (`scripts/go-precheck.sh:227`); `go-precheck: no Go files to check.` is a failure | a read of the captured Windows log | a scratch log holding only the no-files line must fail the read |
| W1 | 1 | Windows path separators in the new walk tests | decided 2026-12-18, decision-maker: owner — "Compare with forward slashes (Recommended)". The walks compare slash-form paths with `docs/decisions/`, `docs/reports/`, `dist`, `.git` and `testdata` | `TestNoRetiredFleetPath` inside the Windows pre-add run (H4) | a scratch clone without `filepath.ToSlash`, run on the Windows laptop: `guides` fails (it then reads this pair's records) |
| D1 | 1 | `docs/guides/developing.md:7` | decided — states `go 1.27.5`, that `go.mod` has no `toolchain` line, and that CI's `setup-go` reads `go.mod` | `TestGuidesAgreeWithModule/developing_go_line` (the guide names `` `go <v>` `` with `<v>` read from `go.mod`, and contains no `toolchain go1.` string) | leave `go 1.26.11` in the guide; add `toolchain go1.27.4` to it |
| D2 | 1 | `docs/guides/mcp-tools.md:188-189` | decided — names `github.com/maccavelli/mcp-server-magictools/fleet/diagnostics` | `TestNoRetiredFleetPath/guides` (no Markdown file outside `docs/decisions/` and `docs/reports/`, in slash form, names the retired path) | restore the old path in the guide |
| D3 | 1 | `docs/guides/connecting-a-client.md:9` names `mcplib.IsOrchestratorOwned` | decided 2026-12-18, decision-maker: owner — "Fold it into Phase 1 (Recommended)". The line names `orchestrator.Owned()` from `github.com/maccavelli/mcp-server-magictools/fleet/orchestrator` | `TestGuidesAgreeWithModule/orchestrator_owned` (the guide names `orchestrator.Owned()`, and no Markdown file outside `docs/decisions/` and `docs/reports/` names `IsOrchestratorOwned`) | restore `mcplib.IsOrchestratorOwned` in the guide |
| D4 | 1 | `docs/README.md:62`, "which record sets the current Go floor" (`:60` at HEAD) | decided — points at this record, with 0015 and 0007 as history; two index rows for this pair (`:41-42`) | `make check-records` (links resolve) and a read-back | — |
| D5 | 1 | 0007 PLAN frontmatter `status: in-progress` | decided — `superseded by 0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md`, plus a dated execution-record line naming this record as the current floor | `make check-records` (status vocabulary and target existence) | a misspelt target in a scratch copy makes `check_records.py` exit 1 |
| D6 | — | 0007 MADR status `accepted` | out of scope — its 2026-12-06 amendment (lines 126-131) already records the supersession; the owner asked only for the PLAN close-out. Follow-up | — | — |
| D7 | — | `VERSION` says `3.2.0` | out of scope — nothing reads it; releases take the tag. Follow-up | — | — |
| D8 | — | 0017 and 0018 (proposed drafts, committed at `18e0310`) | out of scope — owner rulings D5 and D6: their rework is a separate record stream | — | — |
| S1 | 1 | installing the Phase 1 build | decided — no install: it still carries go-mcp-lib `v0.1.0`, so the restart loop continues until Phase 2 | the PLAN's Phase 1 has no install step (review) | — |
| Q0 | 2 | Phase 2 entry | ~~decided 2026-12-18, decision-maker: owner (ruling D2: "Wait for go-mcp-lib v0.2.0 (Recommended)") — Phase 2 starts only when the proxy serves `github.com/maccavelli/go-mcp-lib/@v/v0.2.0.info` (HTTP 200, origin ref `refs/tags/v0.2.0`) and the checksum database has the version~~ *re-decided 2026-12-19 (record pass 4), decision-maker: owner — "Cut go-mcp-lib v0.1.1 now (Recommended)", which replaces D2:* Phase 2 starts only when the proxy serves `github.com/maccavelli/go-mcp-lib/@v/v0.1.1.info` (HTTP 200, `Origin.Ref` `refs/tags/v0.1.1`) and the checksum database has the version. The tag comes from go-mcp-lib 0019's Phase 5 (rows ~~R1 to R23~~ *R1 to R29; corrected 2026-12-19, text-only fix pass*). *Re-decided 2026-12-20 (record pass 6), decision-maker: owner — "Switch to v0.2.0 (Recommended)", which withdraws `v0.1.1`; the form of D2 returns:* Phase 2 starts only when the proxy serves `github.com/maccavelli/go-mcp-lib/@v/v0.2.0.info` (HTTP 200, `Origin.Ref` `refs/tags/v0.2.0`) and the checksum database has the version. The tag comes from go-mcp-lib 0024's Phases 6 and 7 | the two read-only HTTP checks | red observed 2026-12-19: the proxy's list is `v0.1.0` only and `@v/v0.1.1.info` answers 404; *red observed 2026-12-20: the list is `v0.1.0` only and `@v/v0.2.0.info` answers 404* |
| Q0a | 2 | the `v0.1.1` tag is on GitHub but the proxy does not serve it yet (a 404, or a not-found the proxy still holds from an earlier request, such as record pass 4's) | decided 2026-12-19 (record pass 4; the form of go-mcp-lib 0024 V34 and 0019 R13) — step 0 requests `@v/v0.1.1.info` itself; a non-200 answer gets one bounded 300-second wait and one more request; non-200 twice stops the phase for the owner. No `GOPROXY=direct`, `GONOSUMDB`, `GOFLAGS=-insecure` or local `replace` (F3). *Amended 2026-12-20 (record pass 6, Q0 re-decided):* the tag is `v0.2.0` and step 0 requests `@v/v0.2.0.info`; the rule is unchanged | the two requests, recorded | a request for ~~`@v/v0.1.9.info`~~ `@v/v0.2.9.info` (*2026-12-20*) answers 404 and must classify as "not served" |
| Q0b | 2 | the checksum database lags, or disagrees with what the proxy serves | decided 2026-12-19 (record pass 4) — a lag gets Q0a's one bounded wait; a verification error from `go mod download` (`SECURITY ERROR`, `verifying module`) stops the phase for the owner; nothing is bypassed (F3) | `go mod download -json github.com/maccavelli/go-mcp-lib@v0.1.1` (*`@v0.2.0` since 2026-12-20, record pass 6*) in an empty scratch module exits 0 with `Sum` and `GoModSum` | **Plant Q0b (added 2026-12-19, text-only fix pass):** the same `go mod download -json` in an empty scratch module for `github.com/maccavelli/go-mcp-lib@v0.1.9` (*`@v0.2.9` since 2026-12-20*), a version no tag names: it exits non-zero (an `unknown revision v0.1.9` style error) and prints no `Sum`, so the gate "exits 0 with `Sum` and `GoModSum`" reports FAIL |
| Q1 | 2 | the core requirement | decided — `github.com/maccavelli/go-mcp-lib` at the version Q12 selects, from the proxy; no `replace`, no pseudo-version | `TestModulePins/core_module` (asserts that version from Phase 2) | pin `v0.1.0` |
| Q2 | 2 | legacy `ping` with no `params`, through `mcpserver.New` over a newline-framed `transport.IO` pipe, after a legacy `initialize` at each revision of Q2a | decided — answered with result `{}`, no error | `TestLegacyPingThroughProductionServer/standalone/<revision>/absent_params` (new, `internal/mcpserver/server_test.go`); red at `v0.1.0` with `-32602 … canonical request rejected` | pin `v0.1.0` |
| Q2a | 2 | the protocol revision of Q2 to Q5 | decided 2026-12-18, decision-maker: owner — "Both revisions (Recommended)". Every case runs at `2025-06-18` (go-mcp-lib 0019's reproduction) and at `2025-11-25` (the only revision the live gateway negotiates with this server); each case asserts the `initialize` result's `protocolVersion` equals the revision it sent | the `<revision>` level of every `TestLegacyPingThroughProductionServer` subtest | send `2025-06-18` in the `2025-11-25` cases; the `protocolVersion` assertion fails |
| Q3 | 2 | the same with `"params": null` | decided — answered with `{}` (go-mcp-lib 0019 S2, a tolerance the owner accepted there) | `…/standalone/<revision>/null_params`; red at `v0.1.0` | pin `v0.1.0` |
| Q4 | 2 | the same with `"params": {}` | decided — answered with `{}` before and after; this control proves the harness reaches the server at `v0.1.0`, so Q2 and Q3's red is the defect, not the harness | `…/standalone/<revision>/empty_params`; green at `v0.1.0` | none (control) |
| Q5 | 2 | Q2 to Q4 with `MCP_ORCHESTRATOR_OWNED=true`, as the gateway spawns this server | decided — same answers with the orchestrator middleware installed; the test asserts `orchestrator.Owned()` before it constructs the server | `…/orchestrated/<revision>/{absent_params,null_params,empty_params}` | pin `v0.1.0` |
| Q6 | 2 | the selected core or fleet version breaks the build of this module or of the fleet module (minimal version selection may pair them for the first time) | decided — the phase stops for the owner; no `replace`, no fork, no fleet patch | `go build ./...`, `go vet ./...` inside `make verify` | — |
| Q7 | 2 | another behaviour change of the selected versions reaches this server (message bound, new helpers, a deprecation) | decided — the existing suite and lint are the characterization; a failure stops the phase for the owner. *Amended 2026-12-19 (record pass 4):* at core `v0.1.1` the only library change from `v0.1.0` is the ping tolerance (go-mcp-lib 0019 R1, R2); the message bound and the helpers are `v0.2.0`'s and wait for its pass (Q15). *Amended 2026-12-19 (record pass 5):* `v0.1.1` also carries go-mcp-lib 0020's `go 1.27.5` pin move (its 0019 R8), which changes no API and no module version this server selects. *Amended 2026-12-20 (record pass 6, `v0.1.1` withdrawn):* Phase 2 takes core `v0.2.x`, so every behaviour change go-mcp-lib 0024 and 0025 ship reaches this server at once, as the original row expected: the frame-governed codec bound and the value cap, the changed error kinds (0024 V54), an answered operation keeping its result after a later transport failure (`3252e76`), the legacy HTTP stream fixes (this server is a stdio server), `RedactMeta`, and the ping tolerance. The existing suite and lint stay the characterization; a failure stops the phase for the owner. Adopting the new API (`ImageResult`, `ResourceLinkResult`, `ResourceError`, `StdioWithLimits`) is not part of Phase 2 (Q15) | `make verify` on the three hosts | — |
| Q8 | 2 | the selected core or fleet version demands a `go` line above `1.27.5` | decided — the phase stops for the owner (~~0024 V25 says core `v0.2.0` declares `go 1.27.5`~~ *amended 2026-12-19:* core `v0.1.1` declares ~~`go 1.27.0`, as `v0.1.0` does, go-mcp-lib 0019 R7~~ *(amended 2026-12-19, record pass 5: `go 1.27.5`, go-mcp-lib 0019 R7 as re-decided under its R8; not above this line, so no stop)*; *amended 2026-12-20, record pass 6: `v0.1.1` is withdrawn; core `v0.2.x` declares `go 1.27.5` (0024 V25), so no stop*; G7) | `TestModulePins/go_directive` and `make mod-check` | — |
| Q9 | 2 | the live gateway after the owner installs the Phase 2 build and restarts magictools | decided — a read-only Python count of the `ddg-search` stderr log and the gateway debug log, by timestamp, over at least 10 minutes from the restart time the owner gives, once Q9b holds; pass per Q9a; any other result stops the phase for the owner  *Amended 2026-12-21 (owner: "Move the live check after release (Recommended)"): the count is no longer a Phase 2 step; it runs after the v1.5.0 release, against the released `ddg-search` build and the magictools build the owner has installed, over at least 10 minutes from the restart time the owner gives. Pass per Q9a as amended. Phase 2 exits without it.* | the count, pasted into the execution record | — (red baseline: the 2026-12-16 to 2026-12-18 counts above) |
| Q9a | 2 | what "the restart loop has stopped" means in Q9's window | decided 2026-12-18, decision-maker: owner — "≥1 SPAWN, new version, 0 ping restarts (Recommended)". At least one `[BACKPLANE] SPAWN mcp-server-duckduckgo` line; every SPAWN line carries the Phase 2 build's `git describe` version, not `1.4.0-14-g4d5e189`; zero debug-log lines carrying both `"server":"ddg-search"` and `"reason":"ping_failures"`; and zero `canonical request rejected` lines naming `ddg-search` (Q9b)  *Amended 2026-12-21: the pass is zero `ping_failures` lines for `ddg-search` and zero `canonical request rejected` lines that name `ddg-search`, with at least one SPAWN line carrying the released version. The magictools S11 build is no longer a precondition.* | Q9's count | — |
| Q9b | 2 | `canonical request rejected` lines that name no server | decided 2026-12-18, decision-maker: owner — "Fix the log first": "Make the gateway name the server on every line before the check, as magictools work. Cost: a magictools change on this path." External precondition of Q9: a magictools build that names the server on every `canonical request rejected` line is installed. Until then the check cannot run and Phase 2 stops at that step. In the window, a `canonical request rejected` line with no server field means the precondition is not met and stops the phase; lines naming another server are recorded, not counted. The magictools change itself is outside this record (the coordinator takes it to magictools). Recorded 2026-12-18 (record pass 3): that change is magictools 0040's new row S11 and its Phase 7 (the gateway names the server on every `canonical request rejected` line), committed in magictools at `a5da3f2` as a decided row and a PLAN phase that is proposed and not executed. Phase 2's restart-loop check (step 9) therefore also waits on S11 / Phase 7 being built and installed  *Amended 2026-12-21: ~~precondition withdrawn~~. The precondition (an installed magictools build that names the server on every line) no longer gates Phase 2 or the release. The count runs with the owner's currently installed magictools. A `canonical request rejected` line with no server field is recorded, not a stop. Magictools 0040 S11 / Phase 7 becomes a magictools follow-up.* | the owner names the installed magictools build; Q9's count checks every such line for a server field | — |
| Q10 | — | magictools 0040, the gateway's tolerance of a server that fails `ping` | out of scope — owner ruling D2 chose waiting for `v0.2.0` (*amended 2026-12-19:* the ruling that replaced D2 chose go-mcp-lib `v0.1.1`; *amended 2026-12-20:* the ruling "Switch to v0.2.0 (Recommended)" returns to `v0.2.0`); 0040 is magictools' record | — | — |
| Q11 | — | whether tool calls succeed inside each 30 s window today; whether the DuckDuckGo, Bing and Google upstreams answer (0017 saw an `i.js` challenge) | out of scope — unverified, and not changed by this record; agents do not run the binary | — | — |
| Q12 | 2 | ~~a later core tag than `v0.2.0` exists, or `v0.2.0` is retracted, at Phase 2 entry~~ *amended 2026-12-19:* a later core patch tag than `v0.1.1` exists, or `v0.1.1` is retracted, at Phase 2 entry | ~~decided 2026-12-18, decision-maker: owner — "Highest unretracted v0.2.x (Recommended)"; confirmed 2026-12-18 (record pass 3), decision-maker: owner — "Confirm both (Recommended)": release versions only, never prereleases (`v0.2.1-rc.1` is not selected). Phase 2 requires the highest `v0.2.N` release version in the proxy's `@v/list` that the `retract` directives of the highest listed version's `.mod` do not cover, and that has a checksum-database entry~~ *re-decided 2026-12-19 (record pass 4), decision-maker: owner — "Cut go-mcp-lib v0.1.1 now (Recommended)"; the 2026-12-18 rule ("Highest unretracted v0.2.x (Recommended)", and "Confirm both (Recommended)": release versions only, never prereleases) carried to the `v0.1` line:* Phase 2 requires the highest `v0.1.N` release version with N of at least 1 in the proxy's `@v/list` that the `retract` directives of the highest listed version's `.mod` (which may be a `v0.2.x`) do not cover, and that has a checksum-database entry. A prerelease (`v0.1.2-rc.1`) is never selected. If no `v0.1.N` with N of at least 1 qualifies (for example `v0.1.1` retracted and no `v0.1.2`), the phase stops for the owner. *Re-decided 2026-12-20 (record pass 6), decision-maker: owner — "Switch to v0.2.0 (Recommended)", which withdraws `v0.1.1`; the 2026-12-18 rulings "Highest unretracted v0.2.x (Recommended)" and "Confirm both (Recommended)" apply again as first ruled:* Phase 2 requires the highest `v0.2.N` release version in the proxy's `@v/list` that the `retract` directives of the highest listed version's `.mod` do not cover, and that has a checksum-database entry. A prerelease (`v0.2.1-rc.1`) is never selected. If no `v0.2.N` qualifies, the phase stops for the owner | `TestModulePins/core_module` asserts it | pin `v0.1.0` |
| Q12b | 2 | go-mcp-lib `v0.2.0` (or any `v0.2.x`) is listed at Phase 2 entry, before or after `v0.1.1`. *Amended 2026-12-20 (record pass 6):* a version off the `v0.2` line (a `v0.1.N` with N of at least 1, or a `v0.3.x`) is listed at Phase 2 entry | ~~decided 2026-12-19 (record pass 4), decision-maker: owner — the ruling's words "ddg Phase 2 takes v0.1.1, and v0.2.0 comes later in its own pass": Phase 2 still selects by Q12 on the `v0.1` line and never selects a `v0.2.x`; a `retract` in the `v0.2.x` `.mod` that covers `v0.1.1` is honoured through Q12~~ *re-decided 2026-12-20 (record pass 6), decision-maker: owner — "Switch to v0.2.0 (Recommended)" ("ddg 0019 is re-amended so Phase 2 takes v0.2.x"):* Phase 2 selects by Q12 on the `v0.2` line only and never selects a version off it; `v0.1.1` was never tagged, and a later `v0.1.x` or a `v0.3.x` is recorded and not selected; a `retract` in the highest listed version's `.mod` that covers the `v0.2` selection is honoured through Q12 | step 0 records the whole list and the selection | ~~in a scratch selection script, a list holding `v0.1.1` and `v0.2.0` must select `v0.1.1`; a list with `v0.1.1` retracted by `v0.2.0`'s `.mod` must stop~~ *replaced 2026-12-20:* in a scratch selection script, a list holding `v0.1.0`, `v0.1.2`, `v0.2.0` and `v0.3.0` must select `v0.2.0`; a list `v0.2.0`, `v0.3.0` whose `v0.3.0` `.mod` retracts `v0.2.0` must stop |
| Q13 | 2 | the absent or null `ping` cases stay red at the selected core version | decided 2026-12-18, decision-maker: owner — "Fix in this server, then stop"; the fleet-module leg amended 2026-12-18 (record pass 3), decision-maker: owner — "Take it to magictools": "Stop here and open the fix in magictools' fleet. Cost: Phase 2 waits on a magictools change and tag." The cause is decided by evidence from a scratch harness that sends the same lines to three servers: (1) a bare `mcp.NewServer` with only an `Implementation`; (2) the same plus `orchestrator.Middleware()`; (3) `mcpserver.New`. Red at (1): the cause is in go-mcp-lib, and the phase stops. Green at (1) and (2), red at (3): the cause is in this server's code, and it is fixed inside Phase 2 with its own red-first test and a dated deviation entry naming the cause, the evidence and the files added to the phase. Green at (1), red at (2): the cause is in the fleet middleware, neither this server nor go-mcp-lib, and Phase 2 stops here: the fix is opened in magictools' fleet (the coordinator takes it there; the change itself is outside this record), and Phase 2 resumes only on a fleet tag that carries it, selected as F8 selects (the newest fleet release tag; ~~*as narrowed 2026-12-19 by F12: the newest on core `v0.1.x`*~~ *narrowing withdrawn 2026-12-20, record pass 6: the newest fleet release tag, checked by F10*) | the harness output pasted into the execution record; the fix's red-first test, if any | — |
| Q14 | 2 | the selected versions add or raise a module requirement in this graph | decided 2026-12-18, decision-maker: owner — "Copy Phase 1's rule (Recommended)". A module that appears and is not a requirement of the upgraded modules, or a raise beyond what they require, stops the phase | `git diff -- go.mod` read against the upgraded modules' `.mod` files | — |
| Q15 | — | adopting go-mcp-lib `v0.2.0` (its transport fixes, `ImageResult`, `ResourceLinkResult`, `ResourceError`, `StdioWithLimits`, the 4 MiB lift, the `go 1.27.5` floor (*amended 2026-12-19, record pass 5: the floor arrives with `v0.1.1` already, go-mcp-lib 0019 R8*)) | ~~out of scope (record pass 4; the ruling: "v0.2.0 comes later in its own pass") — a later pass of this repository: an amendment of this number or a new pair, written when `v0.2.0` is tagged. It carries this record's Phase 2 ping test unchanged as a regression check~~ *re-decided 2026-12-20 (record pass 6), decision-maker: owner — "Switch to v0.2.0 (Recommended)":* the version move to core `v0.2.x` is Phase 2 itself (Q0, Q12), with its behaviour changes under Q7; there is no later core pass. Adopting `v0.2.0`'s new API in this server (`ImageResult`, `ResourceLinkResult`, `ResourceError`, `StdioWithLimits`, the larger frame) stays out of scope: its own record if wanted, as F7 keeps new fleet API out | Phase 2's rows (Q0 to Q14) | — |
| L1 | 3 | the release version | decided 2026-12-18, decision-maker: owner — "v1.5.0" (not the recommended `v2.0.0`). The tag is `v1.5.0`. The release notes state the break since `v1.4.0`: 0015 removed the `hybrid` format and the `data`, `results_md` and `version` result keys. The ruling also names a CHANGELOG; the repository has none (facts table). Ruled 2026-12-18 (record pass 3), decision-maker: owner — "Release notes only (Recommended)": the break (`hybrid` removed, result keys changed) is stated in the `v1.5.0` release notes (L8), and no `CHANGELOG.md` is created, so the exclusion of 0006 and 0009 stands | `git describe --exact-match` at the tagged commit says `v1.5.0`; `gh release view v1.5.0 --json body` holds the break statement (L8); no `CHANGELOG.md` exists in the tree | create `CHANGELOG.md` in a scratch copy and run the Phase 3 step-0 tree check; it fails |
| L2 | 3 | releasing a windows/amd64 binary built with go1.27.5 (golang/go#81238) | decided 2026-12-18, decision-maker: owner — "Ship on 1.27.5, state the risk (Recommended)": "Release on go1.27.5, put the risk in the release notes, move the pin at Go 1.27.6 in its own record. A crash with that signature in CI stops for you, with no re-run." The Windows asset ships; the notes state the risk (L8); the pin move is G7's record; a CI crash is C5 | L5's asset list includes the Windows binary; `gh release view v1.5.0 --json body` holds the risk statement | — |
| L3 | 3 | what is tagged | decided — the `origin/main` commit whose SHA Phase 3 step 2 records: it descends from the Phase 2 commit; every commit after the Phase 2 commit changes only `docs/` or is a G6 raise (*amended 2026-12-21, owner verbatim "Amend L3 to admit them (Recommended)": also admitted are Phase 3's own release-wiring files, `.github/workflows/ci.yml` (the go-selfupdate-lib pin move and `release-notes-file`), `cmd/mcp-server-duckduckgo/release_test.go` (the pin and notes-file tests) and `scripts/check_release_notes.py` with `scripts/check_release_notes_test.py` (L8's notes check)*); CI concluded `success` on that exact SHA. Phase 3 step 4 tags that SHA (a G6 raise at step 3 makes step 2 record the new SHA). Amended 2026-12-18 (record pass 3), a defect found in review: the `ci.yml` go-selfupdate-lib pin move of Phase 3 step 0a is neither a `docs/` change nor a G6 raise, so the rule above would refuse it. L3 allows exactly that pin move, as one commit that changes only the two go-selfupdate-lib workflow pins (`ci.yml:41`, `:56`) and sets `release-notes-file`, and nothing else outside `docs/` and G6 raises. The notes file (L8) is committed before step 2 records the SHA, because the workflow reads it at the tagged commit | `gh run list --commit <sha>` conclusion `success`; `git merge-base --is-ancestor` | — |
| L4 | 3 | who tags | decided — the owner's word in that turn; an annotated tag like `v1.4.0`; its push publishes the self-update release (`ci.yml:48-56`) and needs the owner's word in that turn | owner's message; `git cat-file -t <tag>` says `tag` | — |
| L5 | 3 | the published release | decided — six assets: the three binaries in `selfupdate-release.json`, `SHA256SUMS`, `install.sh`, `install.ps1` | `gh release view <tag> --json assets` lists the six names | — |
| L6 | — | `docs/guides/releasing.md:5` says its facts were checked against `v1.2.0` | out of scope — the guide's facts still hold; re-checking it is a follow-up | — | — |
| L7 | 3 | the publish job fails, or leaves a partial release (fewer than six assets, a draft, a failed attestation or immutability wait) | decided 2026-12-18, decision-maker: owner — "Stop; no tag delete or edit without you (Recommended)". The phase stops; the run ID, the failing step and `gh release view` output are recorded; no tag deletion, re-tag, release deletion, release edit or job re-run without the owner's ruling, whatever the workflow's own failure text suggests. Confirmed 2026-12-18 (record pass 3), decision-maker: owner — "Confirm both (Recommended)": a failed publish job always stops, and never gets C7's automatic re-run, because a re-run after the draft exists would hit the workflow's refuse-existing-release check | `gh run view` conclusion; L5's asset read; the classifier's second rule ("CI failure classification") | a scratch log of a failed publish job must classify as "stop", not "re-run once" |
| L8 | 3 | how L1's and L2's statements reach the release notes (the workflow generates them, `publish-selfupdate-release.yml:358`) | decided 2026-12-18 (record pass 3), decision-maker: owner — "Write the notes before publishing (Recommended)". This replaces the earlier ruling "gh release edit, on your word (Recommended)", which is withdrawn. The risk text (L2) and the break statement (L1) go into the release notes as the release is created, so there is no post-publish `gh release edit` and no edit of an immutable release. The publish step must accept notes up front; Phase 3 stops, before any tag is pushed, if it cannot. At `70358cb` the workflow's only notes argument is `--generate-notes` (`publish-selfupdate-release.yml:358`) and it has no notes input (`:12` onward lists inputs; a read-only search of the file for "notes" finds `:358` alone), so that condition is not met at the pin as it stands (PLAN Phase 3 step 0). Dependency recorded 2026-12-18 (record pass 3), on the owner's ruling "Add a notes input to go-selfupdate-lib (Recommended)": Phase 3 waits for a go-selfupdate-lib release that carries the optional `release-notes-file` input to `publish-selfupdate-release.yml`, decided in go-selfupdate-lib `docs/decisions/0048-MADR-accept-release-notes-in-the-publish-workflow.md` (proposed; release `v1.27.0`, tagged by the owner), and then for a Phase 3 step that moves this repository's go-selfupdate-lib workflow pins (`ci.yml:41`, `:56`) to that release's commit and passes the notes file through the new input | `gh release view v1.5.0 --json body` read back holds both statements, with no edit made after publication | a scratch notes file without the risk text must fail the body check |

### Confirmation

Phase 1's new tests (`TestModulePins`, `TestNoRetiredFleetPath`,
`TestGuidesAgreeWithModule`) are written first and run against `18e0310` in a
scratch clone. Expected red there: `go_directive`, `no_toolchain_line`, `x_net_floor`,
`fleet_module`, `go_sources`, `guides`, `developing_go_line` and `orchestrator_owned`.
Expected green there: `core_module`, `makefile_mod_version` (`MOD_VERSION` and the `go`
line are both `1.27.0`) and `no_replace` (no `replace`, no `github.com/maccavelli/`
pseudo-version); their red comes from the plants. A read-only emulation of these rules
over `18e0310` (record pass 2) gave exactly this split. Phase 2's
`TestLegacyPingThroughProductionServer` is run against the Phase 1 tree (core
`v0.1.0`), where the absent and null cases fail in both modes at both revisions and
the empty-params control passes. Each plant in the table is applied on a scratch copy
and must be caught; the PLAN records every red and every catch. The heavy gates (H1),
govulncheck (G5, G6), CI (C3) and the live log count (Q9) close the phases.

## Consequences

* Good, because CI can go green without waiting on go-mcp-lib, and the four
  called vulnerabilities leave the build.
* Good, because the import moves to the module that is maintained, with no code
  change and no `replace`.
* Good, because the ping fix arrives as a published tag, tested through this
  server's production constructor at the revision the gateway actually uses, not
  only in the library.
* Neutral, because the restart loop continues until go-mcp-lib ~~`v0.2.0`~~ `v0.1.1`
  exists and Phase 2 is installed: about 2,880 spawns a day, ~~the duration of
  go-mcp-lib's 0024 and 0025 phases~~ *amended 2026-12-19:* for go-mcp-lib 0019's
  Phase 5 (about a day of records and one build, after the owner answers its four
  questions) instead of 0024's and 0025's remaining phases. *Amended 2026-12-19
  (record pass 5):* three of those four are ruled and one is settled; that record's
  second pass opened two more (its R24 and R29), which Phase 5 waits on. *(Amended
  2026-12-19, text-only fix pass: both were ruled in that record's pass 3; no row is open.)*
  *Amended 2026-12-20 (record pass 6):* `v0.1.1` is withdrawn; the loop continues until
  go-mcp-lib `v0.2.0` is tagged and Phase 2 is installed, about a day by the estimate put
  to the owner, unless the owner turns `ddg-search` off meanwhile.
* ~~Bad, because this server moves its core requirement twice: to `v0.1.1` here, and to
  `v0.2.0` in a later pass (Q15), with a second gate and CI round.~~ *Amended 2026-12-20
  (record pass 6):* Neutral, because the core requirement moves once, to `v0.2.x`, but
  that move brings every `v0.2.0` behaviour change at once (Q7).
* ~~Bad, because a newer fleet tag built on core `v0.2.x` stops Phase 2 as the rows
  stand (F10), until F12 is answered.~~ ~~*Amended 2026-12-19 (record pass 5, F12
  ruled):* Bad, because Phase 2 skips a newer fleet tag built on core `v0.2.x`, so this
  server may miss a later fleet fix until its `v0.2.0` pass (Q15); Phase 2 no longer
  stops on such a tag.~~ *Amended 2026-12-20 (record pass 6):* Good, because a newer
  fleet tag built on core `v0.2.x` is now taken, not skipped (F8, F10, F12).
* Bad, because Phase 2 cannot finish until a magictools build names the server on
  every `canonical request rejected` line (Q9b), work outside this repository.
* Bad, because Phase 2 pairs the newest fleet tag with core ~~`v0.2.x`~~ ~~`v0.1.x`~~
  (*amended 2026-12-19*) `v0.2.x` (*restored 2026-12-20*), a pairing no repository may have built yet; Q6 stops on a break, and a newer fleet tag that
  deprecates an identifier this server uses stops on the lint gate (F7, F9, Q7).
* Bad, because `v1.5.0` ships breaking changes under a minor version (L1); the
  release notes say so.
* Bad, because a go1.27.5 Windows binary carries the golang/go#81238 risk until Go
  1.27.6 (L2), and the CI `identity` job on `windows-2025` can stop a phase on it (C5).
* Bad, because the release notes must be supplied as the release is created (L8),
  which the publish workflow at the pinned go-selfupdate-lib does not yet accept;
  Phase 3 stops until it does.
* Bad, because CI depends on go-shared staying public, a setting outside this
  repository (C1, C6); it was private for part of 2026-12-18.

## Pros and Cons of the Options

### One pair in three phases

* Good, because Phase 1 is independent of another repository and scratch-proven.
* Good, because the ping fix comes from a tag go-mcp-lib's accepted 0024 is cutting.
* Bad, because one PLAN carries a phase gated on another repository's tag.
* Bad, because (*added 2026-12-19*) `v0.2.0` is days of builds away, and the restart
  loop runs until then.

### One pair in three phases, Phase 2 on go-mcp-lib `v0.1.1` (added 2026-12-19; chosen 2026-12-19, withdrawn 2026-12-20)

*Annotated 2026-12-20 (record pass 6): go-mcp-lib withdrew `v0.1.1` ("Switch to v0.2.0 (Recommended)"), so this
option is no longer available; the first option, "One pair in three phases", is chosen again.*

* Good, because `v0.1.1` is ~~`v0.1.0` plus the one fix, with no new API~~ *(corrected
  2026-12-19, text-only fix pass: `v0.1.0` plus four commits, `53010eb`, the adapted
  `9695072`, `494cf94`'s coverage.json fix and the `[0.1.1]` CHANGELOG entry, with no new
  exported API)* (go-mcp-lib 0019 R1, R2), so Phase 2 tests the fix and nothing else.
* Good, because the restart loop can stop days earlier, through a published tag, with
  no pseudo-version (F3, 0015 R25).
* Bad, because go-mcp-lib gains a second release line, and this server moves its core
  requirement again for `v0.2.0` (Q15). *(Amended 2026-12-19, record pass 5: go-mcp-lib
  ruled "Tag only", so no second line is pushed; only the move again for `v0.2.0`
  remains.)*
* Bad, because Phase 2 still waits on a tag from another repository, whose own
  record has four open questions (go-mcp-lib 0019 R6, R8, R10, R19). *(Amended
  2026-12-19, record pass 5: those are settled; ~~its R24 and R29 are open~~ *(text-only
  fix pass: its R24 and R29 were ruled in its pass 3; no row is open)*.)*

### Require `53010eb` as a pseudo-version now

* Good, because the restart loop stops days earlier.
* Bad, because it builds on an untagged commit, against 0015 R25's published-modules
  rule and the plant of 0015 R21 ("import an untagged go-mcp-lib commit").
* Bad, because `53010eb`'s neighbours on go-mcp-lib `main` are mid-release (0024
  Phase 3) and would ride along untested.

### Install the `v1.4.0` release binary meanwhile

* Good, because `v1.4.0` predates the go-mcp-lib migration, so its `ping` works.
* Bad, because it drops the 0015 and 0016 contract: `hybrid` returns, the result
  shape changes, and the gateway's stored schemas must re-sync twice.

### Pull magictools 0040 forward

* Good, because the gateway would stop restarting any server it cannot ping.
* Bad, because it is work in magictools during its CSSA and HFSC focus, and this
  server would still fail every `ping`.

### Two pairs

* Good, because each record is smaller.
* Bad, because two reviews for one dependency line, and the owner ruled one pair.

## More Information

### Owner rulings, 2026-12-18

Decision-maker: owner. Each ruling is a row of the state table.

* **D1** (C1): "Make go-shared public again (Recommended)". Done by the owner on
  2026-12-18; `gh repo view maccavelli/go-shared --json visibility` reported
  `PUBLIC` that day.
* **D2** (Q0, Q10): ~~"Wait for go-mcp-lib v0.2.0 (Recommended)".~~ Replaced on
  2026-12-19 by "Cut go-mcp-lib v0.1.1 now (Recommended)" (see the next section).
* **D3** (this record's shape): "One 0019 pair, three phases (Recommended)" —
  "Phase 1 now (Go, x/net, fleet move, CI, docs); Phase 2 after the go-mcp-lib
  v0.2.0 tag (adopt it plus the ping test); Phase 3 the release. Reviewed for
  missing cases before code."
* **D5, D6** (D8): 0017 and 0018 were committed as proposed drafts; their rework
  is a separate record stream.
* **L1** (L1): "v1.5.0".
* **L2** (L2, C5, G7): "Ship on 1.27.5, state the risk (Recommended)".
* **Guide line 9** (row D3): "Fold it into Phase 1 (Recommended)".
* **The review's rows**, taken one by one: Q2a "Both revisions (Recommended)"; Q9a
  "≥1 SPAWN, new version, 0 ping restarts (Recommended)"; Q9b "Fix the log first";
  H4 "--with-git and a 'clean' line (Recommended)"; G6 "Same rule in Phase 2 and at
  tag (Recommended)"; Q12 "Highest unretracted v0.2.x (Recommended)"; Q13 "Fix in
  this server, then stop"; Q14 "Copy Phase 1's rule (Recommended)"; F8 "Take the
  newest fleet tag" (rows F8 to F11); H3 "Allow the auto-download"; C6 "Re-check
  before the tag push (Recommended)"; C7 "Re-run once automatically"; L7 "Stop; no
  tag delete or edit without you (Recommended)"; L8 "gh release edit, on your word
  (Recommended)", withdrawn in pass 3; W1 "Compare with forward slashes (Recommended)".

### Owner ruling, 2026-12-19

Decision-maker: owner. Verbatim: "Cut go-mcp-lib v0.1.1 now (Recommended)". The option
as put read: "Release branch from v0.1.0 plus 53010eb, tagged v0.1.1 on your word.
Amends go-mcp-lib's open 0019 pair and ddg 0019 (replaces D2; ddg Phase 2 takes v0.1.1,
and v0.2.0 comes later in its own pass). Cost: about a day of records plus one build.
ddg then waits only on go-selfupdate-lib 0048." It replaces **D2** (Q0, Q10) and is
recorded in rows Q0, Q12, Q12b and Q15; Q0a, Q0b and F12 are the missing cases record
pass 4 found. *Withdrawn 2026-12-20 by the ruling in the next section.*

### Owner ruling, 2026-12-20

Decision-maker: owner (put to the owner in go-mcp-lib's stream). Verbatim: "Switch to v0.2.0 (Recommended)". The
option as put read: "Stop v0.1.1 and record why. Drive go-mcp-lib 0024 P4 and 0025 P0–P3 now, then the joint gates
and tag. ddg 0019 is re-amended so Phase 2 takes v0.2.x (one small record pass). ddg stays broken until v0.2.0, about
a day, unless you turn off ddg-search meanwhile." It withdraws the 2026-12-19 ruling's `v0.1.1` and is recorded in
rows Q0, Q0a, Q0b, Q12, Q12b and Q15 (re-decided), F8, F10 and F12 (re-decided by F12's own logic for `v0.2.x`, which
returns them to the 2026-12-18 rulings), F12a and F12b (annotated), and G1, Q7, Q8, Q10 and Q13 (annotated).

### Open question, record pass 4

*Ruled 2026-12-19 (record pass 5), decision-maker: owner. Verbatim: "Newest fleet tag on
core v0.1.x (Recommended)": option (a). Rows F8 (narrowed), F10 (annotated), F12, and
the missing cases F12a and F12b. Kept below as it was put.*

**F12, a newest fleet tag that needs core `v0.2.x`.** magictools 0044 P5 moves
`fleet/go.mod` to go-mcp-lib `v0.2.0` once that tag exists. If magictools tags its fleet
module on it before Phase 2 step 0, F8 picks that tag and F10 stops the phase.

* (a) *Recommended:* F8 selects the highest fleet release tag whose own go-mcp-lib
  requirement is on the `v0.1` line; a newer fleet tag that needs core `v0.2.x` waits
  for the `v0.2.0` pass (Q15). Cost: it narrows the owner's F8 ruling ("Take the newest
  fleet tag"), and Phase 2 may ship with an older fleet than the newest.
* (b) Keep F8 and F10 as ruled: such a tag stops Phase 2 for the owner. Cost: if
  magictools tags first, this server waits again, the wait the 2026-12-19 ruling
  removed.
* (c) Pin fleet `v0.2.0` in Phase 2 and drop F8's selection. Cost: any fleet fix after
  `v0.2.0` waits for the `v0.2.0` pass, and F8 to F11 become moot.

### Options the owner ruled on

These were the open rows of record pass 1, kept as written then; each now carries
its ruling.

**L1, the release version.** `v1.4.0` is the last release. 0015 removed the
`hybrid` format value (a caller that sends it now gets a tool error) and removed
`data`, `results_md` and `version` from the result; 0016 added fields.

* (a) *Recommended:* `v2.0.0`, because the changes break callers of `v1.4.0`.
  Cost: a `v2` tag on a module path without `/v2` is not a valid Go module
  version, so `go install …@v2.0.0` and the module proxy refuse it; nothing in this
  repository documents installing that way (installs use release assets and
  `update`).
* (b) `v1.5.0`. Cost: a breaking change under a minor version.
* (c) `v2.0.0` with the module path moved to `…/mcp-server-duckduckgo/v2`. Cost:
  every internal import rewritten, for a module nobody imports.

Ruled 2026-12-18: (b), "v1.5.0".

**L2, the Windows binary and golang/go#81238.**

* (a) *Recommended:* release on go1.27.5 with the risk stated in the release notes,
  and move the pin when Go 1.27.6 ships (the fleet ruling of 2026-12-15). Cost: the
  Windows binary can crash on an AMX machine when it handles a Windows exception;
  the fleet's only Windows host has no AMX.
* (b) Release without the windows/amd64 asset. Cost: a change to
  `selfupdate-release.json` and `TestReleaseSpec`, a new decided row, and Windows
  installs stay on `v1.4.0`.
* (c) Wait for Go 1.27.6. Cost: an unbounded delay; `update` keeps offering
  `v1.4.0`, which predates 0015 and 0016.

Ruled 2026-12-18: (a).

**D3, `docs/guides/connecting-a-client.md:9`.**

* (a) *Recommended:* fold it into Phase 1: one line, the same `orchestrator`
  package the move touches, pinned by the guides subtest. Cost: none beyond the line.
* (b) A ledger follow-up. Cost: the guide names a removed function until then.
* (c) Leave it. Cost: the guide stays wrong.

Ruled 2026-12-18: (a).

### Record passes

* **Pass 1, 2026-12-18.** The draft: 45 rows, three open (D3, L1, L2). A missing-case
  review the same day found ten defects and proposed seventeen rows.
* **Pass 2, 2026-12-18.** Fixes the ten defects: F3's pseudo-version clause scoped to
  `github.com/maccavelli/` requirements; the PLAN's Phase 1 red step lists the exact
  red and green sets; `go_sources` builds its needle by concatenation; D1's wording and
  test agree; D2's excluded folders agree between the records; the retired-path count
  lists all fifteen hits; the index row is cited as `docs/README.md:62`; the PLAN's
  Grounding Reference lists every citation; the PLAN's Rollback names the
  vulnerabilities a Phase 1 revert brings back; L3 and Phase 3 name the same commit.
  Records the owner's rulings on L1, L2, D3 and the review's rows, adding G6, G7,
  F8-F11, C5-C7, H3, H4, W1, Q2a, Q9a, Q9b and Q12-Q14. No row is open; the L1
  CHANGELOG clause is put back to the owner.
* **Pass 3, 2026-12-18.** A narrow pass applying the owner's answers to the five
  questions pass 2 left, and nothing else: L1 "Release notes only (Recommended)" (no
  CHANGELOG); Q13 "Take it to magictools" (a fault in the fleet middleware stops Phase
  2 and goes to magictools' fleet); L8 "Write the notes before publishing
  (Recommended)" (replaces `gh release edit`); Q12 and F8 "Confirm both
  (Recommended)"; L7 and C7, the same answer (a failed publish job never gets the
  automatic re-run). Also records that Phase 2's restart-loop check waits on
  magictools 0040 S11 / Phase 7 (`a5da3f2`). No row is open.
* **Pass 4, 2026-12-19.** Applies the owner's ruling "Cut go-mcp-lib v0.1.1 now
  (Recommended)", which replaces D2. The title changes from "adopt go-mcp-lib v0.2.0" to
  "adopt go-mcp-lib v0.1.1"; the slug and filenames stay. Re-decided: Q0 (entry on the
  `v0.1.1` tag), Q12 (highest unretracted `v0.1.N`, N of at least 1); amended: G1's
  reason, F10 (`v0.1.x`), Q7, Q8, Q10, the Decision Outcome and Phase 2. Added from the
  pass's missing-case review: Q0a (the tag not yet served), Q0b (the checksum database
  lagging), Q12b (`v0.2.0` listed first), Q15 (the `v0.2.0` adoption, out of scope) and
  F12 (open). A retraction of `v0.1.1` is covered by Q12. Answers to the brief's
  questions, with evidence: fleet `v0.2.0` requires core `v0.1.0` and uses no later API;
  Phase 2's test needs nothing `v0.1.1` lacks (facts of 2026-12-19). One row is open:
  F12.
* **Pass 5, 2026-12-19.** Records the owner's ruling on F12, verbatim: "Newest fleet tag
  on core v0.1.x (Recommended)": F8 narrows to the newest fleet release tag whose `.mod`
  requires go-mcp-lib core `v0.1.x` (fleet `v0.2.0` today); F10 and Q13 are annotated.
  Added from the pass's missing-case review: F12a (a fleet `.mod` with no core
  requirement, or one off both lines, is skipped; none qualifying stops) and F12b
  (retractions are read from the highest listed fleet version's `.mod`, as Q12 reads
  core's; a retracted selection stops). Carries go-mcp-lib's same-day rulings on its
  0019 R6 (tag only) and R8 (`v0.1.1` declares `go 1.27.5`): the facts of 2026-12-19, the
  Decision Outcome, G1, Q7, Q8, Q15, the Consequences and the chosen option's Pros and
  Cons are annotated; no outcome of this record changes. No row is open.
* **Pass 6, 2026-12-20.** Applies the owner's ruling "Switch to v0.2.0 (Recommended)": go-mcp-lib withdrew `v0.1.1`
  before any tag. The title returns to "adopt go-mcp-lib v0.2.0"; the slug and filenames never changed. Re-decided:
  Q0 (entry on the `v0.2.0` tag), Q0a and Q0b (the same rules for `v0.2.0`; plants on `v0.2.9`), Q12 (highest
  unretracted `v0.2.N`, the 2026-12-18 rulings), Q12b (versions off the `v0.2` line are never selected), Q15 (the
  version move is Phase 2; new API stays out), F8 and F10 (F12's narrowing withdrawn; the 2026-12-18 rulings, with
  F10's check stated for a fleet tag on core `v0.1.x` or `v0.2.x`), F12 (re-decided by its own logic: the newest
  fleet tag compatible with the core line Phase 2 takes, which on `v0.2.x` is F8 plus F10). Annotated: F12a, F12b,
  G1, Q7, Q8, Q10, Q13, C3 (met by run 50634712524), the Context, the Decision Outcome, the Phases, the
  Consequences and the pass-4 option. Phase 1 is done and green in CI. Q15 moves from out of scope to decided. No
  row is open.
* **Pass 7, 2026-12-21.** Applies the owner's ruling "Move the live check after release (Recommended)": Q9, Q9a and Q9b amended
  (the live log count moves to after the v1.5.0 release; pass is zero `ping_failures` and zero `canonical request rejected`
  lines naming `ddg-search`; a rejected line with no server field is recorded, not a stop; magictools 0040 S11 becomes a
  magictools follow-up). No row opened; 0 open.

### Related records

go-mcp-lib `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`
(proposed; rows S1-S4 and S6 built in `53010eb`; amended 2026-12-19 with the `v0.1.1`
patch release, rows ~~R1 to R23~~ *R1 to R29* and its PLAN's Phase 5; second pass the same day: R6, R8
and R19 ruled, R24 to R29 added, ~~R24 and R29 open~~ *R24 and R29 ruled in its pass 3 (text-only fix pass, 2026-12-19)*, S5 moved to its 0026;
*record pass 5, 2026-12-20: `v0.1.1` withdrawn, its Phase 5 stopped at build pass 2, accepted with no open row*),
`docs/decisions/0024-MADR-release-core-v0-2-0-with-the-image-and-resource-link-helpers.md`
(accepted; V25, V28), magictools
`docs/decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md`
(proposed; S6, and S11 with Phase 7 at `a5da3f2`) and
`docs/reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md`,
go-shared `docs/decisions/0001-MADR-scaffold-go-shared-workspace.md`, and
go-selfupdate-lib at `70358cb` (`internal/cmd/selfupdate-release/plan.go`,
`.github/workflows/build-selfupdate-release.yml`,
`.github/workflows/publish-selfupdate-release.yml`).

*Accepted 2026-12-19 (owner: "Accept both; start v0.1.1 (Recommended)"), at record pass 4 with its text-only fix: 63 decided, 9 out of scope, 0 open.*

*Stays accepted 2026-12-20 at record pass 6 (owner ruling "Switch to v0.2.0 (Recommended)"): no row opened; Q15 moved from out of scope to decided; 0 open.*
