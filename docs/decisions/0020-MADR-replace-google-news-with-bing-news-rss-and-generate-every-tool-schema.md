---
status: accepted
date: 2026-12-22
decision-makers: repository owner
consulted: "this repository at 50f4bb3; go-mcp-lib v0.2.0 and jsonschema-go v0.4.3 module source; two live probes of the GDELT DOC 2.0 API on 2026-12-22 and 2026-12-23 (rejected); six live probes of the Bing News RSS endpoint on 2026-12-22; the alternatives research of 2026-12-22; the generators of acp-go-sdk2 and gobble-cli; scratch benchmarks of this server"
informed: "callers of search_news; mcp-server-magictools as the orchestrator that lists the tool"
---

# Replace Google with a Bing News RSS fallback for news, and generate every tool's schema from schema files

## Context and Problem Statement

The owner asked for three things: remove Google from news search; add a
news fallback in its place, first named as the GDELT DOC 2.0 API, kept
within its rate limit; and make the news tool's input schema-driven. On
2026-12-22 the owner then widened the third: "also shift duckduckgo i want
all search tools to be schema driven. not just news. full tooling refactor.
let's make that mcp server fly." This record therefore decides: the news
provider change (for `search_news`), and the schema-driven refactor of every tool this server
registers, with a performance driver. The shared generator that does the
generating has its own record, drafted separately, in a new dedicated
module. This record names that dependency and the order in which this
server adopts it. It does not design the generator.

**Amendment, 2026-12-22 (records-only; status stays proposed).** GDELT is
withdrawn. Two live probes showed 429 on 15 of 18 requests with no spacing
that avoided it, and the owner said: "Im starting to dislike gdelt what other
options are there". After the alternatives research the owner chose "Bing News
RSS (Recommended)". The GDELT facts and probes are kept as rejected evidence
under Considered Options; the GDELT gate, cache and rate rows are withdrawn;
the news fallback is Bing News RSS. Rows B-BUD and B-TERMS were decided on 2026-12-22, and rows G1 and G3 are decided by go-schemagen 0001 (see Owner rulings). The
filename slug changed from `…-with-gdelt-…` to `…-with-bing-news-rss-…`; the
number is unchanged.

**Amendment, 2026-12-22, second (records-only; status stays proposed).** The
missing-case review of this record put twelve cases to the owner, who answered
"Accept all twelve (Recommended)". They are rows B2 to B6, B12 to B15, B18,
B20 to B22, B-BUD, N27, N31, N33, X3 to X5 and P3 (and decision driver D3);
six errors in the draft are corrected: stale GDELT leftovers, a generator path
that contradicted rows O1b and G1, a wrong line reference, a health claim about
Bing web search, the "no dependency is added" claim, and the N31 reflection
test. No row is open.

### What news search does now

* The tool is `search_news`. Its description says "News search across
  DuckDuckGo News and Google News concurrently"
  (`internal/handler/search/tools.go:22`). It is registered at
  `internal/handler/search/tools.go:139-144`.
* `search_web`, `search_news` and `search_books` share one `Input` struct
  (`internal/handler/search/tools.go:46-52`) and one handler
  (`internal/handler/search/tools.go:68-129`). For news the handler always
  sets `endpoint` to `DuckDuckGo` (`internal/handler/search/tools.go:114-116`),
  including when every row came from Google.
* `NewsSearch` (`internal/engine/news.go:34-51`) passes two providers to
  `runProviders`: DuckDuckGo News and Google with `tbm=nws`
  (`internal/engine/news.go:37-39`). Google is **not** a fallback today.
  `runProviders` starts both, the second 500 ms after the first
  (`internal/engine/runner.go:13-17`, `internal/engine/runner.go:80-108`). It
  merges and de-duplicates by URL, and stops at `max_results`
  (`internal/engine/runner.go:112-154`).
* The DuckDuckGo path gets a VQD token, with three tries and `Retry-After`
  support (`internal/engine/client.go:112-214`). It then calls
  `https://duckduckgo.com/news.js` with `l=us-en`, `noamp=1` and an optional
  `df` (`internal/engine/news.go:53-137`). It treats HTML from the JSON
  endpoint as a CAPTCHA (`internal/engine/news.go:87-90`) and a non-200
  status as an error (`internal/engine/news.go:92-94`).
* The phrases `today`, `right now`, `this week` and `this month` set
  `df=d|w|m` and are removed from the query. A query made only of those
  phrases fails with `news query is empty` before any request
  (`internal/engine/news.go:139-195`).
* The Google path scrapes `https://www.google.com/search?tbm=nws` and parses
  it with the web parser's `div.g` selector
  (`internal/engine/google.go:19-55`, `internal/engine/google.go:57-77`). No
  key or configuration exists. `GoogleSearch` also serves web, images and
  videos (`internal/engine/web.go:23-24`, `internal/engine/image.go:19-20`,
  `internal/engine/video.go:20-21`), so it stays in the tree.
* There is one HTTP client for every provider. It has a 15 s timeout, a
  BuntDB cookie jar and HTTP/2 (`internal/engine/client.go:57-81`). The User-Agent
  rotates per host (`internal/engine/client.go:98-108`). The whole provider
  run also has a 15 s deadline (`internal/engine/runner.go:119`,
  `internal/config/config.go:17`).
* No rate limiter guards any provider. The only throttling defences are
  the 500 ms stagger and per-provider health. Health skips a provider after
  three consecutive failures and resets after an hour
  (`internal/store/health.go:11-20`, `internal/store/health.go:81-84`,
  `internal/engine/runner.go:32-55`).
* Search results are not cached. BuntDB holds VQD tokens for 5 minutes
  (`internal/store/vqd.go:16`), plus cookies, user agents and health.
* Run without an orchestrator, the server takes a single-instance lock
  (`cmd/mcp-server-duckduckgo/serve.go:36-53`). A process-wide limiter
  therefore covers every call this server makes from that host.
* Tests that pin the Google news leg: `fallback_google_news`
  (`internal/engine/news_test.go:33-55`) and the `tbm=nws` branch of
  `newsHosts` (`internal/engine/news_shape_test.go:179-209`). The endpoint
  value is pinned by `TestNewsEndpoint`
  (`internal/handler/search/news_endpoint_test.go:17-24`). The guide text is
  `docs/guides/mcp-tools.md:33` and `docs/guides/mcp-tools.md:111-125`.

### How tool schemas are made now

* Schemas are reflected from Go structs. `util.SearchInputSchema` calls
  `jsonschema.For` from `github.com/google/jsonschema-go` v0.4.3, then patches
  the result by hand: the `format` enum, `max_results` 1-50 with default 5,
  and `query` `minLength` 1 (`internal/util/schema.go:17-39`).
  `FetchURLSchema` patches `url` the same way
  (`internal/util/schema.go:42-52`).
* `go-mcp-lib` v0.2.0 `AddTool` takes an explicit `InputSchema` as bytes, a
  string, a `json.RawMessage` or a value (`mcp/tools.go:22-34`,
  `mcp/output.go:85`). The root must declare `"type": "object"`. The library
  never patches an explicit schema (`mcp/schema.go:87-108`). It compiles the
  schema under draft 2020-12, rejects other dialects, and validates every
  call's arguments before the handler runs. A violation becomes an
  `isError` result naming the location and the keyword
  (`mcp/tools.go:48-121`, `mcp/schema.go:218-235`). Output schemas are
  inferred from `Out` (`*models.SearchResponse` here) and validated on every
  non-error result.
* The repository has no `go:generate` directive and no code generator.
  `scripts/` holds Python 3 tools for records and release notes
  (`check_records.py`, `check_release_notes.py`). The fleet's Python rule
  covers scripts and tooling, not code generators: the fleet's generators
  are Go, standard library only (see the precedent in More Information).
* Today's listed `search_news` input schema, dumped at `50f4bb3` from a
  scratch clone, is the parity baseline for this record:

```json
{"type": "object", "additionalProperties": false, "required": ["query"],
 "properties": {
  "query": {"type": "string", "minLength": 1, "description": "The primary search query string to execute"},
  "max_results": {"type": "integer", "minimum": 1, "maximum": 50, "default": 5,
                  "description": "The maximum number of search results to return. Default is 5."},
  "format": {"type": "string", "enum": ["json", "markdown", "structured"],
             "description": "Output format: 'json', 'markdown', or 'structured'."},
  "fetch_content": {"type": "boolean",
                    "description": "When true, fetches the full page content for each result URL using the hardened HTTP client. Default is false."},
  "session_id": {"type": ["null", "string"], "description": "Optional CSSA correlation ID"}}}
```

### Tool inventory

Read at `50f4bb3`. The server registers seven tools. Six are this
repository's; `get_internal_logs` comes from the fleet diagnostics library.
The listed `inputSchema` of each was dumped from a scratch copy through an
in-memory client. Output schemas are inferred from the handler's `Out` type
(`*models.SearchResponse` for the five search and media tools; `fetch_url`
declares none).

| Tool | Registered at | Input type | Schema source today | Provider path |
| :--- | :--- | :--- | :--- | :--- |
| `search_web` | `internal/handler/search/tools.go:55`, registration `:133-138` | `Input` (`:46-52`): `query`, `max_results`, `format`, `fetch_content`, `session_id` | `util.SearchInputSchema[Input]` reflection (`internal/util/schema.go:17-39`) plus patches | DuckDuckGo and Google at once, Bing when both fail (`internal/engine/web.go`) |
| `search_news` | same file, `:139-144` | `Input` | same | DuckDuckGo News and Google at once today; DuckDuckGo then Bing News RSS after this record |
| `search_books` | same file, `:145-150` | `Input` | same | Open Library work search (`internal/engine/books.go`) |
| `search_images` | `internal/handler/media/tools.go:48`, registration `:121-126` | `MediaInput` (`:41-46`): as `Input` without `fetch_content` | `util.SearchInputSchema[MediaInput]` | DuckDuckGo, Google Images and Bing Images at once |
| `search_videos` | same file, `:127-132` | `MediaInput` | same | DuckDuckGo and Google at once |
| `fetch_url` | `internal/handler/search/tools.go:193`, type `:179-187` | `FetchURLInput`: `url`, `session_id` | `util.FetchURLSchema[FetchURLInput]` (`internal/util/schema.go:42-52`) | the hardened HTTP client; no search provider |
| `get_internal_logs` | `internal/handler/system/tools.go:22` | defined by the library | `diagnostics.RegisterTool` in the fleet library | none |

The post-processing patches in `internal/util/schema.go` are: the `format`
enum; `max_results` minimum 1, maximum 50, default 5; `query` `minLength` 1;
and `url` `minLength` 1. `session_id` comes from `util.UniversalBaseInput`
and is `["null", "string"]` in the listed schema. The five search and media
tools share one `SearchResponse` output schema.

### Baseline and hot spots

Measured read-only on 2026-12-22, in a scratch copy of `50f4bb3` with a Go
benchmark file added there; nothing was added to this repository. Method:
`go test -bench` with `-benchtime=2s -count=3`, on an Apple M1 Pro (10
cores) with Go 1.27.5, with stub engines that return two rows, the real
server from `internal/mcpserver`, and `transport.InMemory()` between a
go-mcp-lib client and the server. Medians of three runs:

| Benchmark | ns/op | B/op | allocs/op |
| :--- | ---: | ---: | ---: |
| Derive one search input schema (reflection plus patches) | 7 150 | 12 849 | 57 |
| New server and register six tools | 3 840 000 | 3 263 000 | 35 584 |
| `tools/list` (six tools, in-memory) | 8 520 000 | 8 913 000 | 19 439 |
| `tools/call` `search_news`, `json` | 6 550 000 | 8 042 000 | 7 172 |
| `tools/call` `search_news`, `structured` | 5 620 000 | 6 081 000 | 4 912 |
| `tools/call` `search_web`, `markdown` | 6 400 000 | 7 884 000 | 5 646 |
| `tools/call` `search_images`, `json` | 6 480 000 | 7 943 000 | 5 870 |
| `tools/call` refused by the schema (`query` empty, `max_results` 99) | 4 910 000 | 5 962 000 | 3 931 |
| Process start, `--help`, 10 runs, warm | 22.8 ms median (14.9 to 781) | n/a | n/a |

The 781 ms maximum is the first, cold run of a fresh binary. The `--help`
figure excludes opening BuntDB, which the `serve` path does. Per-request
latency against live providers is not measured, because it would need them;
DuckDuckGo's own latency dwarfs everything above (Bing News answered in 0.37
to 0.91 s in the probe).

Hot spots, with evidence from `pprof` on the refused-call benchmark (a
`-memprofile` run of 3 s):

* **A call costs about 5 to 6.5 ms and 6 to 8 MB whatever the tool does.** A
  call the schema refuses costs 4.9 ms and 6.0 MB of that 6.55 ms and 8.0 MB,
  so the handler and the stub engine are about a quarter of the cost.
* **86 percent of allocated bytes are in go-mcp-lib's
  `protocol.validateBinding`** (`protocol/codecs.go:135-175`, v0.2.0), which
  every message decode calls. It calls `Adapter.Compile`
  (`internal/validation/validation.go:81-124`) to look up a cached compiled
  schema, but the lookup key, `cacheKey` (`validation.go:126-137`), marshals
  and hashes the whole protocol schema resource on every call. The profile
  attributes 3.6 GB of 4.2 GB to `cacheKey` and `bytes.Clone`. The CPU
  profile is mostly allocation, garbage collection and goroutine wake-ups.
