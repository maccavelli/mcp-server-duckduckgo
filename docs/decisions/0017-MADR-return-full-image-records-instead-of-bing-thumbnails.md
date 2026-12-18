---
status: proposed
date: 2026-12-10
consulted: "this repository at 335ef55; live ddg-search binary v1.4.0-14-g4d5e189; Bing Images HTML and content-type probes on 2026-12-10"
informed: "callers of search_images, including through the magictools gateway"
---

# Return full image records instead of Bing thumbnail URLs

## Context and Problem Statement

`search_images` is documented as returning titles, page URLs, image URLs, and
thumbnails from DuckDuckGo, Google Images, and Bing Images. Two live shapes
came back from the same tool in one session. One is a full image record. The
other is a Bing or Edge thumbnail with an empty page URL. The shared result
type has no place for a file type, a description, dimensions, or image bytes,
so a later vision client cannot render from the schema as it stands.

This record does not replace
[0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](0015-MADR-make-format-authoritative-with-one-shared-result-shape.md).
`url` stays the page, `media_url` stays the image file, and `thumbnail_url`
stays the preview. The defect is that the Bing HTML parser, and the race that
accepts its hits, put the preview in `media_url` and leave the rest empty.
[0001-MADR-retarget-book-search-open-library.md](0001-MADR-retarget-book-search-open-library.md)
already stores a cover URL and does not GET the bytes during search. That
constraint applies here.

The live binary that answered the 2026-12-10 calls logged
`version` `1.4.0-14-g4d5e189`. `git diff --stat 4d5e189..335ef55` is empty for
`internal/engine/image.go`, `internal/engine/bing.go`, `internal/engine/google.go`,
`internal/handler/media/tools.go`, and `internal/models/models.go`. The source
cited below is HEAD `335ef55`. A `get_internal_logs` call after the successful
searches returned only the spawn line
`2026-12-10T06:05:11-06:00` and no provider line, so which provider won is
inferred from the result shape, not from a log.

### What the tool returned

Earlier in this session, two `search_images` calls for `red fox` with
`max_results` 2 and `format` json returned the same payload. `endpoint` was
`DuckDuckGo`. Each hit had `title` `Image result`, `url` `""`, `source`
`Bing Images`, and `media_url` on `th.bing.com`. `thumbnail_url` and
`description` were absent. The first URL was
`https://th.bing.com/th/id/OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7?w=246&h=197&c=7&r=0&o=7&pid=1.7&rm=3`.
The second was a 65×65 `pid=InlineBlock` URL on the same host. Those calls
were identical to each other. This session did not prove whether that was a
gateway cache or two identical upstream responses.

Three later calls, `max_results` 3, `format` json, returned the other shape.
Every hit had a real title, a page `url`, `source` `Bing`, a publisher
`media_url`, and a `thumbnail_url` on `tse*.mm.bing.net`. For `red fox` the
first hit was title `8 Surprising Facts About the Red Fox`, page
`https://www.treehugger.com/surprising-facts-about-the-red-fox-4864544`,
`media_url` the treehugger `.jpg`, and thumbnail
`https://tse3.mm.bing.net/th/id/OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7?pid=Api`.
That is the same `OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7` id as the earlier
`th.bing.com` hit. `hubble space telescope repair` and
`quartz crystal oscillator` returned the same kind of record. None of those
hits carried a description, a file type, dimensions, or bytes.

### What the engines do

`ImageSearch` starts DuckDuckGo `i.js`, Google `tbm=isch`, and Bing HTML
together, staggered by 500 ms (`internal/engine/runner.go:16`,
`internal/engine/image.go:17-23`). Dedup is by `ImageURL`
(`internal/engine/image.go:25-27`). `runProviders` returns as soon as
`max_results` deduped hits exist (`internal/engine/runner.go:136-138`). A fast
thumbnail page can therefore finish the call before `i.js` arrives.

`ddgImageSearch` copies `title`, page `url`, `image`, `thumbnail`, and
`source` (`internal/engine/image.go:60-85`). The handler copies `ImageURL` to
`media_url` and `Thumbnail` to `thumbnail_url`
(`internal/handler/media/tools.go:83-88`). That is the second live shape.
`source` `Bing` is the `i.js` payload's own string, not `Bing Images`.

