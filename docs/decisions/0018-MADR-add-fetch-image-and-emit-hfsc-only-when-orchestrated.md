---
status: proposed
date: 2026-12-10
consulted: "this repository at 335ef55; mcp-server-magictools at 33472f9; go-mcp-lib v0.1.0 mcp/session.go and protocol/owned.go; mcplib hfsc/dispatch.go as read 2026-12-10"
informed: "callers of fetch_image, and mcp-server-magictools as the HFSC broker"
---

# Add `fetch_image` and emit HFSC only when orchestrated

## Context and Problem Statement

[0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md](0017-MADR-return-full-image-records-instead-of-bing-thumbnails.md)
decides that `search_images` stores a thumbnail summary and that a separate
tool, `fetch_image`, fetches the file. Orchestrator delivery and the channel
refactor are magictools
`0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md` in that
repository. This record is the duckduckgo side: the tool contract, what it
must not reuse, and how it emits the wire the broker already parses.

The server does not emit that wire today. `go-mcp-lib` v0.1.0, the module in
`go.mod`, does not expose a logging notify on `ServerSession`. It must not
gain one. That library's accepted
[0016](https://github.com/maccavelli/go-mcp-lib/blob/d3e08cc/docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md)
rows FA13 and FA14 forbid new `notifications/message` support. Amendment
2026-12-10: the orchestrator path in this record does not wait on that
method. Delivery is a resource link, tracked as
[go-mcp-lib#1](https://github.com/maccavelli/go-mcp-lib/issues/1).

### What this repository does now

`fetch_url` calls `FetchContent` and returns extracted text
(`internal/handler/search/tools.go:190-221`). `FetchContent` validates the
URL, uses a 15 second timeout, and sends `Accept: text/html`
(`internal/engine/fetch.go:81-97`). It then reads at most `MaxBodyBytes`
(`internal/engine/fetch.go:178`, `internal/config/config.go:18`).
`MaxBodyBytes` is `10 * 1024 * 1024`, 10,485,760 bytes. A full image over
10 MiB, which is the size at which the broker's backplane is the optimizer,
cannot pass through that reader. `FetchContent` also strips the body down to
article text. `fetch_image` must not call it.

`ValidateFetchURL` accepts only `http` and `https` with a host
(`internal/util/schema.go:69-80`). `fetch_url` already uses it.

A search of this repository finds no `HFSC_STREAM` emitter. The environment
name `MCP_ORCHESTRATOR_OWNED` appears in a format test
(`internal/handler/search/format_contract_test.go:139`) and is not read by a
fetch handler.

### What the broker already requires

magictools `interceptTier2HFSC` runs only when the tool result `Meta` contains
`hfsc_stream` true and a non-empty session id
(`mcp-server-magictools/internal/handler/proxy_handlers.go:666-684`). The
bytes arrive as logging notifications `HFSC_STREAM|v2|<id>|<index>|<base64>`
and `HFSC_FINALIZE|v2|<id>|<count>|<sha256>`, parsed in
`internal/hfsc/registry.go:211-234` and taken in
`internal/client/lifecycle.go:292-304`. The sender in `mcplib/hfsc/dispatch.go`
uses `session.Log`. Chunks are 3,000 decoded bytes (`dispatch.go:37-39`).
The receiver concatenates whatever it decodes. It does not check a chunk
length. A larger chunk is compatible with the parser as long as the finalize
count matches the number of chunks written.

`go-mcp-lib` `mcp/session.go` exposes `NotifyProgress` (`:30-46`) and `Elicit`
(`:68`). A search of that package found no `Log` method and no sender for
`notifications/message`. The protocol type exists
(`protocol/owned.go:2758-2782`). The session wrapper does not send it. The
comment on `ServerSession` says the SDK session stays inside (`session.go:13-15`).
This repository must not reach through that wrapper to call the SDK `Log`.

The proxy text cap is 24,000 bytes
(`mcp-server-magictools/internal/config/constants.go:12`). The probed file in
0017 was 138,217 bytes. A 10 MiB file is 10,485,760 bytes and 13,981,016
base64 characters. Neither fits in the tool result. `ImageContent` in
`go-mcp-lib` is `type`, `data`, and `mimeType` (`protocol/owned.go:1728-1735`).
That is the standalone result. It is the wrong orchestrator result.

## Decision Drivers

* `fetch_image` fetches the file URL from a search hit. It does not extract text and it does not fetch the thumbnail.
* Orchestrator mode emits the v2 wire the broker already parses, and does not put the file in the tool result.
* Standalone mode returns `ImageContent` to the calling harness. No broker, no `file://`.
* The body is streamed. `MaxBodyBytes` and the 15 second `FetchContent` timeout do not apply.
* The SDK session stays inside `go-mcp-lib`. This repository does not import `mcplib/hfsc`.
* 0017's thumbnail summary and Bing parser rows are unchanged.

## Considered Options

* A new tool that streams the body into the existing v2 wire when orchestrated, and returns `ImageContent` otherwise
* Reuse `FetchContent` and `fetch_url`
* Import `mcplib/hfsc` and call the SDK session directly

## Decision Outcome

Chosen option: "A new tool that streams the body into the existing v2 wire when orchestrated, and returns `ImageContent` otherwise", because the broker already understands that wire and `FetchContent` would truncate the file this tool exists to deliver. This record is proposed. Amendment 2026-12-10: the v2 wire is not the library path. go-mcp-lib FA13 and FA14 forbid it. Orchestrator delivery through this library is a resource link and bounded blob reads, not `session.Log`. Row F10 records that.

`fetch_image` takes `url`, required, validated by `ValidateFetchURL`. Other
schemes and a missing host are tool errors. It uses the hardened client
(`newRequest`, the same cookie jar and UA rotation as `FetchContent`) and
`Accept: image/*,*/*;q=0.8`. It does not send `Accept: text/html`. A non-image
`Content-Type`, including a missing type, is a tool error and starts no
stream. `image/svg+xml` is `image/*`. Whether to reject it is open.

The response body is an `io.Reader` passed to the emitter. It is not read
with `io.ReadAll` and it is not limited by `MaxBodyBytes`. If
`Content-Length` is present and greater than the broker cap, the tool returns
an error before the first byte is emitted. That cap's number is open in the
magictools record. This tool does not invent one and does not substitute
10 MiB.

When `MCP_ORCHESTRATOR_OWNED` is `true`, the handler emits the v2 wire and
returns a tool result whose `Meta` is `hfsc_stream` true, the stream id, and
a filename. The filename is `filepath.Base` of the URL path, with separators
removed. If that base has no extension, the extension comes from the
`Content-Type` subtype (`image/jpeg` gives `.jpg` only when the subtype is
`jpeg`; `image/webp` gives `.webp`). The tool result content is a short text
line naming the stream id. It has no `data` field and no base64 of the file.
The session result the harness sees is whatever magictools 0035 substitutes.
This repository does not build the `ResourceLink`.

The emitter writes chunks of 262,144 decoded bytes (256 KiB). A 10 MiB file
is 40 chunks, not 3,496. The receiver does not require 3,000. `HFSC_FINALIZE`
carries the chunk count and the SHA-256 of the decoded bytes. The context
for an orchestrated fetch is the call context with a deadline of 6 minutes,
matching magictools `Tier2Timeout`. It is not 15 seconds and it is not the
sender's 10 minute `streamTimeout`.

When `MCP_ORCHESTRATOR_OWNED` is unset or not `true`, the handler reads the
body and returns `ImageContent`. It still does not use `MaxBodyBytes` as a
silent cap. A standalone read that exceeds the open broker cap is a tool
error, the same cap, once that cap is ruled. Until it is ruled, standalone
returns the body it read and does not switch to HFSC. There is no broker to
switch to.

The emitter is a method on `go-mcp-lib` `ServerSession` that sends
`notifications/message` with the v2 line as the data string. This repository
does not add that method. It does not import `mcplib/hfsc`. It does not type
`StreamHeavyPayload`. `WithAutoIntercept` marshals the whole value before
streaming (`mcplib/hfsc/dispatch.go:227-232`). This tool must not use it.

0016 rows V17 and V18 (`session_id` on media tools) are untouched.
`fetch_image` accepts `session_id` through `UniversalBaseInput` the same way
`fetch_url` does: logged, not a field of the image result.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| F1 | `url` scheme is not `http` or `https`, or the host is empty | decided — tool error from `ValidateFetchURL` | `TestFetchImageRejectsScheme` | skip `ValidateFetchURL` |
| F2 | `Content-Type` missing or not `image/*` | decided — tool error, no stream, body closed | `TestFetchImageRejectsNonImage` | stream the body |
| F3 | `image/svg+xml` | open — it matches `image/*`. No harness SVG rule was found | — | — |
| F4 | Orchestrated success | decided — `Meta.hfsc_stream` true, stream id, filename; no file bytes in the result; body streamed, not `ReadAll` | `TestFetchImageEmitsHFSCWire` | buffer the body; call `FetchContent` |
| F5 | Chunk size on that stream | decided — 262,144 decoded bytes; finalize count matches | `TestFetchImageChunkSize` | emit 3,000-byte chunks |
| F6 | Orchestrated deadline | decided — 6 minutes, not 15 seconds and not 10 minutes | `TestFetchImageOrchestratorDeadline` | use `FetchContent`'s 15 second timeout |
| F7 | `Content-Length` above the broker cap | decided — tool error before the first emitted byte. The number is magictools H17 and is open | `TestFetchImageRejectsOverCap` | start the stream |
| F8 | `MCP_ORCHESTRATOR_OWNED` unset or not `true` | decided — `ImageContent` with `mimeType` and base64 `data`. No HFSC, no `file://` | `TestFetchImageStandaloneImageContent` | tool error, or text of the body |
| F9 | Implementation calls `session.Log` or imports `mcplib/hfsc` | decided — forbidden. The SDK session stays inside go-mcp-lib | `TestFetchImageDoesNotImportMcplibHFSC` | import `mcplib/hfsc` |
| F10 | `go-mcp-lib` `ServerSession` logging sender | decided 2026-12-10 — do not add one, and do not wait on one. FA13 and FA14 in that library forbid it. Orchestrator delivery is a resource link served as a blob, per [go-mcp-lib#1](https://github.com/maccavelli/go-mcp-lib/issues/1). Emitting `HFSC_STREAM` from this repository is withdrawn | `TestFetchImageDoesNotEmitLogging` | add `ServerSession.Log` |
| F11 | `search_images` thumbnail summary and Bing parser | out of scope — 0017 | — | — |
| F12 | Resource link, digest reuse, write directory | out of scope — magictools 0035. This tool emits bytes and meta only | — | — |

### Confirmation

F4 fails on `335ef55` because the tool does not exist. F9 is a static check.
F10 stays open, and this record stays `proposed` while it is open. F6 cannot
be implemented against `FetchContent`'s 15 second context.

## Consequences

* Good, because a 138,217-byte file is not forced through a 10 MiB text extractor or a 24,000-byte tool result.
* Good, because 256 KiB chunks turn a 10 MiB image into 40 notifications instead of 3,496, and the current parser accepts that.
* Bad, because the orchestrator path is blocked on a go-mcp-lib method this repository does not own.
* Bad, because standalone over 10 MiB still puts 13,981,016 base64 characters into the harness transcript. There is no broker to take them.

## Pros and Cons of the Options

### A new tool that streams the body into the existing v2 wire when orchestrated, and returns `ImageContent` otherwise

* Good, because magictools already parses that wire.
* Good, because `ValidateFetchURL` is already the scheme gate.
* Bad, because the sender API is missing at go-mcp-lib v0.1.0.

### Reuse `FetchContent` and `fetch_url`

* Good, because the HTTP client, retries, and scheme check already exist.
* Bad, because the timeout is 15 seconds, the read cap is 10 MiB, the `Accept` header asks for HTML, and the result is extracted text.

### Import `mcplib/hfsc` and call the SDK session directly

* Good, because `StreamHeavyPayload` already emits the wire.
* Bad, because `ServerSession` hides the SDK session, and `WithAutoIntercept` materializes the payload this tool must stream.

## More Information

0017 remains the record for the thumbnail summary and for the existence of
`fetch_image`. Where 0017 describes `file://` or a standalone tool error, the
later owner direction is magictools 0035 and rows F4 and F8 here.

The broker cap number is not chosen in this repository. F7 waits on it. A
PLAN is not part of this draft.
