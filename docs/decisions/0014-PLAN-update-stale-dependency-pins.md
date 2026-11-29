---
status: "implemented"
date: 2026-11-29
associated-madr: "0014-MADR-update-stale-dependency-pins.md"
---
# Implement the stale dependency pin update

Associated MADR: [0014-MADR-update-stale-dependency-pins.md](0014-MADR-update-stale-dependency-pins.md)

## Goal

Move the four pins the MADR names — `golang.org/x/net` v0.63.0,
`github.com/tidwall/gjson` v1.20.7, `github.com/tidwall/pretty` v1.3.1,
`github.com/ysmood/got` v0.42.0 — keep `fetchup` at v0.3.0, and leave
the `go` and `toolchain` lines untouched.

## Scope

In scope:

* `go.mod` and `go.sum`
* `docs/README.md` index rows for this pair

Out of scope:

* The `go 1.26.11` floor and `toolchain go1.27.4` line (0007 stands)
* Graph-only modules as hand-written pins (the MADR's build-set table)
* Pre-releases, including `go-sdk v1.9.0-pre.1`
* `mongo-driver` v2 (different module path)
* Source changes: no Go file is expected to change; if one must, that
  is a deviation to record before continuing
* Commit, push, and tags (explicit ask required)

## Grounding Reference

Re-ground at HEAD before Phase 1:

* `go.mod:19` — `golang.org/x/net v0.62.0` (direct)
* `go.mod:42` — `github.com/tidwall/gjson v1.20.4 // indirect`
* `go.mod:45` — `github.com/tidwall/pretty v1.3.0 // indirect`
* `go.mod:49` — `github.com/ysmood/fetchup v0.3.0 // indirect`
* `go.mod:51` — `github.com/ysmood/got v0.41.0 // indirect`
* `go.mod:3-5` — `go 1.26.11`, `toolchain go1.27.4`
* `~/go/pkg/mod/github.com/go-rod/rod@v0.116.2/page.go:19` — imports
  `github.com/ysmood/got/lib/lcs` (non-test)
* `~/go/pkg/mod/github.com/go-rod/rod@v0.116.2/lib/launcher/browser.go:138`
  — `fetchup.New(dir, us...)`

If any cited line has moved, re-read it and record the difference before
mutating.

## Prerequisites

* The owner has approved this plan explicitly (`proceed`, `execute the
  plan`, or equivalent). The MADR's state table has no open rows.
* The session host can run `go get`, `go build ./...`, and the gates
  below. Suite-level runs go through the `available-dev-hosts` skill
  (`run-on-host`), not the session host directly.
* Working tree clean at the start; `git status --porcelain` empty.

## Implementation Steps

### Phase 1 — set the pins and settle the graph

From the repository root, on the session host:

```bash
go get golang.org/x/net@v0.63.0 \
  github.com/tidwall/gjson@v1.20.7 \
  github.com/tidwall/pretty@v1.3.1 \
  github.com/ysmood/got@v0.42.0
go mod tidy
go build ./...
```

Stop rules:

* Stop if `go.mod` no longer says `go 1.26.11` and `toolchain go1.27.4`.
* Stop if any selected version is a pre-release.
* Stop if `go get` or `go mod tidy` moves `fetchup` off v0.3.0 or `got`
  to v0.43.0 or later; re-pin the offender (`go get
  github.com/ysmood/fetchup@v0.3.0` / `github.com/ysmood/got@v0.42.0`)
  and record the deviation.
* If `go build ./...` fails, return the module that broke to its
  previous pin, record the deviation, and build again. Do not leave a
  failing tree.

Exit criterion: `go build ./...` exits 0 with the four target pins,
fetchup v0.3.0, and the unchanged `go`/`toolchain` lines.

### Phase 2 — gates and cross-GOOS suites

On the session host:

```bash
make pre-add-check
make vuln
make lint
make check-records
make markdownlint
```

Then the full suites through the fleet, per `available-dev-hosts`:

```bash
~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any -- go test ./...
~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux -- go test ./...
```

Exit criterion: every gate exits 0 and both suite runs exit 0. A
failure is reproduced and fixed inside this plan's scope, or the
offending pin is rolled back per Phase 1's stop rule; either way the
deviation is recorded.

### Phase 3 — record and index

* Update this plan's execution record with the actual `go list -m`
  output, gate results, and suite results.
* Add the two index rows for this pair to `docs/README.md`.
* Move the MADR to `accepted` and this plan to `implemented` only when
  every completion criterion below is met.

Exit criterion: `make check-records` and `make markdownlint` pass with
the updated records and index.

## Verification

* `go list -m golang.org/x/net github.com/tidwall/gjson github.com/tidwall/pretty github.com/ysmood/got github.com/ysmood/fetchup`
  prints v0.63.0, v1.20.7, v1.3.1, v0.42.0, v0.3.0.
* `go.mod` still says `go 1.26.11` and `toolchain go1.27.4`.
* `go build ./...` exits 0 on the session host.
* `make pre-add-check`, `make vuln`, `make lint`, `make check-records`,
  `make markdownlint` exit 0.
* Both cross-GOOS suite runs exit 0.
* `git diff --stat` touches only `go.mod`, `go.sum`, the two records,
  and `docs/README.md`.

## Rollout and Rollback

Rollback is restoring the previous `go.mod` and `go.sum`
(`git checkout -- go.mod go.sum`) for any module this plan moved, then
`go build ./...` to confirm the restored tree builds. No release, tag,
or push is part of this plan.

## Rollback

The steps are under Rollout and Rollback. Restore the previous
`go.mod` and `go.sum` for any module this plan moved.

## Completion Criteria

* The five pins in Verification are at their target versions.
* The `go` and `toolchain` lines are unchanged.
* Every gate and both suite runs exited 0, recorded in the execution
  record.
* `docs/README.md` indexes this pair; `make check-records` passes.
* MADR frontmatter `status` is `accepted`; this plan's is `implemented`.

## Deviations

### 2026-11-29 — tidy moved graph-only gop

`go mod tidy` selected `github.com/ysmood/gop` v0.3.0 (from v0.2.0) as
got v0.42.0's requirement. gop is graph-only; no hand pin was written.
Recorded in the MADR's amendment of the same date. No stop rule fired:
fetchup stayed v0.3.0, got stayed v0.42.0, no pre-release was selected,
and the `go`/`toolchain` lines are unchanged.

### 2026-11-29 — windows suite leg added

Phase 2 as written names `--need any` and `--need linux`. Both landed
on `<linux-host>` (linux/amd64) by load, so the plan's cross-GOOS intent was
not yet covered. A third run, `--need windows -- go test ./...`, ran on
`<windows-host>` (windows/amd64) and exited 0. Coverage now matches
0013's windows + linux legs.

## Execution record

### 2026-11-29 — drafted

Pair written after the read-only assessment at `738b253`. No mutation
of `go.mod` or `go.sum` yet. Awaiting owner approval.

### 2026-11-29 — approval

Owner: "accept the madr, plan approved to proceed." MADR moved to
`accepted`; execution began the same turn.

### 2026-11-29 — Phase 1, pass 1

Re-grounded at `738b253`: all Grounding Reference lines matched
(`go.mod:3-5,19,42,45,49,51`; rod `page.go:19`, `browser.go:138`).
Working tree carried only the drafted pair and its index rows.

```bash
go get golang.org/x/net@v0.63.0 github.com/tidwall/gjson@v1.20.7 \
  github.com/tidwall/pretty@v1.3.1 github.com/ysmood/got@v0.42.0
go mod tidy
go build ./...
```

`go get` output: gjson v1.20.4 => v1.20.7, pretty v1.3.0 => v1.3.1,
gop v0.2.0 => v0.3.0 (tidy-driven, see Deviations), got v0.41.0 =>
v0.42.0, x/net v0.62.0 => v0.63.0. `go build ./...` exited 0.

`go list -m` after:

```text
golang.org/x/net v0.63.0
github.com/tidwall/gjson v1.20.7
github.com/tidwall/pretty v1.3.1
github.com/ysmood/got v0.42.0
github.com/ysmood/fetchup v0.3.0
golang.org/x/crypto v0.59.0
```

`go.mod` still `go 1.26.11` / `toolchain go1.27.4`. `git diff go.mod`:
4 version lines changed, nothing else.

### 2026-11-29 — Phase 2, pass 1

Session-host gates:

| Gate | Result |
|---|---|
| `make pre-add-check` | exit 0 — 73 files clean (gofmt, golangci-lint, go vet, go test, govulncheck) |
| `make vuln` | exit 0 — "No vulnerabilities found." |
| `make lint` | exit 0 — 0 issues |
| `make check-records` | exit 0 |
| `make markdownlint` | exit 0 — 50 files, 0 issues |

Fleet suites (`run-on-host`):

| Run | Host | Result |
|---|---|---|
| `--need any -- go test ./...` | <linux-host> (linux/amd64) | exit 0, elapsed 31s |
| `--need linux -- go test ./...` | <linux-host> (linux/amd64) | exit 0, elapsed 23s |
| `--need windows -- go test ./...` | <windows-host> (windows/amd64) | exit 0, elapsed 22s |

### 2026-11-29 — Phase 3, pass 1

Execution record written, MADR amendment added, index rows present
from drafting. `git diff --stat`: `docs/README.md` +3, `go.mod` 4
lines, `go.sum` 10 lines — no Go source touched. Statuses flipped:
MADR `accepted`, PLAN `implemented`. No commit, push, or tag (not
requested this turn).