* **Schema derivation is not the hot spot.** Deriving a schema costs 7 µs per
  tool, so about 43 µs of the 3.84 ms registration. Registration and
  `tools/list` are dominated by go-mcp-lib's schema compile and output-schema
  inference, which an explicit embedded schema leaves in place.
* **Consequence.** Generating the tool schemas removes this repository's
  reflection and patches. It does not by itself make a call faster. The
  per-call cost is in go-mcp-lib and needs a record there (row P3).
* **What was not isolated.** The cost of validating a call's arguments
  against the tool's own schema is inside the 4.9 ms and was not separated
  from the protocol-level cost. The PLAN's first benchmark phase must do it.

### What Bing News RSS is

Probed on 2026-12-22 with six requests in all, at least 12 s apart, with the
generic User-Agent `mcp-news-probe/1.0` and generic queries. The bodies are in
the scratch evidence directory `ddg-bing/` (`economy.xml`, `climate.xml`,
`empty.xml`, `odd.xml`, `long.xml`, `results.json`); an earlier research
fetch of the same endpoint (`news-alternatives/bing.xml`, query `economy`)
agrees with the first probe. Nothing was sent to GDELT.

* **Endpoint.** `GET https://www.bing.com/news/search?q=<q>&format=rss&setlang=en-US&sortby=date`.
  No key. All six requests answered HTTP 200 in 0.37 to 0.91 s (median
  0.59 s), against GDELT's 11.2 to 27.2 s. No `Retry-After` header was seen.
* **Content-Type.** `application/xml; charset=utf-8` on every answer,
  **including the one that was not XML** (the empty query, below). The
  header therefore cannot tell a feed from an error page.
* **Shape.** `<rss version="2.0">` with one `<channel>` holding `title`,
  `link`, `description` ("Search results"), `image`, a long `copyright`
  notice, and zero or more `<item>`. Each `<item>` has `title`, `link`,
  `description`, `pubDate` and the five `News:` fields `Source`, `Image`,
  `ImageSize`, `ImageMaxWidth` and `ImageMaxHeight`. There is no `guid`.
  The `News` namespace URI is **the request URL itself**
  (`xmlns:News="https://www.bing.com/news/search?q=economy&amp;format=rss&amp;…"`),
  so it differs for every query, and a parser must match the local name
  `Source`, not a fixed namespace.
* **Item count.** `economy` gave 9 items (8 376 bytes), `climate` gave 12
  (11 666 bytes). The count is not a parameter this record uses; whether
  Bing honours a `count` parameter was not probed and is not claimed. The
  answer is therefore always shorter than `max_results` up to 50, and the
  tool returns what Bing gave.
* **`sortby=date` does not give newest-first.** The `pubDate` sequence of
  `economy` was Dec 22 08:46, Dec 21 05:00, Dec 21 02:54, Dec 22 01:39,
  Dec 21 21:49, Dec 10, Dec 16, **Jul 24**, Dec 22 00:24. `climate` was
  equally out of order (Dec 22 03:00, 01:28, 02:01, Dec 21 12:03, Dec 18,
  …). In both, the sequence is not monotone, so the order is a relevance and
  recency blend. Whether the parameter does anything at all was not probed
  (no request omitted it).
* **`News:Source` is the publisher.** 21 of 21 items carried a non-empty
  value, such as `Yahoo`, `The New York Times`, `Associated Press News`,
  `Reuters on MSN`. Some are syndications ("on MSN"). It is a display name,
  not a host.
* **`description` is an excerpt**, 39 to 204 characters, cut by Bing with a
  trailing `...`. This is richer than GDELT, which had none.
* **`pubDate`** is RFC 1123 in GMT, for example `Tue, 22 Dec 2026 08:46:00 GMT`.
  21 of 21 parsed.
* **`News:Image`** is `http://www.bing.com/th?id=…&pid=News`, plain http,
  and `News:ImageSize` is the template `w={0}&h={1}&c=14`. It is not a usable
  image URL as given.
* **Redirect links.** Every `link` (21 of 21) is
  `http://www.bing.com/news/apiclick.aspx?ref=FexRss&aid=&tid=…&url=<target>&c=…&mkt=en-us`,
  **plain http**, with the real article in the `url=` query parameter,
  percent-encoded with lower-case hex (`https%3a%2f%2fwww.yahoo.com%2f…`).
  All 21 targets were `https`. One link was requested with redirects off:
  HTTP 302 with `Location` equal to the decoded `url=` value, a 210-byte
  "Object moved" body, 0.37 s. The target can therefore be read from the
  link with no request at all.
* **No match.** A query with no coverage (`zzqxv"(( OR -`) and a 600-character
  non-ASCII query both returned HTTP 200 and a **valid, empty feed**: the full
  `<rss><channel>` with `title`, `copyright` and no `<item>` (1 113 and
  4 141 bytes).