`BingImageSearch` does not read that record. It takes `src` or `data-src` from
`img.mimg, div.imgpt img`, sets `Title` to `Image result`, stores that URL as
`ImageURL`, and sets `Source` to `Bing Images` (`internal/engine/bing.go:51-69`,
`internal/engine/http_helpers.go:13`). It sets no page URL and no thumbnail.
`TestImageSearch/fallback_bing` treats
`<img class="mimg" src="http://img2.jpg">` as a successful fallback
(`internal/engine/image_test.go:33-55`). The handler then publishes that
thumbnail as `media_url`. Markdown renders `media_url` as the image
(`internal/models/models.go:87-89`). `endpoint` is the literal `DuckDuckGo` on
every media response (`internal/handler/media/tools.go:96`).

`parseGoogleImageResults` is the same class of parser: any `img` that is not a
gif data URI or a favicon becomes `Image result` with that `src` as `ImageURL`
(`internal/engine/google.go:79-106`).

The output schema is the shared `SearchResult`. `ImageURL` and `Thumbnail` are
`json:"-"` (`internal/models/models.go:57-62`). `additionalProperties` is
false, so a file type or a byte field cannot appear until the struct and the
inferred schema grow.

### Probes on 2026-12-10

A GET of `https://www.bing.com/images/search?q=red+fox` returned 200,
`text/html; charset=utf-8`, 292,642 bytes. The body had 35 `img.mimg` tags,
73 `iusc` mentions, 35 parseable `m` attributes, 105 `th.bing.com` strings,
and 35 `tse*.mm.bing.net` strings. Each parsed `m` object had keys `cid`,
`cturl`, `desc`, `md5`, `mid`, `murl`, `purl`, `shkey`, `sid`, `t`, and
`turl`. No key was a width, a height, or a mime type. On all 35 objects
`desc` equalled `t`. `desc` is not an independent caption on this query.
`murl` extensions were `jpg` 32, `jpeg` 1, `webp` 1, `ashx` 1.

The first `img.mimg` for this page was
`https://tse3.mm.bing.net/th/id/OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7?w=229&h=183&c=7&r=0&o=7&pid=1.7&rm=3`
with `alt` `Image result for red fox` and display `width` 229, `height` 183.
The sibling `m` object for that id had `t` and `desc` `8 Surprising Facts
About the Red Fox`, `purl` the treehugger article, `murl` the treehugger file,
and `turl` `https://ts1.mm.bing.net/th?id=OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7&pid=15.1`.
The HTML scraper keeps the `mimg` URL. The metadata it ignores is the record
the later tool call returned.

Content types, same day, for URLs taken from those bodies:

* `https://cdn.britannica.com/95/206395-050-02B81B30.jpg`, a live `media_url`,
  responded `206` with `Content-Type: image/jpeg` and
  `Content-Range: bytes 0-0/138217`.
* `https://tse1.mm.bing.net/th/id/OIP.Sa1SWVNw9er4AeUTJPF3kAHaEv?pid=Api`, a
  live `thumbnail_url`, responded `200` `image/jpeg`, `Content-Length` 17468.
* The `mimg` URL above responded `200` `image/webp`, `Content-Length` 7970.

The resized thumbnail URL does not end in `.webp`. A file type taken from the
URL path is wrong for that host. No search payload in this session carried a
mime type. Bytes were not in any search payload. The britannica file is
138,217 bytes before it is base64-encoded.

A direct GET of `https://duckduckgo.com/i.js` from this host, after a VQD
read from `https://duckduckgo.com/?q=red+fox`, returned HTTP 202 and a JSON
object whose keys were `challenge` and `response_type`. This probe did not
obtain a successful `i.js` body, so it does not list extra `i.js` fields. The
successful tool calls remain the evidence that the server can still return
the five fields `ddgImageSearch` copies.

A GET of `https://www.google.com/search?q=red+fox&tbm=isch&gbv=1` returned
200, 2,537 bytes, title `red fox - Google Search`, and zero `img` tags. It
was not matched as a challenge page. One basic-HTML probe does not say what
a scripted Google Images page contains. It does say the current selector
would have parsed nothing from that response.

## Decision Drivers

* A hit that has only a thumbnail URL is not an image result. `media_url` is
  the file. `thumbnail_url` is the preview. The two must not be the same slot.
* The schema has to name file type, description, dimensions, and bytes before
  a vision client can render, including fields no provider fills yet.
