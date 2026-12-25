---
status: accepted
date: 2026-12-24
decision-makers: repository owner
consulted: "this repository at e994bdf; go-mcp-lib CHANGELOG.md at v0.2.1 (read only); magictools fleet/CHANGELOG.md at tag fleet/v0.3.0 (read only); the Go module proxy (read only)"
informed: "the magictools gateway, which spawns this server"
---

# Raise go-mcp-lib to v0.2.1 and the magictools fleet module to v0.3.0

## Context and Problem Statement

[0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md](0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md)
pinned `github.com/maccavelli/go-mcp-lib v0.2.0` and
`github.com/maccavelli/mcp-server-magictools/fleet v0.2.0` (`go.mod:9,12` at `e994bdf`). Both have a newer
tag. Decision: the owner chose "duckduckgo pin raises" (raise this server to go-mcp-lib `v0.2.1` and fleet
`v0.3.0`, with a small record, build and tests).

### Facts checked 2026-12-24

* The proxy lists `github.com/maccavelli/go-mcp-lib` at `v0.1.0 v0.2.0 v0.2.1` and the fleet module at
  `v0.2.0 v0.3.0` (`go list -m -versions`); both `.info` endpoints answer HTTP 200.
* go-mcp-lib `v0.2.1` (CHANGELOG `[0.2.1] - 2026-12-23`): "No exported declaration of `v0.2.0` is added, removed
  or changed." It changes the protocol validation cache key (a speed change, error text unchanged) and fixes a
  dropped resource update after a subscription acknowledgement.
* fleet `v0.3.0` (`fleet/CHANGELOG.md` at the tag) adds the `fleet/hfsc/...` packages, the unstable
  `fleet/cssa/...` packages and internal packages; removes the package `fleet/recall`; moves its own
  go-mcp-lib requirement from `v0.1.0` to `v0.2.0`; and fixes comments only. `fleet/diagnostics`,
  `fleet/orchestrator` and `fleet/stdio` are not named as changed.
* This repository imports only `fleet/diagnostics`, `fleet/orchestrator` and `fleet/stdio`
  (`cmd/mcp-server-duckduckgo/serve.go:14-16`, `serve_test.go:8`, `internal/handler/search/format_contract_test.go:10`,
  `internal/handler/system/tools.go:5`, `tools_test.go:8`, `internal/util/mcp_helpers.go:3`,
  `internal/mcpserver/server.go:11`, `server_test.go:12`). No file imports `fleet/recall`, and no Go file calls a
  subscription or resource API (whole-tree search).
* `go get` of the two tags raised, through the new fleet requirements, `golang.org/x/sys v0.50.0` to `v0.51.0` and
  `golang.org/x/text v0.44.0` to `v0.45.0` (indirect). `go.mod` keeps `go 1.27.5` and gains no `toolchain` line.
* `cmd/mcp-server-duckduckgo/pins_test.go:18,20` pins `wantFleet` and `wantCore`, the owner's 0019 pins.

## Decision Drivers

* The owner chose the raise.
* Neither tag changes an API this server uses, and the one removed package has no importer here.
* The fleet and core pins should move together, so that fleet's own go-mcp-lib requirement and this server's agree.

## Considered Options

* Raise both pins now, as the owner chose, and move the two pin constants with them.
* Raise go-mcp-lib only; leave fleet at `v0.2.0`.
* Stay on `v0.2.0` / `v0.2.0`.

## Decision Outcome

Chosen option: "Raise both pins now", because the owner chose it, no API this server uses changes, and the only
removed package has no importer here. The pin test constants move to `v0.3.0` and `v0.2.1`; that is the pin
itself, not a loosened assertion.

### State table

| Row | Input or state | Status | Outcome and pinning test |
| :--- | :--- | :--- | :--- |
| P1 | go-mcp-lib `v0.2.1` validation cache (per-binding key, memo) | decided | No API or error-text change; behaviour pinned by the existing handler contract tests (`internal/handler/contract_test.go`) and the full suite |
| P2 | go-mcp-lib `v0.2.1` subscription acknowledgement fix | out of scope | This server registers no resources or subscriptions (no call found); nothing to inherit |
| P3 | fleet `v0.3.0` removes `fleet/recall` | decided | No importer here; `go build ./...` and `go vet ./...` pin it |
| P4 | fleet `v0.3.0` adds HFSC, CSSA and internal packages | out of scope | None is imported; HFSC use belongs to 0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md (proposed) |
| P5 | fleet `v0.3.0` requires go-mcp-lib `v0.2.0` | decided | Minimal version selection keeps `v0.2.1`; `TestModulePins` (`pins_test.go:127`) pins `wantCore` and `wantFleet` |
| P6 | Indirect and direct bumps (`x/sys`, `x/text`) | decided | `go mod tidy` leaves them tidy; `go mod tidy -diff` exits 0 |
| P7 | Go floor | decided | Stays `go 1.27.5`, no `toolchain` line; the pin test's Go-version rows still pass |
| P8 | `diagnostics`, `orchestrator`, `stdio` behaviour | decided | Not changed by `fleet/CHANGELOG.md`; pinned by `serve_test.go`, `tools_test.go`, `server_test.go` |

No row is open.

## Consequences

* Good, because the server follows the current go-mcp-lib and fleet tags and picks up the validation-cache speed
  gain.
* Neutral, because `go.sum` gains the fleet and go-mcp-lib hashes and two indirect modules move.
* Bad, because a later change to HFSC (0018) now starts from fleet `v0.3.0`; there is no cost today.

## Confirmation

The pair's PLAN lists the gates; the execution record there holds their exits.
