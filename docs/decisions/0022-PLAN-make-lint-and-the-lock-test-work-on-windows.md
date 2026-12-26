---
status: in-progress
date: 2026-12-26
associated-madr: "0022-MADR-make-lint-and-the-lock-test-work-on-windows.md"
---

# Implement the Windows lint path and lock test fixes

Associated MADR: [0022-MADR-make-lint-and-the-lock-test-work-on-windows.md](0022-MADR-make-lint-and-the-lock-test-work-on-windows.md)

## Goal

`make verify` gets past lint and the tests on Windows, with macOS and Linux unchanged. Scope: `Makefile`,
`internal/lifecycle/lock_test.go`, this pair and its `docs/README.md` rows.

## Grounding Reference

* `Makefile:13-14` (`GOPATH_BIN`, `GOLANGCI_LINT`) and `:22-28` (the Windows block) at `560624a`.
* `internal/lifecycle/lock_test.go:35-40`; `lock_windows.go:31-35`.
* The MADR's rows W1 to W4 and L1 to L3.

## Prerequisites

1. Re-ground the cited lines at HEAD; the tree is clean on `main`.

## Phase 1 - fix both

1. Show `TestTryLock_InvalidPath` red on a Windows host, and `make lint` exit 127 there.
2. Makefile: slash-convert `GOPATH`, add `.exe` to the default on Windows.
3. Test: lock path under a regular file from `t.TempDir()`.
4. Plant: make `TryLock` return nil on an open error in both lock files (scratch copy only); the test must fail.
5. Gates: `make verify` on a Windows host (the `disclosure-check` needs a sibling go-shared a scratch copy lacks:
   a known environment gap if it is the only failure), `make verify` on macOS, `go test ./...` on Linux,
   `make check-records`, `make markdownlint`.

Exit criterion: no blocker, every state-table row tested, plant caught.

## Rollback

Revert the commit.

## Completion Criteria

Every gate in step 5 exits 0 (the named gap excepted).

## Execution Record

Pass 1 (2026-12-26), Phase 1: see the handoff.
