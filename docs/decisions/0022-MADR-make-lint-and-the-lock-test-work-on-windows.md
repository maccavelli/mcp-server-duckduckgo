---
status: accepted
date: 2026-12-26
decision-makers: repository owner
consulted: "this repository at 560624a; a Windows host run of make verify and go test (read only)"
informed: "none"
---

# Make the Makefile lint call and the lock path test work on Windows

## Context and Problem Statement

Two defects show only on Windows. Decision: the owner chose "duckduckgo Windows follow-ups" (fix the Makefile's
golangci-lint call on Windows, and the Unix-only lock test).

### Facts checked 2026-12-26

* `Makefile:13-14` builds `GOLANGCI_LINT` as `$(go env GOPATH)/bin/golangci-lint`. On Windows `go env GOPATH` returns
  a backslash path with a drive letter, and the binary on disk is `golangci-lint.exe`. Make runs the `lint` recipe
  through Git's bash, where the backslashes are consumed as escapes and the name has no `.exe`; the recipe exits 127.
* `golangci-lint` is the only tool the Makefile calls by a `GOPATH` path. `vuln` uses `go run ...govulncheck@v1.10.0`,
  which needs no path. `scripts/go-precheck.sh:118` builds the same `GOPATH/bin/golangci-lint` default; it is a bash
  wrapper outside this decision (follow-up below).
* `internal/lifecycle/lock_test.go:35-40` `TestTryLock_InvalidPath` passes `/dev/null/invalid.lock`, invalid only on
  Unix (`/dev/null` is a character device). `lock_windows.go` `TryLock` opens with `os.O_CREATE`, so on Windows the
  path is creatable and `TryLock` returns nil: the test fails. It failed the same way at `e994bdf`.

## Decision Drivers

* `make verify` must reach lint and the tests on Windows as it does elsewhere.
* The test must still fail if `TryLock` stops returning the open error.
* No change of behaviour on macOS or Linux.

## Considered Options

* Fix the Makefile path (slashes, `.exe` on Windows) and make the test build a path that is invalid on every OS.
* Skip the lint target and the test on Windows.
* Require `GOLANGCI_LINT=` to be set by hand on Windows.

## Decision Outcome

Chosen option: "Fix the Makefile path and make the test build a path invalid on every OS", because skipping hides the
defect and a hand-set variable leaves `make verify` broken by default.

Makefile: convert backslashes in `GOPATH` to slashes, and append `.exe` to the default `GOLANGCI_LINT` when
`$(OS)` is `Windows_NT`. Test: create a regular file in `t.TempDir()` and ask `TryLock` for a lock file "under" it
(`<file>/invalid.lock`). Opening a path whose parent is a regular file fails on Unix (`ENOTDIR`) and on Windows
(`ERROR_DIRECTORY` or path not found), with no per-OS branch.

### State table

| # | Input or state | Outcome | Status | Pinned by |
| --- | --- | --- | --- | --- |
| W1 | Tool path, Windows | slash path ending `golangci-lint.exe`; `make lint` runs it | decided | `make verify` on a Windows host |
| W2 | Tool path, macOS | unchanged `<GOPATH>/bin/golangci-lint` | decided | `make verify` on macOS |
| W3 | Tool path, Linux | unchanged | decided | `make lint` on Linux (when installed) |
| W4 | `GOLANGCI_LINT` set by the caller | used as given, no suffix added | decided | unchanged `?=` |
| L1 | Lock path under a regular file, Windows | `TryLock` returns an error | decided | `TestTryLock_InvalidPath` |
| L2 | Lock path under a regular file, macOS and Linux | `TryLock` returns an error | decided | `TestTryLock_InvalidPath` |
| L3 | `TryLock` stops reporting the open error | test fails | decided | plant: `TryLock` returns nil on error |
| L4 | `govulncheck`, `gofmt`, `go` | not called by a `GOPATH` path | out of scope | no change needed |
| L5 | `scripts/go-precheck.sh` default path | same defect class | out of scope | follow-up, not asked |

## Consequences

* Good, because `make verify` runs lint and the tests on Windows.
* Neutral, because the test now creates one file in a temp directory.
* Bad, because `scripts/go-precheck.sh` keeps the old default until a follow-up.
