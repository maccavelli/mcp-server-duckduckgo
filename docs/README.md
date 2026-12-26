# Documentation

Records for this repository. The numbering sequence is repository-wide.

| Number | Kind | Title |
| :--- | :--- | :--- |
| [0001](decisions/0001-MADR-retarget-book-search-open-library.md) | MADR | Retarget book search from Anna's Archive to Open Library Search API |
| [0001](decisions/0001-PLAN-retarget-book-search-open-library.md) | PLAN | Implement Open Library book search |
| [0002](decisions/0002-MADR-pin-go-1.27.4.md) | MADR | Pin this module to Go 1.27.4 |
| [0002](decisions/0002-PLAN-pin-go-1.27.4.md) | PLAN | Implement the Go 1.27.4 pin and rebuild |
| [0003](decisions/0003-MADR-update-dependency-pins.md) | MADR | Update dependency pins to current stable releases |
| [0003](decisions/0003-PLAN-update-dependency-pins.md) | PLAN | Implement the dependency pin update |
| [0004](decisions/0004-MADR-move-playwright-to-maintained-module.md) | MADR | Move playwright-go onto the maintained module path |
| [0004](decisions/0004-PLAN-move-playwright-to-maintained-module.md) | PLAN | Implement the playwright module-path move |
| [0005](decisions/0005-MADR-pin-golangci-lint-v2.15.0.md) | MADR | Pin golangci-lint to v2.15.0 so CI can read Go 1.27.4 export data |
| [0005](decisions/0005-PLAN-pin-golangci-lint-v2.15.0.md) | PLAN | Implement the golangci-lint v2.15.0 pin |
| [0006](decisions/0006-MADR-scaffold-agent-workspace.md) | MADR | Install the fleet agent workspace |
| [0006](decisions/0006-PLAN-scaffold-agent-workspace.md) | PLAN | Implement the fleet agent workspace |
| [0007](decisions/0007-MADR-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md) | MADR | Declare `go 1.26.11` as the floor and `toolchain go1.27.4` as the build toolchain |
| [0007](decisions/0007-PLAN-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md) | PLAN | Implement `go 1.26.11` as the floor and `toolchain go1.27.4` (superseded) |
| [0008](decisions/0008-MADR-adopt-go-selfupdate-lib-v1.26.3.md) | MADR | Adopt go-selfupdate-lib v1.26.3 for the update command and the release workflow |
| [0008](decisions/0008-PLAN-adopt-go-selfupdate-lib-v1.26.3.md) | PLAN | Implement go-selfupdate-lib v1.26.3 for the update command and the release workflow |
| [0009](decisions/0009-MADR-reorganize-the-documentation-tree.md) | MADR | Reorganize the documentation into a short README and a guide library |
| [0009](decisions/0009-PLAN-reorganize-the-documentation-tree.md) | PLAN | Implement the short README and the guide library |
| [0010](decisions/0010-MADR-adopt-the-fleet-pre-add-wrapper.md) | MADR | Adopt the fleet pre-add wrapper: golangci-lint over staged packages |
| [0010](decisions/0010-PLAN-adopt-the-fleet-pre-add-wrapper.md) | PLAN | Implement the fleet pre-add wrapper |
| [0011](decisions/0011-MADR-close-the-buntdb-lock-before-tempdir-cleanup.md) | MADR | Close the BuntDB lock file before TempDir cleanup so windows tests pass |
| [0011](decisions/0011-PLAN-close-the-buntdb-lock-before-tempdir-cleanup.md) | PLAN | Close the BuntDB lock file before TempDir cleanup |
| [0012](decisions/0012-MADR-repair-duckduckgo-news-video-and-fetch.md) | MADR | Repair DuckDuckGo news queries, video URLs, and empty page fetches |
| [0012](decisions/0012-PLAN-repair-duckduckgo-news-video-and-fetch.md) | PLAN | Implement the DuckDuckGo news, video, and fetch repair |
| [0013](decisions/0013-MADR-harden-tool-schemas-and-repair-engine-defects.md) | MADR | Harden the search tool schemas and repair the challenge, cookie, and fetch defects |
| [0013](decisions/0013-PLAN-harden-tool-schemas-and-repair-engine-defects.md) | PLAN | Implement the tool-schema hardening and engine-defect repair |
| [0014](decisions/0014-MADR-update-stale-dependency-pins.md) | MADR | Update the stale dependency pins to current compatible stable releases |
| [0014](decisions/0014-PLAN-update-stale-dependency-pins.md) | PLAN | Implement the stale dependency pin update |
| [0015](decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md) | MADR | Make `format` authoritative with one representation per format and one result shape for every search tool (accepted) |
| [0015](decisions/0015-PLAN-make-format-authoritative-with-one-shared-result-shape.md) | PLAN | Implement the authoritative `format` and the shared result shape (implemented) |
| [0016](decisions/0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md) | MADR | Pin input validation on every search tool and report fetch and session outcomes in the result (accepted) |
| [0016](decisions/0016-PLAN-pin-input-validation-and-report-fetch-and-session-outcomes.md) | PLAN | Implement shared input validation and per-result fetch and session outcomes (implemented) |
| [0017](decisions/0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md) | MADR | Return full image records instead of Bing thumbnail URLs (proposed) |
| [0018](decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md) | MADR | Add `fetch_image` and emit HFSC only when orchestrated (proposed) |
| [0019](decisions/0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md) | MADR | Move the fleet import to magictools fleet v0.2.0 on Go 1.27.5, then adopt go-mcp-lib v0.2.0 to stop the ping restart loop (accepted 2026-12-19; re-amended 2026-12-20 for v0.2.x after go-mcp-lib withdrew v0.1.1) |
| [0019](decisions/0019-PLAN-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md) | PLAN | Implement the fleet move on Go 1.27.5, then go-mcp-lib v0.2.0 and the release (implemented 2026-12-21: `v1.5.0` released on go-mcp-lib `v0.2.0`; the post-release live count passed; ~~in progress: Phase 1 done, CI green; Phase 2 built; Phase 3 built, tag and push waiting~~) |
| [0020](decisions/0020-MADR-replace-google-news-with-bing-news-rss-and-generate-every-tool-schema.md) | MADR | Replace Google with a Bing News RSS fallback for news (GDELT rejected), and generate every tool's schema from schema files (accepted 2026-12-22) |
| [0021](decisions/0021-MADR-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md) | MADR | Raise go-mcp-lib to v0.2.1 and the magictools fleet module to v0.3.0 (accepted 2026-12-24) |
| [0021](decisions/0021-PLAN-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md) | PLAN | Implement the go-mcp-lib v0.2.1 and fleet v0.3.0 pin raise (in progress) |
| [0022](decisions/0022-MADR-make-lint-and-the-lock-test-work-on-windows.md) | MADR | Make the Makefile lint call and the lock path test work on Windows (accepted 2026-12-26) |
| [0022](decisions/0022-PLAN-make-lint-and-the-lock-test-work-on-windows.md) | PLAN | Implement the Windows lint path and lock test fixes (in progress) |
| [0026](decisions/0026-MADR-challenge-engine-l1-scope-and-browser-removal.md) | MADR | Remove the browser fallback and bound the challenge engine to pure-Go L1 (proposed) |
| [0026](decisions/0026-PLAN-challenge-engine-l1-scope-and-browser-removal.md) | PLAN | Remove the browser fallback and bound the challenge engine to pure-Go L1 (proposed; awaits MADR acceptance and owner approval) |
| [0027](decisions/0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md) | MADR | Replace the scraping engine with a schema-driven adaptive challenge-avoidance engine (proposed) |
| [0027](decisions/0027-PLAN-ground-up-adaptive-challenge-avoidance-engine.md) | PLAN | Implement the ground-up adaptive challenge-avoidance engine (proposed; depends on 0026) |
| [0023](reports/0023-REPORT-self-contained-provider-engine.md) | REPORT | Self-contained provider engine: drop the browser, honest access, rate limits as data, and providers that allow automated access (findings only) |
| [0024](reports/0024-REPORT-engagement-engine.md) | REPORT | Engagement engine: schema-driven, standards-aligned provider engine — goldens, limits as data, honest challenge detection (findings only) |
| [0025](reports/0025-REPORT-site-challenge-captcha-engine.md) | REPORT | Site challenge/CAPTCHA engine: O1–O8 rulings, L1 native design, official provider docs, Go projects, BuntDB catalog, status intelligence, R1–R11 assessment (findings only) |

