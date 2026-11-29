---
status: accepted
date: 2026-11-29
---
# Update the stale dependency pins to current compatible stable releases

## Context and Problem Statement

The owner asked which dependencies can move to current stable and to draft
the update. This is a new currency pass after
[0003-MADR-update-dependency-pins.md](0003-MADR-update-dependency-pins.md)
(accepted, implemented 2026-11-17) and the v1.4.0 release at `738b253`.
`govulncheck` reports no reachable vulnerabilities at HEAD, so this pass is
currency, not security.

### What the proxy lists (queried 2026-11-29)

`go list -m -u all` lists 24 modules with newer releases. Of the 14 direct
requirements, 13 are already at the newest stable release. The only direct
module behind is:

| Module | Pinned | Current stable |
|---|---|---|
| `golang.org/x/net` | v0.62.0 | v0.63.0 |

`go-sdk` publishes `v1.9.0-pre.1`; that is not stable and stays out.

### What actually compiles into the binary

`go list -deps ./...` resolves 49 modules. Cross-referencing the update
list against that build set separates real updates from graph noise:

| Module | Pinned | Newest | In build set | Verdict |
|---|---|---|---|---|
| `golang.org/x/net` | v0.62.0 | v0.63.0 | yes | move |
| `github.com/tidwall/gjson` | v1.20.4 | v1.20.7 | yes | move |
| `github.com/tidwall/pretty` | v1.3.0 | v1.3.1 | yes | move |
| `github.com/ysmood/got` | v0.41.0 | v0.43.0 | yes | move to v0.42.0, not v0.43.0 |
| `github.com/ysmood/fetchup` | v0.3.0 | v0.5.3 | yes | stay, see below |
| `golang.org/x/crypto` | v0.58.0 | v0.59.0 | no | moves only as x/net's requirement |
| `golang.org/x/tools` | v0.52.0 | v0.53.0 | no | graph-only |
| `github.com/ysmood/gop` | v0.2.0 | v0.4.2 | no | graph-only (rod test code) |
| `github.com/rogpeppe/go-internal` | v1.14.1 | v1.16.0 | no | graph-only (cast test code) |
| `go.yaml.in/yaml/v4` | v4.0.0-rc.2 | v4.0.0 | no | graph-only (mcplib requirement) |
| mongo-driver chain (snappy, compress, stats, scram, stringprep) | various | various | no | graph-only |
| `cloud.google.com/go/compute/metadata` | v0.3.0 | v0.10.0 | no | graph-only |
| buger/jsonparser, coder/websocket, testify, go-md2man, ordered-map, pixelmatch, tidwall/assert, tidwall/lotsa | various | various | no | graph-only |

`go mod why -m` confirms the graph-only rows: the main module does not
need those modules. `go.mongodb.org/mongo-driver` itself is in the build
set (playwright-go imports `deckarep/golang-set/v2`, which imports
`mongo-driver/bson`), but v1.17.10 is already the newest v1 release; v2
is a different module path and is not an update of this pin.

### Two upstream incompatibilities, verified against the module zips

* **got v0.43.0 removed `lib/lcs`.** The v0.43.0 zip contains no
  `lib/lcs` package; v0.42.0 still ships it with `NewWords` and
  `YadLCS(ctx, ys)`. `go-rod/rod@v0.116.2/page.go:19` imports
  `github.com/ysmood/got/lib/lcs` in non-test code and calls both at
  `:806-808`. rod v0.116.2 is the newest rod release. got therefore
  moves to v0.42.0, the newest release that still compiles against rod.
* **fetchup v0.5.3 changed `New`'s signature.** v0.5.3 declares
  `func New(us ...string)`; `rod@v0.116.2/lib/launcher/browser.go:138`
  calls `fetchup.New(dir, us...)`. The 0003 deviation of 2026-11-17
  pinned fetchup at v0.3.0 for exactly this reason; nothing upstream
  has changed since. fetchup stays at v0.3.0.

### Go floor

`go.mod` declares `go 1.26.11` with `toolchain go1.27.4`
([0007-MADR-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md](0007-MADR-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md)).
Every candidate's `.mod` declares `go 1.26.0` or lower (x/net v0.63.0
and x/crypto v0.59.0: `go 1.26.0`; got v0.42.0: `go 1.21`; gjson
v1.20.7: `go 1.23`; pretty v1.3.1: `go 1.16`). No candidate raises the
floor. The `go` and `toolchain` lines stay untouched.

## Decision Drivers

* Current stable release from the module proxy, queried 2026-11-29.
* Only modules in the build set are hand-pinned; graph-only modules are
  not a second pin list.
* Same import path; a pin moves only to a release whose exported API the
  dependent code still compiles against.
* No pre-release (`go-sdk v1.9.0-pre.1` stays out).
* The `go 1.26.11` floor and `toolchain go1.27.4` line stay.
* A module whose upgrade fails `go build ./...` returns to its previous
  pin; the tree is never left failing.

## Considered Options

* Targeted bump: move x/net, gjson, pretty, and got to the newest compatible stable releases, and let `go mod tidy` settle the rest
* Blanket `go get -u ./...` across every module with a newer release
* Leave the pins where they are

## Decision Outcome

