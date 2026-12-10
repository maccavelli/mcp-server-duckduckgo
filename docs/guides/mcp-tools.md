# MCP tools

Task index: [docs/README.md](../README.md).

The server registers seven tools. Search tools share `query`,
`max_results`, and `format`. The schema enforces `max_results` 1-50 with
a default of 5, `query` non-empty, and `format` as the string enum
`json`, `markdown`, `structured`. Invalid values, including `hybrid`, are
tool errors. When a call omits `format`, the handler uses
`DDG_DEFAULT_FORMAT` when set, else `json` (the schema deliberately
carries no `format` default so the environment variable keeps
precedence). An invalid `DDG_DEFAULT_FORMAT` fails start-up.

The declared string `format` enum is the key the gateway reads for
presentation ownership. A tool that declares it owns its presentation;
the gateway forwards `content` and `structuredContent` as received.

All five search tools declare the same `outputSchema`, inferred from
`models.SearchResponse`. Every success puts that flat object in
`structuredContent`:

```json
{"summary": "Found 2 images results for 'gopher'",
 "query": "gopher", "search_type": "images", "endpoint": "DuckDuckGo", "total_count": 2,
 "results": [{"title": "…", "url": "https://page.example/", "media_url": "https://img.example/a.png",
              "thumbnail_url": "https://img.example/t.png", "source": "…"}]}
```

There is no `data` wrapper, no `version`, and no rendering field inside
`structuredContent`. `results_md` is gone. `url` is always the page URL.
`media_url` is omitted when it equals that page URL, so a video whose
media URL is the watch URL does not duplicate it. News, images, and
videos set `endpoint` to `DuckDuckGo`; web and books omit it. Zero hits
return `results: []`, never `null`.

| `format` | `content` | `structuredContent` |
| :--- | :--- | :--- |
| `json` | compact JSON of the `SearchResponse` | the same data |
| `markdown` | markdown rendering of the results | the same data |
| `structured` | empty array, set explicitly | the same data |

Orchestrator telemetry lives in result metadata only. For `structured`,
raw `content` is empty in standalone and orchestrated modes.

Callers that previously sent `hybrid` should send `markdown`: that is the
rendered text plus the same structured data, without a second copy of the
rendering inside the data.

## Fetch outcomes

`search_web`, `search_news`, and `search_books` accept `fetch_content`.
When it is true, each result that has a URL is fetched, and that result
carries `fetch_status`. `fetch_error` is set only with `error`, and the
message is capped at 300 characters. `content` is omitted for `empty` and
`error`.

| `fetch_status` | `content` | `fetch_error` |
| :--- | :--- | :--- |
| `ok` | extracted text | omitted |
| `empty` | omitted | omitted |
| `truncated` | the first 15,000 characters, with no note inside the string | omitted |
| `error` | omitted | the failure message, capped at 300 characters |

When `fetch_content` is false or omitted, neither field is present.

The summary then appends `; content fetched for N of M`. `N` counts
results whose status is `ok` or `truncated`. One recorded summary is
`Found 2 web results for 'x'; content fetched for 1 of 2`.

A markdown result whose status is `truncated` prints
`truncated at 15,000 characters` after the page text. That line is not
part of `content`.

## session_id on a search result

`search_web`, `search_news`, and `search_books` copy a non-empty
`session_id` to the top-level `session_id` of the result and include that
value on the call's log line. An omitted or empty value leaves the field
out of the result.

`fetch_url` includes a non-empty `session_id` on its log line. A success
is extracted text, not a `SearchResponse`, so the value is not a field of
that result.

`search_images` and `search_videos` still accept `session_id` on input and
do not copy it onto the result or the log line. That gap is open.
`internal/handler/media/tools.go` was left unchanged.

`get_internal_logs` uses `session_id` as a log filter. That field is not
the search-result echo.

## search_web

Description, from `internal/handler/search/tools.go`:

```text
[DIRECTIVE: General Internet Discovery] Web search across DuckDuckGo and Google concurrently, with Bing as the fallback when both fail. Returns titles, URLs, and snippets; max_results is 1-50 (default 5). Keywords: web, internet, websites, online, general-search, urls, text, browse
```

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `query` | yes | Search query. Non-empty (`minLength: 1`); whitespace-only is rejected by the handler. |
| `max_results` | no | 1-50, schema `default: 5`. Values outside the range are tool errors. |
| `format` | no | Schema enum: `json`, `markdown`, `structured`. Other values, including `hybrid`, are tool errors. |
| `fetch_content` | no | When true, fetch each result URL and set `fetch_status`. Default false. See [Fetch outcomes](#fetch-outcomes). |
| `session_id` | no | When non-empty, copied to the result's top-level `session_id` and written on the call log. Omitted or empty leaves that field out. |

Every search tool carries `Title` and annotations (`readOnlyHint: true`,
`openWorldHint: true`). Every success returns the shared `SearchResponse`
in `structuredContent`. `json` also sends that JSON as a text block.
`markdown` sends the rendering as text. `structured` sends no text block.

Registered in `internal/handler/search/tools.go`.

## search_news

Description, from `internal/handler/search/tools.go`:

```text
[DIRECTIVE: Live Events and Journalism] News search across DuckDuckGo News and Google News concurrently. Pass a short keyword query; max_results is 1-50 (default 5). The phrases today, right now, this week, and this month set freshness and are removed from the query sent to the news endpoint. Keywords: news, press, breaking, events, articles, temporal, journalism, headlines
```

`search_news` sends the keyword query to DuckDuckGo news with `noamp=1`.
`today` and `right now` set freshness to the past day (`df=d`).
`this week` sets the past week (`df=w`). `this month` sets the past month (`df=m`).
A query that is only one of those phrases returns the error `news query is empty` and does not call the network.
News and video misses are errors. They are not replaced with Bing web results.

The fields are the same as `search_web`, including `fetch_content`.

## search_books

Description, from `internal/handler/search/tools.go`:

```text
[DIRECTIVE: Book Catalog Lookup] Open Library work search for title, author, and publication year. max_results is 1-50 (default 5); the catalog caps a page at 50. fetch_content reads the Open Library work pages. Keywords: books, works, authors, reading, open-library
```

The fields are the same as `search_web`, including `fetch_content`.

`BookSearch` in `internal/engine/books.go` sends one `GET` to
`https://openlibrary.org/search.json`. A blank query returns an error and
does not call the network. A non-positive `max_results` becomes 5. A value
above 50 becomes 50. A work with a title and a work key becomes a result
whose `source` is `Open Library`, whose `url` is the work URL, and whose
`author` and `date` come from the author list and `first_publish_year`.

## search_images

Description, from `internal/handler/media/tools.go`:

```text
[DIRECTIVE: Visual Asset Retrieval] Image search across DuckDuckGo, Google Images, and Bing Images concurrently, deduplicated by image URL. Returns titles, page URLs, image URLs, and thumbnails; max_results is 1-50 (default 5). Keywords: images, pictures, graphics, photos, diagrams, visual, assets, layouts
```

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `query` | yes | Search keywords. Non-empty; whitespace-only rejected. |
| `max_results` | no | 1-50, schema `default: 5`. |
| `format` | no | Schema enum: `json`, `markdown`, `structured`. Other values, including `hybrid`, are tool errors. |

There is no `fetch_content` field. A non-empty `session_id` is accepted and is not echoed or logged. Registered in `internal/handler/media/tools.go`.

## search_videos

Description, from `internal/handler/media/tools.go`:

```text
[DIRECTIVE: Multimedia and Demonstration Retrieval] Video search across DuckDuckGo and Google concurrently. Returns titles, watch URLs, durations, and publishers; max_results is 1-50 (default 5). Keywords: videos, multimedia, tutorials, walkthroughs, movies, clips, streaming, media
```

The fields are the same as `search_images`.

## fetch_url

Description, from `internal/handler/search/tools.go`:

```text
[DIRECTIVE: Deep Content Retrieval] Fetches and extracts clean, readable text from an http or https URL using the hardened HTTP client with cookie persistence, UA rotation, and CAPTCHA detection. Use after search to read full page content. Other URL schemes are rejected. Keywords: fetch, read, extract, scrape, content, page, article, url
```

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `url` | yes | An absolute http or https URL with a host. Other schemes are tool errors. |

`fetch_url` is the page-fetch tool. `read_url` is not a registered name.
An empty extraction is a tool error: `no readable content at <url>`.
A non-empty `session_id` is written on the call log and is not a field of the text result.

## get_internal_logs

Registered by `internal/handler/system/tools.go` through
`github.com/maccavelli/go-mcp-lib/fleet/diagnostics` `RegisterTool`, with
the domain `duckduckgo`. The description that package builds starts with
`[DIRECTIVE: DUCKDUCKGO TELEMETRY]` and says the tool retrieves diagnostic
logs from that server's memory buffer.

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `session_id` | no | When set, keep only log lines that contain this string. |
| `max_lines` | no | Number of recent lines. Omitted or not positive means 25. Values above 1000 become 1000. |

An empty buffer returns the text `[NO LOGS AVAILABLE]`.

## Names that are not tools

`search_suggest` is not registered.