## I want to…

| I want to… | Start here |
| :--- | :--- |
| install the binary | [Installing](guides/installing.md) |
| update an installed binary | [Updating](guides/updating.md) |
| connect a client | [Connecting a client](guides/connecting-a-client.md) |
| call a tool | [MCP tools](guides/mcp-tools.md) |
| set the cache and environment | [Configuration](guides/configuration.md) |
| build and test | [Developing](guides/developing.md) |
| cut a release | [Releasing](guides/releasing.md) |
| understand how this repository is put together | [architecture.md](architecture.md) |
| know why `search_books` uses Open Library | [0001-MADR](decisions/0001-MADR-retarget-book-search-open-library.md) |
| know why an earlier record pinned the module to Go 1.27.4 | [0002-MADR](decisions/0002-MADR-pin-go-1.27.4.md) |
| know which dependency pins were updated | [0003-MADR](decisions/0003-MADR-update-dependency-pins.md) |
| know why playwright-go uses the mxschmitt module | [0004-MADR](decisions/0004-MADR-move-playwright-to-maintained-module.md) |
| know why the browser fallback was removed and where the engine boundary sits | [0026-MADR](decisions/0026-MADR-challenge-engine-l1-scope-and-browser-removal.md) |
| know how the ground-up schema-driven challenge-avoidance engine is designed | [0027-MADR](decisions/0027-MADR-ground-up-adaptive-challenge-avoidance-engine.md) |
| know why CI installs golangci-lint v2.15.0 | [0005-MADR](decisions/0005-MADR-pin-golangci-lint-v2.15.0.md) |
| know why the agent workspace is in this repository | [0006-MADR](decisions/0006-MADR-scaffold-agent-workspace.md) |
| know which record sets the current Go floor and why the earlier 1.26.11 floor changed | [0019-MADR](decisions/0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md), with [0015-MADR](decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md) and [0007-MADR](decisions/0007-MADR-move-toolchain-to-go-1-27-4-and-floor-to-1-26-11.md) as history |
| know why `update` and releases use go-selfupdate-lib v1.26.3 | [0008-MADR](decisions/0008-MADR-adopt-go-selfupdate-lib-v1.26.3.md) |
| know why the root README is short and the procedures live in guides | [0009-MADR](decisions/0009-MADR-reorganize-the-documentation-tree.md) |
| know why the tool schemas and cookie jar are being hardened | [0013-MADR](decisions/0013-MADR-harden-tool-schemas-and-repair-engine-defects.md) |
| know which pins moved after v1.4.0 and why got and fetchup stay behind | [0014-MADR](decisions/0014-MADR-update-stale-dependency-pins.md) |
| know what each `format` sends | [0015-MADR](decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md) |
| know how fetch failures and `session_id` are reported | [0016-MADR](decisions/0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md) |
| know why image search sometimes returns only a Bing thumbnail | [0017-MADR](decisions/0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md) |
| know how `fetch_image` emits HFSC | [0018-MADR](decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md) |
| read `fetch_status`, the fetch count, and `session_id` on a result | [MCP tools](guides/mcp-tools.md) |