Chosen option: "Targeted bump: move x/net, gjson, pretty, and got to the
newest compatible stable releases, and let `go mod tidy` settle the
rest", because it moves every build-set module that can move, keeps the
two upstream-incompatible pins (fetchup v0.3.0, got below v0.43.0) where
they compile, and does not churn 19 graph-only modules that contribute
no code to the binary.

The target pins:

| Module | From | To | Kind |
|---|---|---|---|
| `golang.org/x/net` | v0.62.0 | v0.63.0 | direct |
| `github.com/tidwall/gjson` | v1.20.4 | v1.20.7 | indirect |
| `github.com/tidwall/pretty` | v1.3.0 | v1.3.1 | indirect |
| `github.com/ysmood/got` | v0.41.0 | v0.42.0 | indirect |

`golang.org/x/crypto` v0.59.0 enters the module graph as x/net v0.63.0's
own requirement; it is not a hand-written pin and no package of it is
imported by this module.

## Consequences

* Good, because every build-set module with a compatible newer release
  moves, including the only stale direct requirement.
* Good, because the got and fetchup pins are decided against verified
  upstream source, not against the proxy's newest tag.
* Good, because graph-only modules stay untouched: no `go.sum` churn
  for code that never compiles into the binary.
* Neutral, because `go mod tidy` may still adjust graph-only versions
  to satisfy the moved modules' requirements; those adjustments are
  recorded, not hand-picked.
* Bad, because got stays one release behind its newest tag until rod
  stops importing `lib/lcs`, and fetchup stays at v0.3.0 until rod
  adapts to the new `New` signature.

### Confirmation

`go list -m` shows the four target versions and fetchup still at v0.3.0.
`go.mod` still says `go 1.26.11` and `toolchain go1.27.4`.
`go build ./...` exits 0. `make pre-add-check`, `make vuln`,
`make check-records`, and `make markdownlint` pass. The cross-GOOS
suites named in the PLAN exit 0.

## Pros and Cons of the Options

### Targeted bump

* Good, because it matches the build-set evidence and the owner's
  request for current stable.
* Good, because one build and one suite run check the whole set.
* Bad, because got cannot reach its newest tag while rod v0.116.2
  imports `lib/lcs`.

### Blanket `go get -u ./...`

* Good, because it is one command and moves everything the proxy lists.
* Bad, because it selects got v0.43.0 and fetchup v0.5.3, both of which
  break `go build ./...` against rod v0.116.2 (verified above), forcing
  a rollback of exactly the two pins this decision already names.
* Bad, because it rewrites `go.sum` entries for 19 graph-only modules
  that contribute no code.

### Leave the pins where they are

* Good, because the tree builds and govulncheck is clean.
* Bad, because x/net stays a release behind and the owner asked for
  current stable.

## State table

| Input or state | Ruling | Outcome / pin |
|---|---|---|
| x/net v0.63.0 selected | decided | direct pin moves; build + suites must pass (PLAN Phase 1) |
| gjson v1.20.7, pretty v1.3.1 selected | decided | indirect pins move; build + suites must pass (PLAN Phase 1) |
| got v0.43.0 selected by `-u` | decided | refused: `lib/lcs` removed, rod `page.go:19` imports it; pin v0.42.0 (PLAN Phase 1 build gate) |
| fetchup v0.5.3 selected by `-u` | decided | refused: `New(us ...string)` breaks rod `browser.go:138`; pin stays v0.3.0 (PLAN Phase 1 build gate) |
| x/crypto v0.59.0 | decided | enters graph as x/net's requirement only; no hand pin |
| Graph-only module with newer release | out of scope | no package in build set; `go mod tidy` settles, no hand pin |
| go-sdk v1.9.0-pre.1 | out of scope | pre-release; driver excludes pre-releases |
| mongo-driver v2 | out of scope | different module path, not an update of v1.17.10 |
| `go` / `toolchain` lines | out of scope | no candidate raises the floor; 0007 stands |
| A moved module fails `go build ./...` | decided | return it to its previous pin, record the deviation, rebuild (PLAN Phase 1 stop rule) |
| Commit, push, tag | out of scope | needs an explicit ask in the same turn (CLAUDE.md) |

## More Information

Version query: `go list -m -u all`, `go list -m -versions`, and
`go list -deps ./...` on 2026-11-29 at `738b253`. Upstream source
checks: module zips from `proxy.golang.org` for got v0.42.0/v0.43.0 and
fetchup v0.5.3; rod v0.116.2 call sites in the local module cache.

The 0003 fetchup deviation (2026-11-17) is confirmed still in force:
rod v0.116.2 remains the newest rod release and still calls
`fetchup.New(dir, us...)`.

Implementation plan:
[0014-PLAN-update-stale-dependency-pins.md](0014-PLAN-update-stale-dependency-pins.md).

## Amendment 2026-11-29 — approval and tidy-driven gop move

The owner accepted this MADR and approved the PLAN on 2026-11-29
("accept the madr, plan approved to proceed"). Execution confirmed the
four target pins and both refusals. `go mod tidy` additionally moved
`github.com/ysmood/gop` v0.2.0 → v0.3.0, selected by got v0.42.0's own
requirement; gop is graph-only (rod test code), so this is the neutral
consequence above, not a hand pin. The build-set table's gop row
(v0.2.0 pinned) describes the pre-execution state; the selected version
after tidy is v0.3.0.