* **Empty query.** `q=` returned HTTP 200, `application/xml`, 256 452 bytes
  of **HTML** (a script and style block, no `<rss>`). `encoding/xml`-style
  parsing fails on it ("junk after document element" in the probe's parser).
  The handler never sends an empty query (row N25), but the format check
  must still refuse an HTML body that Bing labels as XML.
* **Terms.** The `copyright` element of every answer reads, in part: "These
  XML results may not be used, reproduced or transmitted in any manner or for
  any purpose other than rendering Bing results within an RSS aggregator for
  your personal, non-commercial use. Any other use of these results requires
  express written permission from Microsoft Corporation." The endpoint is
  unofficial and undocumented (the owner accepted that risk, row B11). This
  notice is a separate fact the owner has not ruled on: row B-TERMS.

### The Bing scraping this server already does

Read at `50f4bb3`.

* `BingWebSearch` (`internal/engine/bing_web.go:19-71`) fetches
  `https://www.bing.com/search?q=…` (`:20`) through `e.newRequest` (`:21`)
  and the shared client `e.Client.Do` (`:26`), reads at most
  `config.MaxBodyBytes`, 10 MiB (`:36`; `internal/config/config.go:18`),
  checks `detectBingChallenge` (`:40`;
  `internal/engine/captcha.go:56-61`) and records a CAPTCHA (`:41`), then
  parses `li.b_algo` with goquery (`:51-68`). It is the web search's last
  resort, called only when DuckDuckGo and Google both fail
  (`internal/engine/web.go:20-39`).
* `BingImageSearch` (`internal/engine/bing.go:19-74`) does the same for
  `https://www.bing.com/images/search` (`:20`), and is one of three image
  providers (`internal/engine/image.go:22`).
* **No Bing pacing exists.** `git grep` in `internal/engine` finds no limiter
  and no sleep. The only spacing is the 500 ms stagger between providers
  that `runProviders` launches (`internal/engine/runner.go:16`, `:93`),
  which `BingWebSearch` does not go through. **Provider health does not gate
  Bing web search:** `WebSearch` calls `BingWebSearch` directly as its last
  resort (`internal/engine/web.go:39`), and `BingWebSearch` only records a
  CAPTCHA against health (`internal/engine/bing_web.go:41`), it never checks
  it. Health (three consecutive failures skip a provider for an hour,
  `internal/store/health.go:11-20`, `:81-84`) filters only providers passed
  to `runProviders` (`internal/engine/runner.go:32-47`), which includes Bing
  Images (`internal/engine/image.go:22`). Bing web and image calls are one
  request each, and are not retried.
* Both functions use the one shared client: 15 s timeout, BuntDB cookie
  jar, HTTP/2 (`internal/engine/client.go:57-81`), with no `CheckRedirect`,
  so Go's default of 10 redirects applies. Requests take a rotated
  User-Agent per host from the store (`internal/engine/client.go:98-108`).

## Decision Drivers

* D1. Send one provider request per fallback call, with no retry, and treat
  a non-200 status as the binding signal. Bing publishes no limit.
* D2. Add no third-party dependency. `CLAUDE.md` requires a MADR naming any
  new one, and the owner wants a stdlib-only generator. Row G1 adds one fleet
  module, go-schemagen, which this record names. The news fallback
  needs none: `encoding/xml` is standard library.
* D3. Keep the `search_news` wire contract: the same accepted inputs, the
  shared `SearchResponse` output schema, and the three formats from
  `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`.
  Only the documented changes in this record differ. **Amended 2026-12-22
  (owner: "Accept all twelve (Recommended)").** The listed input schema is not
  kept byte for byte. go-schemagen
  (`github.com/maccavelli/go-schemagen`)
  `0001-MADR-shared-go-stdlib-schema-generator.md`, row S25 and its default
  tool profile, refuses `minimum`, `maximum` and `default` in a published
  tool schema. The accepted inputs stay the same: `max_results` 1 to 50 with
  default 5 is enforced in the handler and stated in the tool description
  (rows N27 and N33). The recorded deltas from the `50f4bb3` dump are
  exactly those in row N27, and no others.
* D4. Fit the fallback into a bounded tool call. Bing answered in 0.37 to
  0.91 s, so the budget decided for GDELT is re-examined (row B-BUD).
* D5. Every tool this repository registers is schema driven (owner ruling,
  row X1), through the one shared generator.
* D8. Make the server fast, and prove it: benchmarks are committed, a
  no-regression gate runs, and the per-call cost is attributed to the layer
  that owns it (rows P1 to P3).
* D6. Every decided row is tested offline with a mock transport. Live Bing is
  reached only from a `live`-tagged test.
* D7. Name the source of every news row returned from the fallback.
* D9. A feed-format change must never read as "no news". Failure is a typed
  error (row B10).

## Considered Options

Three decisions are made together, because the schema-driven input is the
first consumer of the new provider wiring.

Provider arrangement:

* P1. DuckDuckGo first, then Bing News RSS, called in sequence and only when
  DuckDuckGo fails, is skipped as unhealthy, or returns zero rows.
* P2. Bing News RSS first, then DuckDuckGo as the fallback.
* P3. DuckDuckGo and Bing News RSS at the same time, merged, like today's
  Google leg.
* P4. Keep Google, the status quo.
* P5. DuckDuckGo first, then GDELT DOC 2.0. **Rejected by the owner,
  2026-12-22** (see "Rejected provider: GDELT DOC 2.0").

News provider for the fallback, as researched (the table is read in
"Alternatives research"):

* F1. Bing News RSS, keyless, unofficial. **Chosen.**
* F2. Brave Search API, official, with a news endpoint. Considered, not
  chosen.
* F3. Currents API. Considered, not chosen.
* F4. GDELT DOC 2.0. Rejected.
* F5. A keyed free-tier news API: NewsAPI.org, GNews, Mediastack, the
  Guardian Open Platform. Rejected: production or commercial use is banned.
* F6. The official Bing News Search API. Not available: retired.

Schema source of truth:

* S1. A JSON Schema file, run through a stdlib-only generator, producing the
  Go input struct, a generated validator and the embedded schema bytes
  passed as the explicit `InputSchema`.
* S2. Go types as the source and a reflected schema with hand patches, as
  now.
* S3. A JSON Schema file run through a third-party generator, such as
  `github.com/omissis/go-jsonschema`.
* S4. A JSON Schema file embedded and validated at run time with
  `jsonschema-go`, which is already a dependency, behind a hand-written
  struct and a drift test. No generator.

### Alternatives research

Read on 2026-12-22 from provider pages, in the owner's session, before the
owner chose. The pages' URLs were not kept in the scratch evidence apart from
the Guardian page (`news-alternatives/g.html`, "The Guardian - Open Platform -
Get Started", which offers separate developer and commercial registration).
The PLAN's first step re-reads each page and records its URL here before any
row relies on it.

| Option | Status and terms as read | Cost to call | Verdict |
| :--- | :--- | :--- | :--- |
| Bing News Search API (official) | Retired 2025-08-11, per Microsoft's lifecycle notice | n/a | Not available |
| NewsAPI.org | Free tier bans production or commercial use | key | Rejected |
| GNews | Free tier bans production or commercial use | key | Rejected |
| Mediastack | Free tier bans production or commercial use | key | Rejected |
| The Guardian Open Platform | Free developer key; commercial use is a separate registration | key | Rejected |
| GDELT DOC 2.0 | Open; citation required; 429 on 15 of 18 probe requests | none | Rejected, owner |
| Bing News RSS | Unofficial and undocumented; keyless; 4 of 4 research probes answered in about 0.65 s, and 6 of 6 probes here in 0.37 to 0.91 s; 9 to 12 items; links are redirects to unwrap; the feed's own notice limits use to personal, non-commercial | none | **Chosen** |
| Brave Search API | Official; a news endpoint; 50 requests per second; needs a card; a $5 monthly credit covers about 1 000 searches | key and card | Considered, not chosen |
| Currents API | 250 free requests a day; commercial use allowed with attribution; response fields and freshness not verified | key | Considered, not chosen |
| Mojeek (observed only) | A probe was answered with a JavaScript CAPTCHA page (`news-alternatives/out.tmp`) | none | Not usable keyless |

Owner decisions, 2026-12-22. On GDELT, after the second probe: "Im starting to
dislike gdelt what other options are there". Then, offered Bing News RSS, Brave
Search API, and Bing RSS then Brave, the owner chose "Bing News RSS
(Recommended)". The owner's choice accepts the unofficial endpoint's risk
(row B11). It did not address the feed's usage notice (row B-TERMS).

### Rejected provider: GDELT DOC 2.0

The owner's original ask named GDELT. After two live probes the owner rejected
it, in the words quoted above. This section keeps the evidence, so a later
reader can see why. Everything under it was true when written and is not a
description of the chosen design.

Evidence summary: the first probe got 429 on 10 of 13 requests, five of them
60 s after the previous reply. The second probe, 18 requests (15 spaced 120 s
after 10 idle minutes, then three 6 s after each reply), got 200 on 3 and 429
on 15, with no spacing from 6 s to 120 s avoiding refusals; the three
successes were about 13 minutes apart. Latency was 11.2 to 27.2 s (median
14.6 s). Every 429 had no `Content-Type` and **no `Retry-After`**, so no
header said when to come back. The cost per call was 11 to 24 s for a
refusal and 19 to 27 s for a success. GDELT's own terms (free use with citation) are not what it was rejected on.

#### What GDELT DOC 2.0 is, as read and probed

Read from GDELT's own pages unless marked. Probe results are from
2026-12-22, about 23:38 to 23:50 UTC, using generic queries from one host.

* **Endpoint.** `GET https://api.gdeltproject.org/api/v2/doc/doc`. No key is
  needed. HTTPS works. The probe saw `Server: GDELT Server` and
  `Access-Control-Allow-Origin: *`.
* **Parameters.** All search operators go inside `query`. `mode=ArtList`
  returns a list of articles. `format=json`. `maxrecords` applies to ArtList
  only: the default is 75 and the maximum 250. `timespan` units are `min`
  (at least 15), `h`, `d`, `w` and `m`. `startdatetime` and `enddatetime`
  are `YYYYMMDDHHMMSS`. `sort` is `DateDesc`, `DateAsc`, `ToneDesc`,
  `ToneAsc` or `HybridRel`, and the default is relevance.
* **Query operators.** `"phrase"`; `(a OR b)`, where the `OR` must be upper
  case and inside parentheses, and OR blocks do not nest; a `-` prefix to
  exclude; `domain:` and `domainis:`; `sourcecountry:`; `sourcelang:`
  (65 machine-translated languages); `theme:`; `tone` and `toneabs`
  thresholds; `nearN:"a b"`; `repeatN:"word"`. The image operators work only
  in image modes. English keywords match coverage in every translated
  language. The blog gives no minimum word length and no limit on OR terms.
  The probe could not test either because GDELT was rate limiting (see
  below).
* **ArtList JSON shape (probe).** `{"articles": [{"url", "url_mobile",
  "title", "seendate", "socialimage", "domain", "language",
  "sourcecountry"}]}`. `seendate` is `YYYYMMDDTHHMMSSZ` in UTC, for example
  `20261222T181500Z`. The field records when GDELT saw the article, not
  when it was published. There is **no excerpt or snippet field**. Titles
  come in the source language unless the query filters on it: the probe got
  a Chinese title for an English keyword.
* **Lookback.** ArtList searches the last 3 months by default. A 2018 post
  says searching starts at 2017-01-01, but non-timeline modes, ArtList
  among them, consider only the last 3 months of the window. The 2017
  launch post says `startdatetime` must be within the last 3 months.
* **Update cadence (inferred).** GDELT 2.0 publishes in 15-minute cycles.
  Every `seendate` in the probe falls on a 15-minute boundary. No GDELT page
  read for this record says the DOC index refreshes every 15 minutes.
* **Rate limit.** GDELT's blog says the DOC and Context 2.0 APIs are rate
  limited "to protect the underlying ElasticSearch clusters". It sends
  high-volume users to the downloadable Web NGrams 3.0 dataset. The blog
  states no figure. The figure comes from the API's own refusal body, seen
  in the probe: HTTP **429**, **no `Content-Type`** and **no
  `Retry-After`**, with a 444-byte plain-text body starting "Please limit
  requests to one every 5 seconds or contact <address> for larger queries.
  All high-traffic users should switch to our ngrams dataset …".
* **Throttling in practice is stricter than one request per 5 s (probe).**
  Two requests about 15 s apart, start to start, both got 200. Six more
  followed at about 24 s apart: five got 429, and one got the 200 text
  answer described below. Five more, each sent 60 s after the previous
  answer, all got 429. A third-party report from 2026-11-20 saw the
  same 429 for two requests 25 s apart. GDELT does not document how the
  limit is enforced. The working assumption here is a per-IP or load-based
  penalty, which is inferred, not read.
* **A 200 that is not JSON (probe).** `maxrecords=500` returned HTTP 200
  with `Content-Type: text/html` and the body `A maximum of 250 records can
  be returned.` A parameter error can therefore come back as a 200 text
  body. A JSON decoder must not read it as zero results.
* **Latency (probe).** Each answer took 10 to 15 s, the 429s included
  (200s: 14.8 s and 14.5 s; 429s: 10.1 to 14.3 s). Today's 15 s client
  timeout and 15 s run deadline cannot fit a GDELT call made after a
  DuckDuckGo attempt.
* **Terms of use.** The datasets are free for "unlimited and unrestricted
  use for any academic, commercial, or governmental use", and "any use or
  redistribution of the data must include a citation to the GDELT Project
  and a link to this website (https://www.gdeltproject.org/)".

#### Second probe, run 2026-12-22 local evening, 2026-12-23 UTC (the rate rows are withdrawn)

Method: `urllib` from one host, generic User-Agent `mcp-news-probe/1.0`,
generic keywords (`climate`, `election`, `economy`) with `sourcelang:english`,
`mode=ArtList`, `format=json`, `maxrecords=50`, `timespan=1d`,
`sort=DateDesc`. Ten minutes with no request to GDELT, then 15 requests two
minutes apart start to start (00:02:44 to 00:30:44 UTC), then three requests
started 6 s after the previous reply. Every request logged its time,
latency, status, `Content-Type`, any `Retry-After`, the first 200 bytes of a
non-JSON body and the record count. 18 requests in all.

| Phase | Requests | 200 with JSON | 429 | Other | Latency (s) |
| :--- | ---: | ---: | ---: | ---: | :--- |
| Spaced, 120 s | 15 | 2 (requests 2 and 9) | 13 | 0 | 11.2 to 27.2 |
| Burst, 6 s after each reply | 3 | 1 (the first) | 2 | 0 | 14.6 to 19.5 |
| Total | 18 | 3 | 15 | 0 | 11.2 to 27.2 (median 14.6) |

* Every 200 held 50 records and `Content-Type: application/json; charset=utf-8`.
  Every 429 had no `Content-Type`, no `Retry-After`, and the plain-text body
  of the first probe. No 200 carried a text body.
* The first request after 10 idle minutes was refused. Earlier throttling
  therefore did not decay in 10 minutes, or the limit is not per client at
  all.
* The three successes were at 00:04:44, 00:18:44 and 00:31:14. Refusals
  continued at the same rate over the 2-minute and the 6-second spacing.
  The data do not show a spacing that avoids refusals.
* A refusal costs 11 to 24 s of the caller's budget; a success costs 19 to
  27 s.

Conclusion: **inconclusive for the interval, the cooldown and the
extension.** The data rule out one hypothesis: that a 6 s gap is too short
and a longer gap up to 120 s fixes it. They support another: GDELT admits
roughly one request in six from this host, whatever the spacing, so the
limit is probably a shared or load-based one, which is inferred, not read.
Three requests and 15 requests are too few to estimate the rate to better
than a wide interval. The rows stay open.

The probe's three option lists (for the interval, the cooldown, the extension and the
request timeout) are withdrawn with the rows they served.

#### First probe record

The probe ran on 2026-12-22 from one host. It used a generic User-Agent and
generic keyword queries, and sent 13 requests: eight spaced 0 to 12 s after
the previous answer, then five spaced 60 s. The two 200 answers came first.
The `maxrecords=500` 200 text answer was the fifth request. Every other
request got the 429 body. No probe reached the malformed-query, timespan or
old-window cases unthrottled, so N12 relies on the generic N9 rule until the
live test records those texts.

## Decision Outcome

Chosen options: **P1**, **F1** and **S1**.

* **P1**, because DuckDuckGo's rows are the established answer and the
  fallback should cost nothing when they exist. Bing News RSS is called
  only when DuckDuckGo has nothing. Making Bing primary (P2) would send every
  call to an unofficial endpoint. Calling both at once (P3) would spend a
  request there on calls DuckDuckGo already answers. P4 is what the owner
  asked to remove. P5 was rejected by the owner after the probes.
* **F1**, because it is the only candidate that is keyless, answers in
  under a second, and carries an excerpt, a publisher and a publish date per
  row. The owner chose it knowing it is unofficial, undocumented and returns
  about 9 to 12 items. Brave (F2) is official but needs a card; Currents (F3)
  is unverified; keyed free tiers (F5) forbid production use; the official
  Bing API (F6) is retired.
* **S1**, because it is the only option that makes one file the source of
  the schema, the Go type and the validator with no new dependency.
  `go-mcp-lib` already accepts and enforces an explicit draft 2020-12 schema,
  so the file the generator reads is the same file clients see. S2 keeps
  the schema a by-product of Go tags plus patches, which is what the owner
  wants to move away from. S3 adds a dependency and a generator whose
  supported keywords this repository does not control. S4 keeps the schema
  file but leaves the struct by hand, so every tool repeats that work. The
  generator is Go, standard library only, run through `go generate` (row O1).

### Provider wiring (P1, F1)

* `NewsSearch` stops using `runProviders` and the Google leg. It runs
  DuckDuckGo with the existing 15 s deadline. When DuckDuckGo returns at
  least one row, those rows are the answer and Bing News is not called.
  Otherwise, whether DuckDuckGo errored, was served a CAPTCHA, was skipped
  as unhealthy, hit its own 15 s deadline, or found nothing, Bing News RSS is
  called, with a timeout of the smaller of 10 s and the time left on the
  caller's context (row B-BUD). A cancellation of the caller's own context,
  during the DuckDuckGo leg or after it, ends the call: Bing is not called
  and no health is recorded (row B18). When both providers are unhealthy,
  both are tried in sequence (row B15). An empty result is neutral for
  health (row B20), Bing News sends no cookies (row B14), a challenge page is
  `ErrCAPTCHADetected` (row B6), and a 403, 429 or challenge starts one
  bing.com cooldown shared with web and image search (row B21).
* `endpoint` names the provider that supplied the rows: `DuckDuckGo` or
  `Bing News`. The engine returns the provider name with the rows, and the
  handler stops hard-coding it.
* **Shared client, own request.** News reuses the server's one client, so it
  shares the connection pool and the HTTP/2 transport that
  `BingWebSearch` uses (`internal/engine/client.go:57-81`). It takes a
  shallow copy of `e.Client` with its own `CheckRedirect` (row B8) and
  `Jar` set to nil (row B14), so it never reads or writes the BuntDB
  cookie jar (`internal/engine/client.go:58`, `:77`). It does
  not use the rotated browser User-Agent: it sends a stable
  `mcp-server-duckduckgo/<version>` and `Accept: application/rss+xml,
  application/xml`, because a feed fetch should identify itself and the
  probe's generic agent was accepted 6 of 6 times. Cost: if Bing starts
  refusing non-browser agents, the call fails with a typed error (row B10)
  and the fix is a record.
* Request: `https://www.bing.com/news/search` with `q` set to the
  phrase-stripped query from `prepareNewsQuery` (`internal/engine/news.go:139-195`),
  `format=rss`, `setlang=en-US` and `sortby=date`. The freshness phrases
  (`today`, `this week`, …) have no Bing parameter in this record; they stay
  removed from the query and are not forwarded (row B1).
* Parse: stdlib `encoding/xml` (row B9).
* Normalization into the existing `SearchResult`. No schema change:

| Bing field | `SearchResult` field | Rule |
| :--- | :--- | :--- |
| `title` | `title` | whitespace-collapsed; a row with no title is dropped |
| `link` | `url` | **unwrapped** by the rule below; a row whose link fails the rule is dropped |
| `News:Source` | `source` | as given, trimmed; empty falls back to the unwrapped URL's host |
| `pubDate` | `date` | RFC 1123 (`GMT`) or RFC 1123Z (numeric zone) re-formatted to RFC 3339 UTC; unparsable, or more than 1 h after the engine's clock, leaves `date` empty and keeps the row (row B2, B4) |
| `description` | `description` | trimmed and whitespace-collapsed, cut at `config.MaxSnippetLength` |
| `News:Image`, `News:ImageSize`, `News:ImageMaxWidth`, `News:ImageMaxHeight` | none | dropped: the image URL is plain http and a template (`w={0}&h={1}`) |

* **Order.** Bing's own order is not newest-first, so the engine sorts the
  rows by `pubDate`, newest first, with a stable sort. Rows whose date is
  unparsable, or more than 1 h in the future, come last, in Bing's order.
  This runs before de-duplication by URL (kept, row B22) and slicing to
  `max_results`.
* **Unwrap rule.** For each `link`: parse it with `net/url`. It is
  accepted only when the host, compared in lower case, is `www.bing.com` or
  `bing.com`, the path is `/news/apiclick.aspx`, and the query holds exactly
  one `url` value. That value (percent-decoded once by `url.Query`) must
  parse, have scheme `https` (any other scheme, including `http`,
  `javascript` and `data`, is refused), a non-empty host, no user-info, no
  control characters, and a length of at most 2 048 bytes. The target's host,
  lower-cased with any trailing dot removed, must not be `bing.com`, `msn.com`
  or a subdomain of either, and the target must not itself be an `apiclick`
  URL (path `/news/apiclick.aspx` on any host), so a wrapper is never nested
  or looped back. A value that is still percent-encoded after the one decode
  (double encoding, such as `https%253a%252f%252f…`) does not parse as an
  `https` URL and is refused. A fragment inside the target is removed from the
  result; a fragment on the `link` itself is ignored. The result is the row's
  `url`. A `link` that
  is not an `apiclick` URL is accepted as it is only if it is already an
  absolute `https` URL with a non-empty host; the wrapper itself is never
  emitted and never fetched, because it is plain http and a redirect hop.
  Any other link drops the row.
* Attribution (row B13): when `endpoint` is `Bing News`, `source` of each row
  is its publisher (`News:Source`), and the response's `summary`
  (`internal/handler/search/tools.go:95-98`) ends with a space and then
  `(news via Bing News)`. `summary` and `endpoint` are fields of the
  structured response, so the `json` and `structured` formats carry the
  attribution with no schema change. **`markdown` does not**: `ToMarkdown`
  (`internal/models/models.go:82-107`) prints neither `summary` nor
  `endpoint`, so a markdown caller sees no attribution today, and an earlier
  draft of this record overstated this. Row B13 therefore adds a final line
  `(news via <endpoint>)` to `ToMarkdown` whenever `endpoint` is set. That
  changes the markdown output that
  `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`
  decided, and this record amends it for news: the line appears for
  `DuckDuckGo` news too, because `endpoint` is set for every news response.
* The tool description and `docs/guides/mcp-tools.md` stop naming Google for
  news and name Bing News as the fallback. `GoogleSearch` and its parsers stay
  for web, images and videos.

### Failure mode and the unofficial endpoint (rows B10, B11)

* The endpoint is unofficial and undocumented. The owner accepted that by
  choosing it. The mitigations are two: a live-tagged test
  (`TestLiveBingNewsRSS`) that re-checks this record's facts against the real
  endpoint, and a failure mode that cannot read as success.
* A response is a feed only if it decodes as XML whose root element is
  `rss` with a `channel`. HTTP status or `Content-Type` alone decide
  nothing: the empty-query answer was HTTP 200 with an XML content type and an
  HTML body.
* A feed with a `channel` and no `item` is an empty success. A feed with
  items from which no row survives (every item lacking a title, or failing
  the unwrap rule) is **not** empty: it is `ErrBingNewsFormat`, naming the
  count of items and the drop reasons. A page that `detectBingChallenge`
  (`internal/engine/captcha.go:56-61`) recognises is `ErrCAPTCHADetected`
  (row B6). Any other page that is not a feed is `ErrBingNewsFormat` with the
  first 200 characters, whitespace-collapsed.
  A non-200 status is `ErrBingNewsUnavailable` carrying the status. A timeout
  is `ErrBingNewsUnavailable`. Nothing here returns `results: []` as
  success unless Bing sent a valid empty feed.

### Rate posture (row B12)

* Bing documents no limit for this endpoint, and the server has no Bing
  pacing today (see "The Bing scraping this server already does"). This
  record adds no gate, cache or singleflight, and **one** shared cooldown
  (below, row B21).
* One call sends at most one Bing News request, only after DuckDuckGo has
  failed or found nothing, with no retry. That is the posture of the Bing web
  and image fallbacks (`internal/engine/bing_web.go:19-71`).
* Provider health applies to Bing News under its own name, "Bing News": three
  consecutive failures skip it for an hour (`internal/store/health.go:11-20`).
  An empty result is neutral, not a failure (row B20).
* **Shared bing.com cooldown (row B21; owner: "Accept all twelve
  (Recommended)").** A 403, a 429 or a challenge page from any bing.com use,
  news, web last resort or images, starts one cooldown that all three obey,
  so news load cannot get web or image search blocked, nor the reverse. It is
  new shared state. Its owner is `SearchEngine`, which holds one
  `bingCooldown` value (file `internal/engine/bing_cooldown.go`) with a mutex
  and an injectable clock. It is in memory only, and a restart clears it. Its
  duration is the store's existing health window, `store.HealthTTL`, one hour
  (`internal/store/health.go:16`), so no new constant is added; a `Retry-After`
  is not read because none was seen. While it runs, `BingNewsSearch`,
  `BingWebSearch` and `BingImageSearch` return an unavailable error without a
  request, and a skipped call records no health failure. A timeout, a cancel or
  any other status does not start it.

### Schema-driven tool inputs (S1)

* Source of truth:
  `internal/schema/search_news.input.json`, draft 2020-12. Its content is
  the parity baseline above, **less** what go-schemagen's default tool profile
  refuses (below), plus `$schema`. Parity (row X3) is checked against the
  schema go-schemagen emits for that file, and the baseline fixture is
  re-captured from the emitted schema (row X4 and the phase list); the
  `50f4bb3` dump stays committed as the historical record, and row N27 lists
  the only deltas allowed between the two.
* The generator is go-schemagen's, not code in this repository (rows O1b and
  G1, decided by go-schemagen
  `0001-MADR-shared-go-stdlib-schema-generator.md`; the module is
  `github.com/maccavelli/go-schemagen`). This repository adds no `cmd/`
  generator. The PLAN pins go-schemagen's exact version and the path of its
  command, once its first release exists (row X5). The generator reads the
  schema file and writes `internal/schema/search_news_gen.go`. The
  `//go:generate` directive lives in `internal/schema/doc.go` and runs the
  pinned go-schemagen command, `go run github.com/maccavelli/go-schemagen/<command path>@<pinned version> -in
  search_news.input.json -out search_news_gen.go`, with the flag names its
  record sets. The generated file contains:
  * `type SearchNewsInput struct`: `string`, `int` and `bool` fields, with
    `["string", "null"]` (that is, `[T, "null"]`, row S28 of go-schemagen
    0001) mapped to `*T`. Field names are the property names in Go
    case, and JSON tags match the current ones exactly.
  * `func (in SearchNewsInput) Validate() error`, which checks each keyword
    in the file and returns a typed `*schema.Violation{Pointer, Keyword}`.
    `minLength` counts Unicode code points, as JSON Schema requires.
  * `//go:embed search_news.input.json` into `SearchNewsInputSchema []byte`,
    passed unchanged as `InputSchema`. Clients receive the file's content.
* The generator's profile is go-schemagen's default tool profile (row S24 of
  its record), the intersection of its default targets. This record's file
  fits it as follows. Accepted: `$schema`, `description`, `type` (one
  primitive, `[T, "null"]` in that order, or `object` at the root),
  `properties`, `required`, `additionalProperties: false`, string `enum`, and
  `minLength` and `maxLength` on strings. Refused, with the generator
  exiting non-zero and naming the tool, the JSON pointer and the keyword
  (row S25 of go-schemagen 0001): `minimum`, `maximum`, `default`, `title`,
  `pattern` and every `x-*`. An earlier draft of this record admitted `title`,
  `minimum`, `maximum` and `default` and ordered nullable types
  `["null", T]`; both were wrong against that record. Because the file cannot
  carry `minimum`, `maximum` or `default`, `max_results` 1 to 50 and its
  default of 5 are enforced in the handler and stated in the tool
  description (row N33). A change in the accepted set is a change in the
  shared generator's record, not here, and each tool in the adoption order
  below must fit the profile or declare a wider one in its own record.
* The generator has a check mode, `-check`: it regenerates in memory and
  exits non-zero with a diff when the committed file differs. `make verify`
  runs that check, and a Go test, `TestGeneratedFilesUpToDate`, runs it in
  `go test ./...`, as acp-go-sdk2 does.
* Each tool gets its own schema file and generated input type, named
  `<tool>.input.json` and `<Tool>Input`; the paths in this section use
  `search_news` as the worked example. The generic `Tool` and `MediaTool`
  types take the generated input as a type parameter or a per-tool
  constructor, so the shared response path is unchanged. The reflected
  `Input`, `MediaInput` and `FetchURLInput` structs, and
  `util.SearchInputSchema` and `util.FetchURLSchema`, are deleted when the
  last tool has moved.
* The handler calls `Validate()` before anything else. The wire is already
  validated by `go-mcp-lib`. `Validate()` covers in-process calls, and a
  conformance test keeps the two validators in agreement. The
  whitespace-only query check and the `DDG_DEFAULT_FORMAT` precedence stay
  in the handler, unchanged.
* The output schema of the five search and media tools moves into scope: a
  `search_response.output.json` file, generated into the `SearchResponse`
  type and passed as the explicit `OutputSchema`, with a parity test against
  today's inferred schema. It is last in the adoption order below, because
  the type is shared.

### Scope and adoption order

Owner ruling, 2026-12-22: "also shift duckduckgo i want all search tools to
be schema driven. not just news. full tooling refactor. let's make that mcp
server fly." Owner rulings on the shared generator, the same day, as put to
the owner: it lives in a new dedicated module ("New dedicated module
(Recommended)"), does both directions, schema to Go and Go struct to schema
("Both directions (Recommended)"), and replaces runtime reflection
(`google/jsonschema-go` and `invopop/jsonschema`) "repo by repo (Recommended)".
`magic-cli-remote`'s `wiregen.py` is left alone. The fleet survey behind
those answers is a fleet generator survey of 2026-12-22, kept outside this
repository; this record uses only its findings that the generator in `acp-go-sdk2` is the richest base and that the
reflection libraries are runtime dependencies of go-mcp-lib, this
repository and gobble.

This record names one new dependency: **the shared generator module,
`github.com/maccavelli/go-schemagen`**, decided by its own
`0001-MADR-shared-go-stdlib-schema-generator.md`. This server is its third
adoption, after acp-go-sdk2 and go-mcp-lib (that record's adoption order,
items 1 to 3). The schema phases wait for go-schemagen's adoption by go-mcp-lib
(its adoption 2) and for the go-mcp-lib cache-key release (row P3); see row X5.
Adoption order, one phase each in a PLAN:

1. News: `search_news` and the Bing News provider, with the generated news
   input (the worked example above). The provider phases do not wait for the
   module; the schema phase does.
2. The other two `Input` tools, `search_web` and `search_books`, which share
   a schema with news apart from the file name.
3. `search_images` and `search_videos` (`MediaInput`).
4. `fetch_url`.
5. The shared `SearchResponse` output schema.
6. Delete the reflection helpers in `internal/util/schema.go`, and with them
   the `jsonschema-go` import if nothing else in this repository uses it.
   go-mcp-lib keeps its own (it is the library's dependency, not this
   repository's).
7. `get_internal_logs` stays as it is: its schema is defined by the fleet
   diagnostics library, which this repository does not own. It is
   out of scope here, row X2.

### Performance (the "fly" driver)

* The baseline above is the starting point. Benchmarks are committed in this
  repository under `internal/handler` with the first schema phase, and the
  figures above are the numbers to beat or hold.
* This record's own change removes run-time reflection, so the benchmark it
  can move is derivation (7 µs, 57 allocations per tool, 43 µs per start)
  and, a little, registration. It cannot move per-call cost, which is
  go-mcp-lib's (row P3).
* Row P1 holds every phase to no regression, row P2 sets what this
  repository's own code must reach, and row P3 is decided: the per-call cost
  lives in go-mcp-lib, a record there caches the key, and this repository
  adopts that release (phase 5 of the phase list).

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| B1 | The Bing News request | decided: `GET https://www.bing.com/news/search` with `q` (the phrase-stripped query), `format=rss`, `setlang=en-US`, `sortby=date`; no other parameter; the freshness phrases (`df`) are not forwarded; a stable `mcp-server-duckduckgo/<version>` User-Agent | `TestBingNewsRequestShape` | forward `df` as a parameter Bing was not probed with; send the rotated browser User-Agent |
| B2 | Order of Bing's items | decided: Bing's order is not newest-first (probe: `pubDate` not monotone in 2 of 2 feeds, a Jul 24 item among Dec 21 and 22), so rows are stably sorted by `pubDate`, newest first; unparsable dates, and dates more than 1 h after the engine's clock (an injectable clock; exactly 1 h is accepted), sort last in Bing's order; sort precedes de-duplication and slicing | `TestBingNewsSortsNewestFirst` (fixture: the probe's `economy` order), `TestBingNewsFutureDateSortsLast` (59 min, 61 min, a year ahead) | trust `sortby=date`; sort oldest first; unstable sort; let a far-future date sort first |
| B3 | Item count | decided: Bing gave 9 and 12 items; no count parameter is sent or relied on; the tool returns what Bing gave, at most `max_results` after the sort and de-duplication, and fewer is not an error | `TestBingNewsFewerThanMaxResults` | pad or loop to reach `max_results`; error on fewer |
| B4 | Field mapping | decided: per the mapping table in "Provider wiring": `title`, unwrapped `link`, `News:Source`, `pubDate` in RFC 1123 (`GMT`) or RFC 1123Z (numeric zone) to RFC 3339 UTC, trimmed `description`; the `News:Image*` fields are dropped; an unparsable `pubDate`, or one more than 1 h in the future, keeps the row with an empty `date`; a row with no title is dropped | `TestBingNewsRowMapping` (fixture: `economy.xml`), `TestBingNewsParsesBothDateFormats` (`Tue, 22 Dec 2026 08:46:00 GMT` and `Tue, 22 Dec 2026 08:46:00 +0000`, plus a `-0500` zone), `TestBingNewsFutureDateIsEmpty` | copy `pubDate` raw; map the http `News:Image` into `ImageURL`; parse only the `GMT` form |
| B5 | Redirect link (`apiclick`) | decided: unwrapped from the single `url=` value by the rule in "Provider wiring"; the result must be `https` with a host, no user-info, no control characters, at most 2 048 bytes; the wrapper host and the target host are compared in lower case (trailing dot removed); a target whose host is `bing.com`, `msn.com` or a subdomain of either, or that is itself an `apiclick` URL, is refused, as is a double-encoded target; a fragment in the target is removed; the wrapper is never emitted or fetched | `TestBingNewsUnwrap` (table: valid lower-case-hex link, `http` target, `javascript:`, `data:`, two `url=`, no `url=`, non-Bing host, relative, over-long, user-info, upper-case `WWW.BING.COM` wrapper host, target on `bing.com`, `www.msn.com` and `MSN.COM.`, nested `apiclick` target, double-encoded target, target with a fragment, wrapper link with a fragment) | return the `apiclick` link; accept an `http` target; follow the redirect; compare hosts case-sensitively; accept a `bing.com` target |
| B6 | Response is not an RSS feed (HTTP 200 whose body is HTML under an XML `Content-Type`, as the empty query was, or any body that is not `rss`/`channel`) | decided: a body that `detectBingChallenge` (`internal/engine/captcha.go:56-61`) recognises is `ErrCAPTCHADetected`, checked first; health is recorded on "Bing News" only, with **no** `recordCAPTCHA` call and no user-agent blacklisting (`internal/engine/client.go:43-45` blacklists the UA served, and news sends a stable one); the bing.com cooldown starts (row B21). Any other non-feed body is `ErrBingNewsFormat` carrying the first 200 characters, whitespace-collapsed; never zero results; `Content-Type` is not trusted | `TestBingNewsHTMLBodyIsFormatError` (fixture: the head of `empty.xml`), `TestBingNewsChallengeIsCaptchaError` (a challenge fixture: `errors.Is(err, ErrCAPTCHADetected)`, "Bing News" health failure recorded, no `recordCAPTCHA` call, UA store untouched) | gate only on `Content-Type`; decode failure returns zero rows; call `recordCAPTCHA("Bing", …)` from news, which would blacklist a UA and charge web's health key |
| B7 | Valid empty feed (no coverage, odd or non-ASCII query; probe: 200, `rss` and `channel`, no `item`) | decided: an empty success; with DuckDuckGo also empty, the call fails as today with a no-results error naming both providers | `TestBingNewsEmptyFeedIsEmpty` (fixtures: `odd.xml`, `long.xml`), `TestNewsBothEmptyIsError` | treat an empty feed as a format error; return `results: []` as success when both are empty |
| B8 | Size and redirect caps | decided: the body is read through a 1 MiB limit (the probe's feeds were 1 to 12 KB, the HTML page 256 KB), and a body over the limit is `ErrBingNewsFormat`; at most 100 items are read; the request has at most 3 redirects, each to `https` on `www.bing.com` or `bing.com`, else the call fails with `ErrBingNewsUnavailable` | `TestBingNewsBodyCap`, `TestBingNewsRedirectCap` | read to the 10 MiB web limit; follow 10 redirects to any host |
| B9 | XML parsing | decided: stdlib `encoding/xml`, strict, matching by element local name (the `News` namespace URI is the request URL and differs per query); no DTD or custom-entity expansion, which the package does not do; a malformed document is `ErrBingNewsFormat` | `TestBingNewsParsesNamespaceByLocalName` (two fixtures with different namespace URIs) | match the namespace URI of one probe; add a third-party XML or RSS parser |
| B10 | Failure mode of an unofficial endpoint | decided: never an empty success. Status other than 200: `ErrBingNewsUnavailable` with the status; timeout: `ErrBingNewsUnavailable`; not a feed: B6; items present but none survives mapping (no titles, or all fail the unwrap): `ErrBingNewsFormat` naming the item count and drop reasons; a health failure is recorded for each | `TestBingNewsStatusErrors` (403, 429, 503), `TestBingNewsAllItemsDroppedIsFormatError` (fixture: renamed `title` and `link` elements) | return empty when no row survives; map 429 to empty |
| B11 | The unofficial endpoint's risk, accepted by the owner's choice | decided 2026-12-22 (owner choice, "Bing News RSS (Recommended)"): a format change is detected by `TestLiveBingNewsRSS` (`live` tag, at most one request a minute, never in `go test ./...`), which asserts the root `rss`, at least one item, the five `News:` field names, the `apiclick` form with an `https` `url=`, and the HTML answer to an empty query; and by B10 at run time | `TestLiveBingNewsRSS` | no live test; a live test that skips on any error |
| B12 | Rate posture | decided: Bing publishes no limit and the server has none for Bing today; one request per fallback call, no retry, no gate, no cache; the brakes are provider health on "Bing News" (three failures, one hour) and the one shared bing.com cooldown of row B21 (amended 2026-12-22; this row said "no cooldown"); the cites are `internal/engine/bing_web.go:19-71` and `internal/store/health.go:11-20` | `TestBingNewsOneRequestPerCall`, `TestBingNewsFailuresTripHealth` | retry after a 429; add a gate here |
| B13 | Attribution | decided: each row's `source` is the publisher (`News:Source`); `endpoint` is `Bing News`; the response `summary` (`internal/handler/search/tools.go:95-98`) ends with `(news via Bing News)` in the `json` and `structured` formats; `ToMarkdown` (`internal/models/models.go:82-107`) prints neither `summary` nor `endpoint` today, so it gains a final line `(news via <endpoint>)` whenever `endpoint` is set, for DuckDuckGo news too. This changes the markdown output decided by `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`, which this record amends for news; non-news markdown is unchanged. The earlier claim that the attribution reaches every format was wrong for markdown | `TestNewsBingEndpointAndAttribution` (json, structured, markdown), `TestToMarkdownAttributionLine` (endpoint set, endpoint empty), the existing 0015 markdown tests re-pinned | keep the hard-coded `DuckDuckGo`; drop the source; attribute only in `summary` |
| B14 | Client and headers shared with the Bing web scraper | decided: one connection pool and transport (`e.Client`, `internal/engine/client.go:57-81`); a shallow copy carries the news `CheckRedirect` and timeout (B8, B-BUD) and `Jar = nil`, so Bing News never reads or writes the BuntDB cookie jar (`internal/engine/client.go:58`, `:77`) and cannot share or link a cookie identity (`MUID` and the rest) with web or image search. The review's live probe of the news endpoint answered with 9 `Set-Cookie` headers on `.bing.com` (`MUID`, `MUIDB`, `_EDGE_S`, `_EDGE_V`, `SRCHD`, `SRCHUID`, `SRCHUSR`, `SRCHHPGUSR`, `_SS`), so the risk is real; the web and image functions keep the jar and are otherwise untouched | `TestBingNewsDoesNotMutateSharedClient`, `TestBingNewsClientHasNoJar`, `TestBingNewsStoresNoCookies` (a server that sets cookies; the store holds none afterwards and the next web request carries none from news) | set `CheckRedirect` on `e.Client` itself; reuse the shared jar for news |
| B15 | DuckDuckGo returns zero rows, errors, is served a CAPTCHA, fails VQD, or is skipped as unhealthy | decided: Bing News is called, with a timeout of the smaller of 10 s and the caller's remaining time (row B-BUD). DuckDuckGo's own 15 s deadline expiring counts as a DuckDuckGo failure and falls through to Bing. When DuckDuckGo and Bing News are both unhealthy, both are tried in sequence, DuckDuckGo then Bing, as `filterHealthyProviders` does today (`internal/engine/runner.go:42-45`); one unhealthy provider is skipped | `TestNewsDDGEmptyFallsBackToBing`, `TestNewsDDGErrorFallsBackToBing`, `TestNewsDDGUnhealthySkipsToBing`, `TestNewsBothUnhealthyTriesBoth`, `TestNewsDDGDeadlineFallsToBing` | return DuckDuckGo's empty result or error; return an error without calling either when both are unhealthy |
| B16 | DuckDuckGo returns at least one row | decided: Bing News is not called; `endpoint` is `DuckDuckGo` | `TestNewsDDGRowsSkipBing` | call Bing as well |
| B17 | Both providers fail | decided: a tool error that names both outcomes, for example `news search failed: duckduckgo: …; bing news: …`, built with `errors.Join` so that `errors.Is` finds the Bing sentinels | `TestNewsBothFailNamesBoth` | return only the last error |
| B18 | Cancellation of the caller's context before, during or after the DuckDuckGo leg, or during the Bing request | decided: after the DuckDuckGo leg returns, the engine checks the caller's (parent) context. A parent cancel, before, during or after the DuckDuckGo leg, returns `ctx.Err()`, never calls Bing, and records no health for either provider. A parent deadline that expires is the same. DuckDuckGo's own 15 s deadline is not a parent cancel (row B15) | `TestNewsCancelRecordsNoFailure`, `TestNewsParentCancelDuringDDGSkipsBing` (Bing server counts zero requests), `TestNewsParentCancelRecordsNoHealth` | record a health failure; call Bing after a parent cancel |
| B19 | Concurrent news calls | decided: each sends its own request. The only shared state is provider health, which the store already serialises, and the bing.com cooldown of row B21, which is mutex-guarded | `TestNewsConcurrentCallsRace` (`-race -count=50`), `TestBingCooldownRace` (`-race -count=50`) | add a shared mutable gate; an unguarded cooldown |
| B20 | A provider returns zero rows with no error (review case B7/B12) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): for news only, an empty result is neutral for provider health: neither `RecordFailure` nor `RecordSuccess`. Today `recordProviderResult` counts zero rows as a failure (`internal/engine/runner.go:49-55`), so three empty feeds would disable Bing News for an hour. `NewsSearch` stops using `runProviders` and records health itself for "DuckDuckGo News" and "Bing News": an error is a failure, rows are a success, empty is neither. `recordProviderResult` is unchanged for web, images and videos | `TestNewsEmptyResultIsHealthNeutral` (three empty feeds, `IsHealthy("Bing News")` stays true), `TestWebEmptyStillCountsAsFailure` (web behaviour unchanged) | change `recordProviderResult` for every tool; count empty as a success |
| B21 | A 403, a 429 or a challenge page from any bing.com use: news, the web last resort, or images (review case B12/B19) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): one shared bing.com cooldown, in memory, owned by `SearchEngine` (`bingCooldown`, `internal/engine/bing_cooldown.go`, mutex and injectable clock). Its length is escalating, as the owner ruled on 2026-12-22 ("Escalating 5 min to 1 h (Recommended)"), replacing an editor's fill of `store.HealthTTL`'s one hour. The first block lasts 5 minutes and each repeat block while cooling doubles it, capped at 1 hour. A clean call after expiry resets the step to 5 minutes. A `Retry-After` header on the 403 or 429 is honoured when it is longer than the current step, still capped at 1 hour. `BingNewsSearch`, `BingWebSearch` and `BingImageSearch` start it on 403, 429 or `detectBingChallenge`, and return an unavailable error without a request while it runs, recording no health failure for a skipped call. A timeout, a cancel or another status does not start it. The 403, 429 and challenge triggers in `BingWebSearch` and `BingImageSearch` are the only change to those functions | `TestBingCooldownSharedAcrossNewsWebImages` (a 429 to news makes web and image return without a request, and the reverse), `TestBingCooldownTripsOn403429Challenge`, `TestBingCooldownIgnoresTimeoutAndCancel`, `TestBingCooldownExpires` (fake clock), `TestBingCooldownEscalatesAndResets` (5, 10, 20, 40, 60, 60 minutes, then 5 after a clean call), `TestBingCooldownHonoursRetryAfter` (longer than the step, capped at 1 hour), `TestBingCooldownRace` (`-race -count=50`) | one cooldown per function, so news load can get web blocked; start it on a timeout; a fixed one-hour length with no escalation |
| B22 | The same article URL appears twice in one feed, or in DuckDuckGo's rows (review case B16) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): URL de-duplication is kept, keyed on the final unwrapped `url` as `NewsSearch` does today (`internal/engine/news.go:42-44`, through `appendDedupedResults`, `internal/engine/runner.go:57-76`), after the sort and before slicing to `max_results`; the first, newest, row wins | `TestNewsDedupesByURL` (two items that unwrap to one URL, and one DuckDuckGo duplicate) | drop de-duplication; de-duplicate on the wrapper link |
| B-BUD | Time budget for one news call; supersedes row O3 | decided 2026-12-22 (owner choice, "25 s (Recommended)"): DuckDuckGo keeps 15 s, then Bing News gets a request timeout of the smaller of 10 s and the time left on the caller's context (amended 2026-12-22, owner: "Accept all twelve (Recommended)"; this row, "Provider wiring" and row B15 now agree); no gate wait; the worst-case news call is 25 s. Options kept under "Open owner questions" as considered | `TestNewsBudget`, `TestNewsBingTimeoutIsMinOfTenAndParentRemaining` (parent with 3 s left gives a Bing deadline near 3 s; with 60 s left, 10 s) | keep 45 s; give Bing more than 10 s; ignore the parent's remaining time |
| B-TERMS | The feed's own notice limits use to "an RSS aggregator for your personal, non-commercial use" and asks for written permission otherwise | decided 2026-12-22 (owner choice, "Accept and document (Recommended)"): the notice and the endpoint's unofficial status are recorded in the repository guide row that `docs/guides/mcp-tools.md` holds for news; the attribution "(news via Bing News)" is kept (row B13); the risk sits with the owner, as this is the owner's personal tool | documentation row, checked at review | ship without naming the notice; drop the attribution |
| R-INT, R-CD, R-EXT, O3a | GDELT rate rows (interval, cooldown, extension) and the GDELT request timeout | superseded 2026-12-22: GDELT was rejected by the owner, so these rows and their options are withdrawn. Their evidence is kept in "Rejected provider: GDELT DOC 2.0" | none | — |
| O2 | GDELT query defaults (`sourcelang`, `sort`) | superseded 2026-12-22 with GDELT. English comes from `setlang=en-US`; ordering is row B2 | none | — |
| O3 | News call budget of 45 s for DuckDuckGo plus GDELT | superseded 2026-12-22 by row B-BUD, whose owner choice "25 s (Recommended)" replaces the 45 s | none | — |
| N1 to N24, N32 | The GDELT rows (429, cooldown, gate, cache, singleflight, `maxrecords`, `timespan`, GDELT normalization) | withdrawn 2026-12-22 with GDELT; the IDs are not reused. Their live equivalents are rows B1 to B19 | none | — |
| N25 | Query empty after the freshness phrases are removed, or whitespace only | decided: unchanged, an error before any request to either provider | existing `testNewsEmptyQuery`, `TestHandleWhitespaceQueryRejected`, both kept | call either provider with an empty query |
| N26 | Google news leg | decided: removed from `NewsSearch`, the description and the guide; `fallback_google_news` and the `tbm=nws` fixture are deleted; `GoogleSearch` stays for web, images and videos | `TestNewsNeverCallsGoogle` | leave the Google provider in the list |
| N27 | Listed `search_news` input schema, against go-schemagen's default tool profile, which refuses `minimum`, `maximum` and `default` (go-schemagen `0001-MADR-shared-go-stdlib-schema-generator.md`, rows S24 and S25; its profile table around :315 to :320 and :387) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): the published schema is the schema go-schemagen emits from `search_news.input.json`, not the embedded source file and not the `50f4bb3` dump. The baseline fixture is re-captured from that emitted schema (phase list, step 5). The only deltas from the `50f4bb3` dump are: `max_results` loses `minimum`, `maximum` and `default`, and its description states "1 to 50, default 5"; `session_id` `type` is `["string", "null"]` (`[T, "null"]`, row S28 of go-schemagen 0001) where today's dump has `["null", "string"]`; and nothing else, `additionalProperties: false`, `required`, `minLength`, the `format` enum and every description otherwise unchanged | `TestSearchNewsSchemaParity` (emitted schema equals the re-captured fixture), `TestSearchNewsSchemaDeltaFromBaseline` (the emitted schema equals the `50f4bb3` dump after applying exactly the three deltas above) | drop `additionalProperties: false` from the file; accept any delta the test does not list; compare to the embedded source file instead of the emitted schema |
| N28 | One argument object judged by the wire validator and by `Validate()` | decided: both accept, or both reject at the same pointer and keyword, over a table of valid, boundary and invalid argument objects, except for the handler-only `max_results` bounds (row N33): the wire validator accepts any integer there, and `Validate()` or the handler refuses a value outside 1 to 50, a listed difference the table marks | `TestSearchNewsValidatorConformance` | make `Validate()` count `minLength` in bytes |
| N29 | Schema file uses a keyword outside the generator profile (for example `minimum`) | decided: go-schemagen exits non-zero naming the tool, the pointer and the keyword; no output written. The engine's own case lives in go-schemagen's tests (its row S25); this repository pins that it is wired | `TestSchemaFileWithRefusedKeywordFailsGenerate` (runs the pinned go-schemagen command on a temp copy of the schema file with `minimum` added; non-zero exit, message names the pointer and keyword) | ignore unknown keywords; copy the engine's test here |
| N30 | Committed generated file differs from the generator's output | decided: the pinned go-schemagen command's check mode exits non-zero with a diff, and `make verify` fails. The mode's own test, `TestCheckModeDetectsDrift`, lives in go-schemagen | `TestGeneratedFilesUpToDate` (here; fails on a one-byte edit of a generated file in a scratch copy) | the check exits 0 on drift |
| N31 | `session_id` property drifts from the fleet `BaseInput`. `util.UniversalBaseInput` is an alias of `diagnostics.BaseInput` (`internal/util/mcp_helpers.go:6`) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): **rewritten, not kept as an exception**. P2 and phase 10 remove this repository's `jsonschema-go` import, so a test that reflects `diagnostics.BaseInput` through `jsonschema-go` would keep it alive. The test instead reads the `session_id` field of `diagnostics.BaseInput` with the standard library's `reflect` (its JSON tag, its pointer-to-string type and its description tag), and compares them with the schema file's `session_id` property: name, `[T, "null"]` type and description. A fleet change still fails the build, and no schema library is imported. `get_internal_logs` stays out of scope (row X2), since only the shared field is compared | `TestSearchNewsSessionIDMatchesFleet` (stdlib `reflect`; no `jsonschema-go` import in the test or the package) | hard-code the property in the test; keep a `jsonschema-go` import for the test |
| N33 | `max_results` bounds, with `minimum`, `maximum` and `default` refused by the profile (row N27) | decided 2026-12-22 (owner: "Accept all twelve (Recommended)"): the handler enforces 1 to 50 and applies the default 5, and the tool description states "1 to 50, default 5". The wire validator no longer refuses 0 or 99, so the handler returns an error result naming `max_results` for a value outside 1 to 50; the set of accepted calls is unchanged | `TestMaxResultsBoundsEnforcedInHandler` (0, 1, 50, 51, 99 and absent), `TestToolDescriptionStatesMaxResultsBounds` | enforce nothing; drop the description sentence; re-add `minimum` and `maximum` to the file |
| O1 | Generator language | decided 2026-12-22 (owner ruling): Go, standard library only, run through `go generate`, as the fleet's other generators are. Python is not used for the generator. Where it lives is rows O1b, G1 and G4 | `TestGeneratedFilesUpToDate`; the generator package's imports are standard library only (`TestSchemagenStdlibOnly`, in the module that holds it) | write the generator in Python; import a third-party package |
| O1b | The generator's base | decided 2026-12-22 (owner ruling, second part of O1): "make the go-acp-sdk2 schema generator the canonical base for any schema generator if at all possible. reuse code. it's a good thing." The news generator is built on acp-go-sdk2's generator, not written afresh. Row G1 decided route (b): the generator is go-schemagen's, and this repository carries no generator code | `TestSchemagenUsesSharedBase` (`go.mod` requires `github.com/maccavelli/go-schemagen` at an exact version with no `replace`, and the repository holds no `cmd/schemagen`) | write a fresh generator |
| G1 | Reuse route: (a) import acp-go-sdk2's generator as a library, (b) extract a shared generator module, (c) copy with provenance and a sync check | decided 2026-12-22 by go-schemagen (github.com/maccavelli/go-schemagen) `0001-MADR-shared-go-stdlib-schema-generator.md`, accepted 2026-12-22: route (b), a new dedicated module, the shared Go-stdlib generator in both directions, replacing runtime reflection repo by repo, with duckduckgo as its first runtime adopter. Routes (a) and (c) are kept under "Reuse routes for the generator base" as considered | none beyond that record's own tests | — |
| G4 | The owner's stated goal for the shared generator | decided 2026-12-22 (owner ruling): "yeah if we can have a shared, go stdlib, highly effecient and optimized schema generator to share across codebases that would be amazing." One Go stdlib generator, imported by acp-go-sdk2, gobble and duckduckgo. The shared generator has its own record, drafted separately. This record's scope is the Bing News fallback and the schema-driven refactor of every tool (row X1): it names that dependency and how this server adopts it (the schema phases of its PLAN wait for the shared generator's first release and the adoptions in row X5; the news provider and benchmark phases do not) | the shared record's own tests; here `TestGeneratedFilesUpToDate` | grow the shared generator inside this record |
| G2 | The owner's wider goal | decided 2026-12-22 (owner ruling): this record is the start of a fleet direction: every fleet schema generator shares the acp-go-sdk2 base. The route chosen in G1 must not close that off | the route's own record in each affected repository | a news-only generator no other tool can reuse |
| G3 | Convergence of duckduckgo, gobble and acp-go-sdk2 on one generator base | decided 2026-12-22 by go-schemagen (github.com/maccavelli/go-schemagen) `0001-MADR-shared-go-stdlib-schema-generator.md`, accepted 2026-12-22: one shared module that all three import (the option that record accepts). Options 2 and 3 are kept under "Gobble's generators, assessed" as considered | none beyond that record's own tests | — |
| X1 | Scope of the schema-driven refactor | decided 2026-12-22 (owner ruling): "also shift duckduckgo i want all search tools to be schema driven. not just news. full tooling refactor. let's make that mcp server fly." Every tool this repository registers moves to a generated input, and the shared `SearchResponse` output schema is generated too, in the adoption order of "Scope and adoption order" | `TestToolSchemaParity` (below) for each tool as it moves | stop after news |
| X2 | `get_internal_logs` | out of scope: its schema is defined by the fleet diagnostics library (`diagnostics.RegisterTool`), which this repository does not own. A change belongs in that library's own record | — | — |
| X3 | Listed `inputSchema` of each moved tool | decided, amended 2026-12-22 (owner: "Accept all twelve (Recommended)"): canonical-JSON equal to the schema go-schemagen emits for that tool's file under its default tool profile, apart from `$schema`, not to the embedded source file. The fixture is re-captured from the emitted schema; the `50f4bb3` dumps stay committed as history, and each tool's allowed deltas from them are listed as in row N27 (`minimum`, `maximum` and `default` removed with the bound stated in the description and enforced in the handler; `[T, "null"]` type order). `search_web`, `search_books` and `search_news` are one schema, `search_images` and `search_videos` another (no `fetch_content`), `fetch_url` a third | `TestToolSchemaParity` (table over all six tools, against the re-captured fixtures), `TestToolSchemaDeltaFromBaseline` (table over the `50f4bb3` dumps) | drop `additionalProperties: false`; add `fetch_content` to the media schema; compare to the embedded source file |
| X4 | Output schema of the five search and media tools | decided, amended 2026-12-22: the generated `search_response.output.json` is canonical-JSON equal to the output schema as inferred on the go-mcp-lib release that carries row P3's cache-key fix and go-schemagen's adoption 2 (its reflector, row S34). That release changes how go-mcp-lib infers schemas, so the baseline is re-dumped on it, not taken from `50f4bb3`, and is committed as a fixture under a named profile: go-schemagen's default tool profile (row S24 of its record). Every non-error result still validates against it | `TestSearchResponseSchemaParity` (against that fixture), `TestSearchResponseResultsValidate` | change a field's type; keep the `50f4bb3` inference as the baseline; commit the fixture with no profile named |
| X5 | Generator dependency before the shared module exists | decided, amended 2026-12-22 (owner: "Accept all twelve (Recommended)"): phases 5 to 10 of the phase list are gated on two things: go-schemagen 0001's adoption 2, in which go-mcp-lib adopts go-schemagen (so `AddTool` infers through go-schemagen's reflector and `mcp/schema.go` drops `google/jsonschema-go`), and the go-mcp-lib cache-key release of row P3. One go-mcp-lib release may carry both. The news provider and benchmark phases (2 to 4) do not wait. Phase 5 begins with a step that bumps go-mcp-lib to the release carrying both and re-runs the baseline benchmarks | PLAN ordering; phase 5's `go.mod` check (the exact go-mcp-lib version, and `git grep` finds no `replace`) | build a private generator here; start phase 5 on go-mcp-lib v0.2.0 |
| P1 | No-regression gate | decided: from the first schema phase, the benchmarks in the baseline table are committed and run with `benchstat`; no phase may raise ns/op, B/op or allocs/op of any of them by more than 10 percent over the baseline unless the PLAN records the reason | `make bench-check` (a script comparing a committed baseline file) | a gate that never fails; baseline regenerated in the same change |
| P2 | Own-code cost targets | decided: after the last tool has moved, this repository's own code derives no schema at run time: zero reflection calls and zero allocations in tool registration for schema derivation, and `BenchmarkSchemaDerive` is deleted because the function is | `TestNoRuntimeSchemaReflection` (the package imports no reflection library) | keep `util.SearchInputSchema` |
| P3 | The per-call cost in go-mcp-lib: about 5 to 6.5 ms and 6 to 8 MB per `tools/call`, 86 percent of bytes in `cacheKey` re-marshalling the protocol schema | decided 2026-12-22 (owner, verbatim: "go-mcp-lib record to cache the key (Recommended)"): the fix belongs in go-mcp-lib, under a record of its own there that computes the validation cache key once rather than per message, measured with this record's baseline benchmarks. This record names that go-mcp-lib record as a dependency and adopts the release that carries it, in a named PLAN step: phase 5 opens by bumping go-mcp-lib to that release (row X5); no workaround is built here. Targets for `tools/call`, `tools/list` and start-up are set in this record's PLAN once that go-mcp-lib release is measured | the PLAN's benchmark phase re-runs the baseline suite on the go-mcp-lib release with the fix | — |

### Owner rulings, 2026-12-22

* O1, the generator's language. The owner's words: "what do you mean option 2
  is an exception to a fleet python rule, the other schema generators in the
  fleet are go stdlib. why the hell would i want it python? option 2 should be
  the stlib for any generator as it is in acp-go-sdk2 etc." The ruling: the
  generator is Go, standard library only, run through `go generate`. The
  owner then added, as the second part of O1: "make the go-acp-sdk2 schema
  generator the canonical base for any schema generator if at all possible.
  reuse code. it's a good thing." The generator is therefore built on
  acp-go-sdk2's, by a route the owner picks in row G1. An
  earlier draft of this record called that option a departure from the
  fleet's Python rule, and recommended Python. That framing was wrong. The
  Python rule covers scripts and tooling, not generators, and this record no
  longer carries it.
* O2, GDELT's query defaults. The owner chose "English, newest first
  (Recommended)". **Superseded** with GDELT, below.
* O3, the time budget. The owner chose "45 s total (Recommended)" for
  DuckDuckGo plus GDELT. **Superseded** on 2026-12-22 by row B-BUD: the owner
  chose "25 s (Recommended)".
* B-TERMS, the feed's usage notice, 2026-12-22. The owner chose "Accept and
  document (Recommended)". Row B-TERMS records the notice and the unofficial
  status in the guide; the attribution stays; the risk is the owner's.
* G1 and G3, the reuse route and convergence, 2026-12-22. Decided by
  go-schemagen (github.com/maccavelli/go-schemagen)
  `0001-MADR-shared-go-stdlib-schema-generator.md`, accepted 2026-12-22. Rows
  G1 and G3 point there.
* Rate limit. The owner chose "Measure before deciding (Recommended)". The
  two probes measured it and were inconclusive. **Superseded** with GDELT.
* The news provider. After the second probe (15 of 18 refused) the owner
  said: "Im starting to dislike gdelt what other options are there". Offered
  Bing News RSS, the Brave Search API, and Bing RSS then Brave, the owner
  chose "Bing News RSS (Recommended)". GDELT is rejected and Bing News RSS
  replaces it. Brave and Currents are considered, not chosen.

### Open owner questions

Both rows below are decided (2026-12-22); the options are kept as considered.
The chosen option is named under each.

**B-BUD. The time budget for one news call. Decided: "25 s (Recommended)".**
Bing answered in 0.37 to 0.91 s over six probes. The owner's 45 s was sized
for GDELT's 11 to 27 s.

* **Option 1: 25 s in total (recommended).** DuckDuckGo keeps its 15 s;
  Bing gets a 10 s request timeout, about ten times the slowest probe; no gate
  wait. Cost: this lowers the owner's 45 s ruling, and a Bing answer slower
  than 10 s is lost. The worst-case call is 25 s, not 45 s.
* **Option 2: keep 45 s.** DuckDuckGo 15 s, Bing 25 s timeout and 5 s of
  slack. Cost: the worst case stays three times today's 15 s, with no
  evidence that Bing needs it, and a hung Bing holds a caller for 25 s.
* **Option 3: 15 s in total.** DuckDuckGo 10 s and Bing 5 s. Cost: it cuts
  DuckDuckGo's current 15 s timeout by a third, which changes today's
  behaviour for every news call, not only the fallback.

**B-TERMS. The feed's usage notice. Decided: "Accept and document (Recommended)".**
Every answer carries a notice that limits use to an RSS aggregator "for your
personal, non-commercial use".

* **Option 1: accept, name the notice, and show attribution (recommended).**
  Keep Bing News RSS as chosen, put the notice and the unofficial status in
  `docs/guides/mcp-tools.md`, and keep row B13's attribution. Cost: the
  repository relies on an endpoint whose terms it may not meet, and the
  repository cannot settle that; the risk is the owner's.
* **Option 2: ship it off by default.** The Bing fallback runs only when an
  environment setting enables it; the default news fallback is none, so a
  DuckDuckGo failure returns the DuckDuckGo error. Cost: a setting to
  document and test, and default news has no fallback.
* **Option 3: choose the official Brave Search API instead.** Cost: a card,
  a key to store and configure, a new row set, and a $5 monthly credit that
  the owner described as covering an occasional fallback; this reopens the
  choice the owner just made.

### Phases a PLAN would need

For the owner's information; no PLAN is written until the open rows close and
the owner approves. Each phase ends with: no blocker, every row tested, plants
caught.

1. Re-ground this record's cited lines at HEAD, and re-read the alternatives
   research pages, recording their URLs.
2. Benchmarks and the no-regression gate (rows P1, P2): commit the baseline
   benchmarks, including one that separates argument validation from
   protocol cost.
3. The Bing News provider: request, XML parse, unwrap, normalization, caps,
   typed errors (rows B1 to B14), with the live-tagged test (row B11).
4. `NewsSearch` rewiring, Google removed from news, the budget (row B-BUD),
   the `endpoint` and attribution change, tool description and guide (rows
   B13 to B22, including the shared bing.com cooldown and its change to
   `BingWebSearch` and `BingImageSearch`).
5. Shared generator adoption. First, gate: confirm go-schemagen's adoption 2
   (go-mcp-lib on go-schemagen) and the go-mcp-lib cache-key release (row P3)
   have shipped. Step 5a: bump go-mcp-lib to the release carrying both (exact
   version, no `replace`), re-run the baseline benchmarks and record the
   per-call figures (row P3), and re-dump the output schema under
   go-schemagen's default tool profile as a committed fixture (row X4). Then:
   add the go-schemagen dependency (named in the PLAN with its exact
   version), the generation directive, and the news schema file and generated
   type, with `max_results` bounds enforced in the handler (rows O1, O1b, G1,
   X3, N27, N33).
6. `search_web` and `search_books`.
7. `search_images` and `search_videos`.
8. `fetch_url`.
9. The shared output schema (row X4).
10. Delete the reflection helpers and the `jsonschema-go` import where
    unused (row P2); re-measure against the baseline table.
11. Documentation: `docs/guides/mcp-tools.md`, `docs/README.md`, release
    notes.

Phases 3 and 4 do not depend on the shared module (row X5). Phases 5 to 10
do: they are gated on go-schemagen 0001's adoption 2 and on the go-mcp-lib
cache-key release (row P3), and phase 5 begins by bumping go-mcp-lib for it.
Phase 10's re-measure compares against the figures recorded in step 5a.

## Consequences

* Good, because news no longer scrapes Google, and the fallback is a
  keyless feed that answers in under a second with an excerpt, a publisher
  and a date per row.
* Good, because Bing is called only when DuckDuckGo has nothing, and a format
  change or refusal is a typed error, never an empty answer.
* Good, because one file is the news tool's schema, type and validator, and
  `go-mcp-lib` enforces that same file at the wire.
* Neutral, because one dependency is added: `github.com/maccavelli/go-schemagen`
  (rows G1 and D2), at an exact version with no `replace`, named in the PLAN.
  The news fallback adds none (`encoding/xml` is standard library).
  go-mcp-lib is bumped, not added (row P3). `github.com/google/jsonschema-go`
  leaves this repository's own code at phase 10 (row P2).
* Neutral, because the fallback returns 9 to 12 items, fewer than
  `max_results` can ask for.
* Neutral, because Bing's order is not by date, so the engine re-sorts.
* Bad, because the endpoint is unofficial and undocumented. Bing can change
  or block it without notice. The live test and the typed errors make that
  visible; they do not prevent it.
* Bad, because the feed's notice restricts use to personal, non-commercial
  use. Row B-TERMS accepts that and documents it; the risk is the owner's.
* Bad, because one 403, 429 or challenge from any bing.com use now blocks
  Bing news, web last resort and images together for an hour (row B21). That
  is the price of keeping news load from getting web or image search blocked.
* Bad, because markdown output for every news call gains an attribution line,
  a change to what `0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`
  decided (row B13).
* Bad, because the published `search_news` schema no longer states
  `max_results` 1 to 50 and its default, and the wire validator no longer
  refuses a value outside the range; the handler does (rows N27 and N33).
* Bad, because the redirect links must be unwrapped and every row whose
  link fails the rule is dropped, which can shrink an already short list.
* Bad, because two schema paths coexist, reflected and generated, from the
  first schema phase until the last tool moves.
* Bad, because the schema phases depend on the shared generator module, which
  go-schemagen 0001 decides (accepted 2026-12-22). Until its first release, the
  schema phases wait (row X5); the provider phases do not.
* Neutral, because generating the schemas removes reflection but does not
  speed up calls. The benchmark baseline shows the per-call cost is in
  go-mcp-lib (row P3), so "fly" for calls needs a record there.
* Good, because the committed benchmarks and the no-regression gate give the
  server a measured performance floor it did not have.
* Bad, because `SearchResult` has no field for Bing's image, which is an
  http template URL. Adding one changes the output schema that five tools
  share, which is out of scope here.

### Confirmation

* Every decided row maps to one test in the PLAN. Each new test is first
  seen failing against its plant, in a scratch copy, before it lands.
* The concurrency test (B19) runs with `-race -count=50` on one host before
  its commit, and on Linux in the pre-push run.
* `TestLiveBingNewsRSS`, behind a `live` build tag, re-checks this record's
  probe facts against the real endpoint: the `rss` and `channel` shape, the
  five `News:` field names, the `apiclick` link with an `https` `url=`, the
  `Content-Type`, and the HTML answer to an empty query. It sends at most one
  request per minute and is never part of `go test ./...`. It also logs
  whether the `pubDate` order is newest-first, so a change in row B2's
  premise shows.
* `make verify` runs the generator check (N30) and the benchmark
  no-regression check (row P1).
* The baseline table was produced from a scratch copy; the PLAN's benchmark
  phase re-produces it in this repository, and the numbers there replace
  these as the gate's baseline. `TestToolSchemaParity` reads the schemas
  re-captured from go-schemagen's emitted output (row X3), and
  `TestToolSchemaDeltaFromBaseline` reads the dumps taken at `50f4bb3`; both
  are committed as fixtures.
* At `50f4bb3`, rows B1 to B22, N26 and N27 to N33 fail or have nothing to
  compile against, because the Bing News provider, the generator and the
  schema file do not exist.

## Pros and Cons of the Options

### P1. DuckDuckGo first, Bing News in sequence

* Good, because the unofficial endpoint is used only when DuckDuckGo has
  nothing.
* Good, because the fallback is fast: under a second in the probe.
* Bad, because Bing's rows are fewer (9 to 12) and need unwrapping.

### P2. Bing News first

* Good, because it is fast and carries an excerpt.
* Bad, because every news call would depend on an unofficial endpoint.

### P3. Both at once, merged

* Good, because results come back fastest when both answer.
* Bad, because every call spends a Bing request that DuckDuckGo's answer
  made unnecessary.

### P4. Keep Google

* Good, because nothing changes.
* Bad, because the owner asked for its removal, and the leg scrapes an
  undocumented HTML page with the web selector.

### P5. DuckDuckGo first, GDELT in sequence (rejected)

* Good, because GDELT is a documented, keyless API with citation terms.
* Bad, because the probe got 429 on 15 of 18 requests with no spacing that
  avoided it, answers took 11 to 27 s, and there is no `Retry-After`.

### F1. Bing News RSS

* Good, because it is keyless, fast and carries excerpt, publisher and date.
* Bad, because it is unofficial, undocumented, returns about 9 to 12 items,
  has redirect links to unwrap, and its notice limits use to personal,
  non-commercial use.

### F2. Brave Search API

* Good, because it is official, has a news endpoint, 50 requests per second,
  and a $5 monthly credit covering about 1 000 searches.
* Bad, because it needs a card and a key, which every adopter must supply.

### F3. Currents API

* Good, because 250 free requests a day and commercial use with attribution.
* Bad, because its fields and freshness were not verified, and it needs a key.

### F5. A keyed free-tier news API

* Bad, because NewsAPI.org, GNews, Mediastack and the Guardian's free key
  ban or exclude production or commercial use.

### S1. Schema file, stdlib generator, embedded schema

* Good, because one file feeds the struct, the validator and the wire, and
  the profile can grow one tool at a time.
* Good, because `go-mcp-lib` already enforces explicit draft 2020-12
  schemas.
* Bad, because the repository takes on a generator and its check mode.

### S2. Reflected schema with patches

* Good, because it already works and is tested.
* Bad, because the schema is a by-product of Go tags plus patches in
  `internal/util/schema.go`, the opposite of what the owner asked for.

### S3. Third-party generator

* Good, because `omissis/go-jsonschema` already generates structs whose
  `UnmarshalJSON` checks the schema.
* Bad, because it is a new dependency, which breaks D2. Its supported
  keywords and drafts are its maintainers' choice, and its README does not
  name a draft version.

### S4. Embedded schema, validated at run time, hand-written struct

* Good, because it needs no generator and no new dependency.
* Bad, because the struct and the file are still maintained by hand, so
  every later tool repeats the work and needs its own drift test.

## More Information

### Generator precedent

The fleet's schema generator is acp-go-sdk2's, read on 2026-12-22:

* `acp-go-sdk2`, `cmd/generate/`: a Go program with its own `go.mod` that
  requires nothing outside the standard library. `main.go` takes `-schema`
  and `-out` flags and writes the `*_gen.go` files. Its packages
  `internal/load`, `internal/model`, `internal/emit` and `internal/output`
  read the schema, build a model, render Go and write files.
* Invocation: `cd cmd/generate && go run .`, from the `version` target in
  `acp-go-sdk2`, `Makefile:156-157`. The tree holds no `//go:generate` line
  (`git grep` finds the string only in test fixtures). This record adds the
  directive because the owner asked for `go generate`.
* Drift check: `acp-go-sdk2`, `cmd/generate/main_test.go:46`,
  `TestGeneratedFilesUpToDate`, renders in memory and requires the
  committed files to match byte for byte. This record has both a `-check`
  flag and that test.
* Facts read on 2026-12-22. Module path `github.com/maccavelli/acp-go-sdk2/cmd/generate`
  (its own module, `go 1.27.5`, no requirements); the SDK root is
  `github.com/maccavelli/acp-go-sdk2`. License Apache-2.0 (`LICENSE`).
  Input: JSON Schema draft 2020-12 (`schema/schema.json` declares
  `https://json-schema.org/draft/2020-12/schema`), read by `internal/load`.
  Output: Go types, `Validate` methods (`internal/emit/types.go`
  `emitValidate`), union and dispatch code, and helpers, as `*_gen.go`. It
  embeds no schema bytes. It is about 27 000 lines including tests, in
  `internal/{load,model,emit,output,enginetest,mutate,util}`, and it takes an
  ACP rule table (`model.Protocol`, `internal/model/protocol.go`; `model.ACP`
  in `acp.go`) for what the schema does not express: method dispatch,
  capability gates, patch fields and the unstable manifest.
* **Not importable today.** Every package sits under `cmd/generate/internal/`
  and the root is `package main`, so Go refuses an import from any other
  module. Nothing in it is exported.
* go-shared (`~/gitrepos/go/go-shared`, `fleet/repos.toml` role `tooling`) has
  no `go.mod`; it holds `scripts/`, `tools/` and docs. It cannot host a Go
  package without a new module.
* Difference: acp-go-sdk2's generator is a separate module because its
  output is a public SDK.

### Row P3 options: the per-call cost in go-mcp-lib

* **Option 1: a go-mcp-lib record that caches the key (recommended).** The
  record changes `Adapter.Compile` to compute the cache key once per
  binding pointer, not by re-marshalling the protocol schema on each call,
  and adds its own benchmarks. This repository then sets targets from the
  re-measured numbers. Cost: a record, a release and an adoption in go-mcp-lib
  and then here, and every server on go-mcp-lib benefits. Records:
  a go-mcp-lib MADR and PLAN; a bump here.
* **Option 2: set targets on this repository's own cost only.** P1 and P2
  stand and no per-call target is set. Cost: the server stays at about 6 ms
  and 7 MB a call, so "fly" is not delivered for calls.
* **Option 3: defer and re-measure.** Leave P3 open, re-run the committed
  benchmarks on each go-mcp-lib release, and set per-call targets when a
  release moves the number. Cost: the per-call part of "fly" has no
  target or owner in the meantime. A change here that bypasses or caches
  go-mcp-lib's protocol validation is a workaround, and is not offered.

### Reuse routes for the generator base

Row G1. Each route builds the news generator on acp-go-sdk2's. No code is
written in either repository by this record.

* **(a) Import it from acp-go-sdk2 as a library.**
  acp-go-sdk2 gets a record that splits the protocol-independent engine
  (load, model, `Validate` emission, output with `-check`) from its ACP
  table, and exports it as a public package, for example
  `github.com/maccavelli/acp-go-sdk2/schemagen`. This repository calls it
  from a small `go generate` main with a news profile. Cost: an acp-go-sdk2
  record, a refactor of about 27 000 lines of generator that must keep its
  byte-for-byte output, and a new dependency here,
  `github.com/maccavelli/acp-go-sdk2` (Apache-2.0), which must be checked for
  its transitive requirements against this repository's go.mod before it is
  accepted. Gain: no new repository, one canonical home, and the engine stays
  under its existing tests and mutation gates.
* **(b) Extract a shared generator module (decided, go-schemagen 0001).** A new module, under go-shared's
  fleet role or its own repository, holds the engine. acp-go-sdk2 and this
  repository both import it. Cost: a new module and release process, a record
  in each of three repositories, and acp-go-sdk2's generator rebuilt on it
  with identical output. Gain: the cleanest home for the owner's wider goal,
  with no SDK in a tool's dependency graph. It is what the owner's direction
  in row G4 describes. Route (a) is its fallback if the extraction proves
  too tangled. The shared module's own record, not this one, decides its
  home, name and engine.
* **(c) Copy it here with a provenance note and a sync check.** Copy the
  needed subset into this repository, record the acp-go-sdk2 commit it came
  from, and add a check that fails when the copy differs from that commit's
  files. Cost: a large copy that must be updated by hand, and divergence the
  moment either side changes. Gain: no dependency, and no acp-go-sdk2 change.
  It does not serve G2, because each tool carries its own copy.

A new import of acp-go-sdk2 or of a shared module in this repository is a
dependency under `CLAUDE.md`. Route (b) is decided, so this record's PLAN must
name the go-schemagen module and its version before any import.

### Gobble's generators, assessed

Owner request, 2026-12-22: "there is also a schema generator in gobble. assess
it as well." Read in `gobble-cli` (module `github.com/maccavelli/gobble-cli`,
Apache-2.0) on 2026-12-22. There is no `//go:generate` directive.

* `internal/config/genschema/main.go` (29 lines). Input: Go types, not a
  schema file. `config.Schema()` (`internal/config/schema.go`, 104 lines)
  reflects `Settings` with `jsonschema.For` from `github.com/google/jsonschema-go`
  v0.4.3, then annotates each property from the `Keys` table: description,
  default, enum, minimum and maximum, and an `x-gobble-global-only`
  extension keyword, with draft 2020-12 `$schema`. Output:
  `internal/config/testdata/settings.schema.json`. Invoked by
  `go run ./internal/config/genschema`; checked by a test in
  `internal/config/schema_test.go` that fails when the committed schema is
  stale.
* `internal/config/genminion/main.go` (57 lines). Input: `config.Defaults()`.
  Output: `acpserver/subagentdefaults_gen.go`, written from a Go source
  template. Invoked by `go run ./internal/config/genminion`; checked by a
  staleness test in the same package.
* Related, not a generator: `mcpclient/schema.go` (388 lines) rewrites an MCP
  tool's input schema at run time when its root is an `anyOf` or `oneOf`
  (`0060-MADR-normalise-root-level-unions-in-mcp-tool-schemas.md` in gobble-cli),
  because xAI's Grok refuses a root union.
* Exportable? No. Every piece is `package main` or under `internal/`, and
  each is bound to gobble's `Keys` table and `Settings` type.
* Overlap: none. Neither copied the other. They share no code and run in
  opposite directions.

| Aspect | acp-go-sdk2 `cmd/generate` | gobble `genschema` and `genminion` |
| :--- | :--- | :--- |
| Direction | JSON Schema in, Go out | Go types and tables in, JSON Schema out (`genschema`); Go defaults in, Go out (`genminion`) |
| Input dialect | Draft 2020-12, read by its own loader | Draft 2020-12 written by `jsonschema-go` reflection; no schema reader |
| Emits | Types, `Validate`, unions, dispatch, helpers; no embedded schema, no MCP `inputSchema` | A schema file for editors; a defaults file; no validators |
| Standard library only | Yes, no requirements | No: `genschema` needs `jsonschema-go` and gobble's `jsonx` |
| Check mode | `TestGeneratedFilesUpToDate`, plus an `output` check and mutation gates | One staleness test each; no check flag |
| Size | about 27 000 lines including tests | 90 lines of generator, 104 of schema code, plus tests |

Features gobble has that acp-go-sdk2's lacks, and whether a shared base
should absorb them:

* Annotating a schema from a key table (default, enum, range, an `x-`
  keyword). A schema-first base needs none of it: the schema file already
  holds those. Do not absorb.
* Emitting a committed schema file. For a schema-first tool the schema is the
  input, so there is nothing to emit. Do not absorb.
* The root-union rewrite for Grok. A generated news schema has no root union,
  but a later tool's might, and `go-mcp-lib` never patches an explicit schema.
  A shared base could offer it as an optional output step. Absorb later, in
  its own record, when a generated schema needs it.

Row G3 is decided by go-schemagen 0001: Option 1 below. The options are kept
as considered.

* **Option 1: one shared module that all three import (decided).** Per
  row G4. The engine is extracted from acp-go-sdk2's generator, with what
  the table above says is worth absorbing. Records: the shared generator's
  own record (to be drafted separately, in the module's repository); one in
  acp-go-sdk2 to rebuild its generator on the module with identical output;
  this record and its PLAN (`0020-MADR-…`, `0020-PLAN-…` here), whose schema
  phase adopts the module; and one in gobble-cli, later, to move its
  settings schema to schema-first on the module. Cost: the most work, and
  this repository's schema phase waits for the module's first release.
  Gain: one engine for the whole fleet, no SDK in any tool's dependency
  graph.
* **Option 2: acp-go-sdk2 exports its engine and the others import it
  (G1 route (a)).** Records: an acp-go-sdk2 record that splits and exports
  the engine, this record and its PLAN, and a later gobble-cli record. Cost:
  every consumer carries the SDK module in its graph, and the SDK's release
  cadence governs the tools. Gain: no new repository.
* **Option 3: this repository only, by copy (G1 route (c)).** Records: this
  record and its PLAN only. Cost: it does not serve the owner's goal, and a
  copied engine drifts from its source.

### Sources

* Bing News RSS: probed directly on 2026-12-22 (six requests; scratch
  evidence `ddg-bing/results.json` and the saved bodies), and the research
  fetch `news-alternatives/bing.xml`. The endpoint has no public
  documentation; the feed's own `copyright` element is the only text.
* Official Bing News Search API retirement, 2025-08-11: Microsoft's
  lifecycle notice, as read in the owner's session on 2026-12-22. The URL was
  not kept; the PLAN's first step records it.
* Alternatives research, read 2026-12-22: the pages of NewsAPI.org, GNews,
  Mediastack, the Guardian Open Platform (saved: `news-alternatives/g.html`),
  the Brave Search API and the Currents API. URLs to be recorded by the PLAN's
  first step.
* GDELT, for the rejected option: DOC 2.0 launch post (2017-06-20):
  <https://blog.gdeltproject.org/gdelt-doc-2-0-api-debuts/>; search window
  update (2018-05-18):
  <https://blog.gdeltproject.org/doc-2-0-updates-1-5-year-searching-and-updated-mobile-interface/>;
  rate limiting and Web NGrams 3.0 (2022-02-28):
  <https://blog.gdeltproject.org/?p=15416>; terms of use:
  <https://www.gdeltproject.org/about.html>; a third-party observation of the
  429 at 25 s spacing (secondary, dated 2026-11-20):
  <https://apiserpent.com/blog/gdelt-vs-google-news-api>.
* `omissis/go-jsonschema` README: <https://github.com/omissis/go-jsonschema>
* `go-mcp-lib` v0.2.0 module source: `mcp/tools.go`, `mcp/schema.go`,
  `mcp/output.go`, `internal/validation/profile.go`
* `github.com/google/jsonschema-go` v0.4.3 module source:
  `jsonschema/resolve.go` and `jsonschema/validate.go`

### Follow-ups outside this record

* Done: the shared generator's record is go-schemagen
  `0001-MADR-shared-go-stdlib-schema-generator.md` (accepted 2026-12-22).
* A go-mcp-lib record for the per-call cost (row P3, Option 1).
* Adding `language` and `source_country` to `SearchResult`: now cheap,
  because the output schema is generated in this record, but a change to
  the wire output, so a record of its own.
* Decide whether to expose `timespan` or `sort` as `search_news` inputs.
* `get_internal_logs` (row X2): a record in the fleet diagnostics library.