* Image bytes in the result are a summary in the metadata, not the file.
  The probed file was 138,217 bytes. The probed thumbnails were 17,468 and
  7,970 bytes.
* 0015's one shared `SearchResult` stays. Image properties are optional and
  absent on web, news, books, and video.
* A thumbnail-only success must not fill `max_results` and discard a later
  full record.
* No file type is inferred from a URL path.
* The full image is a separate tool. It does not ride `search_images`, and it does not ride a normal proxied tool result. The magictools proxy text cap is 24,000 bytes (`internal/config/constants.go` in mcp-server-magictools). The probed file was 138,217 bytes.

## Considered Options

* Parse the Bing image record, reject thumbnail-only hits, and add an optional `image` object whose bytes are a thumbnail summary, with `fetch_image` delivering the file through the running HFSC intercept
* Flatten the new properties onto `SearchResult` and fetch the full file on every `search_images` call
* Document the thumbnail fallback and leave the parsers unchanged

## Decision Outcome

Chosen option: "Parse the Bing image record, reject thumbnail-only hits, and add an optional `image` object whose bytes are a thumbnail summary, with `fetch_image` delivering the file through the running HFSC intercept", because the live Bing page already carries the page, the file, and the thumbnail in `m`, and because the owner ruled that search metadata holds a summary while a separate tool fetches the file. This record is proposed. The owner has not accepted the parser rows. The byte ruling and `fetch_image` are decided. The other rows stay open.

Amendment 2026-12-10, owner: "image bytes should be fetched as a summary in the metadata, not the full image itself." The first draft of this record reserved `image.data` and did not fetch. That half is withdrawn. [0001-MADR-retarget-book-search-open-library.md](0001-MADR-retarget-book-search-open-library.md) still does not GET cover bytes during book search. This ruling is `search_images` only.

