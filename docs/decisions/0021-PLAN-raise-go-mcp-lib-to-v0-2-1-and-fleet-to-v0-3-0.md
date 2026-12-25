---
status: in-progress
date: 2026-12-24
associated-madr: "0021-MADR-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md"
---

# Implement the go-mcp-lib v0.2.1 and fleet v0.3.0 pin raise

Associated MADR: [0021-MADR-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md](0021-MADR-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md)

## Goal

`go.mod` requires go-mcp-lib `v0.2.1` and fleet `v0.3.0`, tidy, with every gate green. Scope: `go.mod`, `go.sum`, the
two pin constants in `cmd/mcp-server-duckduckgo/pins_test.go`, this pair and its `docs/README.md` rows. No source
change.

## Grounding Reference

* `go.mod:9,12` at `e994bdf`: go-mcp-lib `v0.2.0`, fleet `v0.2.0`.
* `cmd/mcp-server-duckduckgo/pins_test.go:18,20`: `wantFleet`, `wantCore`; `TestModulePins` at `:127`.
* The MADR's state table rows P1 to P8; its facts are re-grounded in step 1.

## Prerequisites

1. Re-ground the MADR's facts at HEAD: current pins, `go list -m -versions` for both modules, the importer search.
2. The tree is clean on `main` before the first write.

## Phase 1 - raise the pins

1. `go get github.com/maccavelli/go-mcp-lib@v0.2.1 github.com/maccavelli/mcp-server-magictools/fleet@v0.3.0`, then
   `go mod tidy`.
2. Move `wantFleet` to `v0.3.0` and `wantCore` to `v0.2.1` in `pins_test.go`.
3. Gates: `go build ./...`, `go vet ./...`, `gofmt -l .`, `make lint` for linux, darwin and windows,
   `go mod tidy -diff`, `make vuln`, `go test ./... -count=1` and `make verify` on a fleet host,
   `make check-records`, `make markdownlint`.

Exit criterion: no blocker, every state-table row tested by the suite, no plant needed: no assertion is added, and
the pin constants read red against the old values by construction (`go.mod` moved while they still read `v0.2.0`).

## Rollback

Revert the commit; `go.mod` and `go.sum` return to the 0019 pins. The three-host pre-push run is a separate step.

## Completion Criteria

Every gate in Phase 1 step 3 exits 0 and the three-host pre-push run, outside this plan's first pass, is done.

## Execution Record

Pass 1 (2026-12-24), Phase 1:

* Re-ground: pins at `go.mod` were `v0.2.0` and `v0.2.0`; `go list -m -versions` listed `v0.2.1` and `v0.3.0`; both
  proxy `.info` endpoints answered 200. `go get` then `go mod tidy` exited 0 and printed upgrades of go-mcp-lib
  `v0.2.0` to `v0.2.1`, fleet `v0.2.0` to `v0.3.0`, `x/sys` `v0.50.0` to `v0.51.0` and `x/text` `v0.44.0` to `v0.45.0`.
* `go build ./...`, `go vet ./...`, `gofmt -l .` and `go mod tidy -diff`: exit 0 each.
* `make lint`: darwin 0, windows 0, linux 0 only with `CGO_ENABLED=0` (a cross-compile from the macOS session host
  cannot run the cgo preprocessor for `net`; the first linux try, exit 2, reported one typecheck error on
  `golang.org/x/net/publicsuffix` and no finding in this repository's code).
* `make vuln` (govulncheck v1.10.0): "No vulnerabilities found", exit 0.
* `go test ./... -count=1` on the Linux fleet host: exit 0, all 13 packages `ok`.
* `make verify` on the same host: mod-check, fmt-check, lint, vet, test, vuln, check-records and markdownlint passed
  (0 issues); `disclosure-check` exited 2 there because the go-shared sibling checkout does not exist in the host's
  scratch tree. It was run on the session host, where go-shared exists: 160 files, 0 findings, exit 0.
* `make check-records` and `make markdownlint` after the records were final: exit 0 and 0 issues.
* Not done: the three-host pre-push run; it is a later step.