Amendment 2026-12-10, owner: a new tool, `fetch_image`, fetches the full image. It may use the magictools HFSC channel to pass that file through to the agent session. `search_images` still does not GET the file. The channel this names is the one running in magictools today, not the proposed private backplane in mcplib [0019-MADR-modernize-hfsc-backplane-transfers.md](https://github.com/maccavelli/mcplib/blob/main/docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md). That proposal, `docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md` in the mcplib repository, keeps transfer bytes out of the model session and is not what this tool calls.

`BingImageSearch` reads the `m` JSON on the image result (`t`, `purl`,
`murl`, `turl`, `desc`) and does not store `img.mimg` `src` as the image.
`source` for that parser stays `Bing Images`, so a caller can tell it from an
`i.js` hit whose `source` is the payload string `Bing`. A hit with no page
URL, or whose only URL is a thumbnail, is dropped. Google's `img` `src`
scrape drops the same way. `runProviders` does not count a dropped hit toward
`max_results`.

`ddgImageSearch` keeps its current mapping. `media_url` is the full file.
`thumbnail_url` is the preview. When both are present they differ.
`description` is set from Bing `desc` only when that string is non-empty and
not equal to the title. On the 2026-12-10 `red fox` page that leaves
`description` absent. Dimensions are set only from a provider field. The `m`
object has none, and the `img` `width` and `height` are the thumbnail's
display size, so they are not copied. `mime_type` and `file_type` are not
parsed from the URL path.

Each image hit gains an optional `image` object, omitted for every other
search type:

```json
{
  "title": "8 Surprising Facts About the Red Fox",
  "url": "https://www.treehugger.com/surprising-facts-about-the-red-fox-4864544",
  "source": "Bing",
  "media_url": "https://www.treehugger.com/thmb/KVcD4MzIz4oFu36kc84wS5iDKCI=/2664x2131/filters:no_upscale():max_bytes(150000):strip_icc()/red-fox-in-algonquin-673505406-3680d9bae149459cb6777e1b40ca4b40.jpg",
  "thumbnail_url": "https://tse3.mm.bing.net/th/id/OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7?pid=Api",
  "image": {
    "url": "https://www.treehugger.com/thmb/KVcD4MzIz4oFu36kc84wS5iDKCI=/2664x2131/filters:no_upscale():max_bytes(150000):strip_icc()/red-fox-in-algonquin-673505406-3680d9bae149459cb6777e1b40ca4b40.jpg",
    "thumbnail_url": "https://tse3.mm.bing.net/th/id/OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7?pid=Api"
  }
}
```

`image.url` equals `media_url`. `image.thumbnail_url` equals `thumbnail_url`.
The object also has `mime_type`, `file_type`, `width`, `height`,
`thumbnail_width`, `thumbnail_height`, `byte_size`, `data`, and
`data_encoding`. Width and height stay omitted until a provider field exists.
The search does not emit JSON `null`.

`search_images` GETs `thumbnail_url` and no other image URL. That response is
the summary. `image.data` is the base64 of its body. `image.data_encoding` is
`base64`. `image.byte_size` is that body length, not the file length.
`image.mime_type` is the response `Content-Type`. `image.file_type` is that
type's subtype (`image/jpeg` gives `jpeg`, `image/webp` gives `webp`). The
probed summary responses were `image/jpeg` at 17,468 bytes and `image/webp`
at 7,970 bytes. `media_url` is not fetched. A missing `thumbnail_url`, a
failed GET, or a response that is not an image omits `data`, `mime_type`,
`file_type`, and `byte_size`, and does not fall back to the file. This record
does not print a sample of `data`. Markdown embeds `thumbnail_url` when it is
present and links `media_url` as the file. `endpoint` stays the tool label.
It is not the upstream that won.

[0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md](0016-MADR-pin-input-validation-and-report-fetch-and-session-outcomes.md)
rows V17 and V18 (`session_id` on the media tools) are untouched.

### `fetch_image`

`fetch_image` is a sibling of `fetch_url`. `fetch_url` GETs a page and returns extracted text (`internal/handler/search/tools.go:190-221`). `fetch_image` GETs the image file URL, the `media_url` from a search hit, and does not extract text. The scheme check is the same: `http` and `https` only. A non-image `Content-Type` is a tool error. The response body is not a field of the tool result.

Under magictools, delivery is the running Tier-2 intercept, not an inline image block.

* The sub-server returns a tool result whose `Meta` has `hfsc_stream` true, plus a session id and a filename (`mcp-server-magictools/internal/handler/proxy_handlers.go:662-693`). It then emits `notifications/message` frames `HFSC_STREAM|v2|<id>|<index>|<base64>` and `HFSC_FINALIZE|v2|<id>|<count>|<sha256>`. Chunks are 3,000 decoded bytes (`mcplib/hfsc/dispatch.go:37-39`, `178`).
* The orchestrator already intercepts those frames (`internal/client/lifecycle.go:292-304`, `783-807`), writes the decoded bytes under its artifact directory, and waits up to `Tier2Timeout` (6 minutes).
* The result the agent session receives is text plus a `file://` path, and `Meta` `hfsc_delivered`, `artifact_path`, `filename`, and `server` (`proxy_handlers.go:721-741`). It is not an MCP image content block, and it is not the file bytes.

`mcp-server-duckduckgo` does not import an HFSC sender. Its module is `go-mcp-lib` v0.1.0. The log-notification types exist in that module. Nothing in this repository emits `HFSC_STREAM` today. The tool has to grow that emission. The magictools receiver does not need a new protocol for this ruling.

The paragraphs above describe the intercept as it ran on 2026-12-10. They are not the target. Amendment 2026-12-10, owner: orchestrator delivery is the resource link in magictools `0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md`, not `file://`. Standalone delivery is `ImageContent` to the calling harness, not a tool error. The standalone text dump in `StreamHeavyPayload` (`mcplib/hfsc/dispatch.go:99-116`) remains the wrong result for an image.

The running HFSC registry has no size cap in `internal/hfsc`. The 50,000,000-byte cap in the proposed mcplib 0019 record is not this channel. A cap for `fetch_image` is not ruled.

An image content block in the agent session is not what this channel returns. That remains open.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| I1 | Bing HTML has `a` `m` JSON and an `img.mimg` thumbnail for the same id | open — recommended: title from `t`, `url` from `purl`, `ImageURL` from `murl`, `Thumbnail` from `turl`, `source` `Bing Images`; the `mimg` URL is not `media_url` | `TestBingImageSearchReadsMetadata` | keep the `img.mimg` selector as the image URL |
| I2 | Bing HTML has `img.mimg` and no parseable `m` | open — recommended: the hit is dropped | `TestBingThumbnailOnlyDropped` | accept `Image result` with only `src` |
| I3 | Google HTML has only `img` `src` and no page URL | open — recommended: the hit is dropped | `TestGoogleImageSrcOnlyDropped` | keep `parseGoogleImageResults` as it is |
| I4 | `i.js` returns title, page, image, and thumbnail | open — recommended: unchanged mapping; `media_url` is the image; `thumbnail_url` is the preview; they differ | `TestDDGImageFieldsMapped` | copy the thumbnail into `media_url` |
| I5 | Bing `desc` equals `t`, or `desc` is empty | open — recommended: `description` omitted | `TestDescriptionOmittedWhenEqualTitle` | copy `desc` always |
| I6 | Bing `desc` is non-empty and differs from `t` | open — recommended: `description` is `desc` | `TestDescriptionCopiedWhenDistinct` | drop `desc` |
| I7 | A provider payload has no width or height field | open — recommended: `width`, `height`, `thumbnail_width`, and `thumbnail_height` omitted; display `width` and `height` on `img` are not copied; the URL path is not parsed. Summary `mime_type` is I15, not this row | `TestImageMetricsAbsentWithoutProviderField` | parse `2664x2131` out of a CDN path, or copy the `img` display size |
| I8 | `search_images` success with a `thumbnail_url` | decided 2026-12-10 — same as I15. The first draft of this row said omit `data` | `TestImageSummaryFetchedNotFullFile` | GET `media_url`, or leave `data` empty |
| I9 | `search_web`, `search_news`, `search_books`, or `search_videos` success | open — recommended: no `image` field | `TestImageObjectOmittedOnOtherTools` | emit an empty `image` object |
| I10 | Merged results reach `max_results` while a later provider is in flight | open — recommended: only hits with a page URL and a file URL that differs from the thumbnail count; a dropped thumbnail does not end the race | `TestThumbnailHitDoesNotFillQuota` | count `img.mimg` toward `max_results` |
| I11 | Markdown rendering of an image hit that has both URLs | open — recommended: the embedded image is `thumbnail_url`; the file link is `media_url` | `TestMarkdownEmbedsThumbnail` | embed `media_url` |
| I12 | `endpoint` on a Bing-only image response | open — recommended: unchanged literal `DuckDuckGo`; per-hit `source` carries the provider | `TestImageEndpointUnchanged` | set `endpoint` from the winning provider |
| I13 | `session_id` on `search_images` | out of scope — 0016 V17 and V18 | — | — |
| I14 | `i.js` returns a challenge, or Google returns a page with no `img` | out of scope — those providers already fail or return nothing; this record makes the Bing fallback non-lossy instead of solving the challenge | — | — |
| I15 | Image bytes in a `search_images` result | decided 2026-12-10, decision-maker: owner — "image bytes should be fetched as a summary in the metadata, not the full image itself." GET `thumbnail_url` only. `image.data` is the base64 of that body, `data_encoding` is `base64`, `byte_size` is that length, `mime_type` is the response `Content-Type`, `file_type` is its subtype. Do not GET `media_url`. No thumbnail, a failed GET, or a non-image response omits those fields and does not fall back to the file | `TestImageSummaryFetchedNotFullFile` | GET `media_url`; embed the file; leave `data` empty |
| I16 | `fetch_image` with an `http` or `https` image file URL | decided 2026-12-10, decision-maker: owner — new tool fetches that URL as the full image and does not extract text. Other schemes are tool errors, same as `fetch_url` | `TestFetchImageRejectsScheme`, `TestFetchImageGetsFileURL` | route it through `fetch_url`; GET the thumbnail instead |
| I17 | `fetch_image` under magictools | decided 2026-12-10, amended the same day — HFSC delivery. The session result is the resource link in magictools `0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md`, not `file://`. The file bytes are not a field of the tool result | `TestFetchImageEmitsHFSCWire` | put the file in `structuredContent` or return `file://` |
| I18 | `fetch_image` not under the orchestrator | decided 2026-12-10, amended the same day — `ImageContent` directly to the calling harness. The first ruling on this row was a tool error. That is withdrawn | `TestFetchImageStandaloneImageContent` | tool error, or the standalone text dump |
| I19 | Non-image `Content-Type` from `fetch_image` | decided — tool error, no HFSC stream | `TestFetchImageRejectsNonImage` | stream the body anyway |
| I20 | Agent session needs an MCP image content block | open — the running intercept does not emit one. Owner ruling needed if the `file://` path is not the pass-through | — | — |
| I21 | `fetch_image` body larger than an unstated cap | open — the running registry has no cap. The proposed 50,000,000-byte HFSC cap is not this channel | — | — |

### Confirmation

No test named above exists yet. On acceptance, a PLAN writes each test first
against a fixture. I1 fails on today's `BingImageSearch`. I8 and I15 fail on
today's code because no search GETs `thumbnail_url` and `image.data` does not
exist. The plant for both is a GET of `media_url`, or a result that leaves
`data` empty. This record stays `proposed` while I1 through I7, I9 through I12, I20, and
I21 are open. I16 through I19 are decided and have no test yet.

## Consequences

* Good, because a Bing HTML win returns the same page, file, and thumbnail the `i.js` path already returns, instead of an Edge or Bing preview URL.
* Good, because `media_url` stops meaning "whichever URL the scraper saw first".
* Good, because the metadata carries a summary a vision client can read, and the 138,217-byte file stays a URL.
* Neutral, because `endpoint` remains a tool label and can still say `DuckDuckGo` when every hit came from Bing.
* Neutral, because `description` stays empty when Bing repeats the title, which was every hit on the probed page.
* Bad, because a caller that rendered `media_url` from the thumbnail-only payload was displaying the preview; after this change that URL is the file, which may be large.
* Bad, because `TestImageSearch/fallback_bing` encodes the bug and has to change.

## Pros and Cons of the Options

### Parse the Bing image record, reject thumbnail-only hits, and add an optional `image` object whose bytes are a thumbnail summary

The first draft of this option reserved the byte fields and did not fetch. The owner amendment replaces that half with a thumbnail summary in `image.data`.

* Good, because the `m` object probed on 2026-12-10 already has `t`, `purl`, `murl`, and `turl`.
* Good, because the fetched body is the preview. The probed summaries were 7,970 and 17,468 bytes, against a 138,217-byte file.
* Good, because web, news, books, and video keep the 0015 shape when `image` is omitted. Book covers stay under 0001.
* Bad, because `image.url` repeats `media_url`. The repeat is the stable name a renderer can read without knowing which legacy field holds the file.
* Bad, because base64 of a 17,468-byte summary is larger than the summary, and `max_results` allows 50.
* Bad, because the agent session receives a `file://` path from HFSC, not an image content block, until I20 is ruled.

### Flatten the new properties onto `SearchResult` and fetch the full file on every `search_images` call

* Good, because a vision model could render from the tool result without a later fetch.
* Bad, because one probed file is 138,217 bytes before base64, and `max_results` allows 50.
* Bad, because the shared output schema would list `data` and `mime_type` on every search tool.
* Bad, because the URL path is not a mime type: the probed `mimg` URL returned `image/webp`.

### Document the thumbnail fallback and leave the parsers unchanged

* Good, because it changes no caller.
* Bad, because the race can still return `Image result` with an empty `url` and a `th.bing.com` or `tse*.mm.bing.net` preview in `media_url`.
* Bad, because the schema still cannot carry a file type or bytes when a vision client arrives.

## More Information

The first live shape is what `BingImageSearch` builds. The second is what
`ddgImageSearch` builds. They are the same picture when the id matches:
`OIP.Bry0v-G_EvCmwPdpe7AoEgHaF7` was a `th.bing.com` `media_url` in the
thumbnail-only calls and a treehugger file plus a `tse3.mm.bing.net`
thumbnail in the later call. `th.bing.com` and `tse*.mm.bing.net` are both
Bing preview hosts. The 2026-12-10 HTML used `tse3.mm.bing.net` for `img.mimg`
and still contained 105 `th.bing.com` strings.

`i.js` field names beyond `title`, `image`, `thumbnail`, `url`, and `source`
were not observed. A direct fetch from this host was challenged. Do not add
a width or a mime mapping for `i.js` until a successful body shows those keys.

I15, I16, I17, I18, and I19 are decided. The parser rows are not. No summary
byte cap was ruled. The summary is the thumbnail response as it arrives.
No `fetch_image` byte cap was ruled (I21). I20 described the running
intercept. The emitter contract is
[0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md](0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md).
The broker refactor is magictools
`0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md`. A PLAN is
not part of this draft.
