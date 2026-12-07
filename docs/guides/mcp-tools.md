# MCP tools

Task index: [docs/README.md](../README.md).

The server registers seven tools. Search tools share `query`,
`max_results`, and `format`. The schema enforces `max_results` 1-50 with
a default of 5, `query` non-empty, and `format` as the enum `hybrid`,
`json`, `markdown`; invalid values are tool errors. When a call omits
`format`, the handler uses `DDG_DEFAULT_FORMAT` when set, else `json`
(the schema deliberately carries no `format` default so the environment
variable keeps precedence).

`json` returns the structured result. `markdown` returns rendered Markdown as text content. `hybrid` returns the structured result and also fills `results_md`.
The approved replacement in
[0015-MADR-make-format-authoritative-with-one-shared-result-shape.md](../decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md)
is not yet implemented: it removes `hybrid` and `results_md`, adds `structured`, and keeps orchestrator telemetry out of content.

## search_web

Description, from `internal/handler/search/tools.go`:

```text
[DIRECTIVE: General Internet Discovery] Web search across DuckDuckGo and Google concurrently, with Bing as the fallback when both fail. Returns titles, URLs, and snippets; max_results is 1-50 (default 5). Keywords: web, internet, websites, online, general-search, urls, text, browse
```

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `query` | yes | Search query. Non-empty (`minLength: 1`); whitespace-only is rejected by the handler. |
| `max_results` | no | 1-50, schema `default: 5`. Values outside the range are tool errors. |
| `format` | no | Schema enum: `hybrid`, `json`, `markdown`. Other values are tool errors. |
| `fetch_content` | no | When true, fetch each result URL. Default false. |

Every search tool carries `Title` and annotations (`readOnlyHint: true`,
`openWorldHint: true`). A `json` or `hybrid` success returns the payload
in `structuredContent` and the same JSON as a text-content block, so
text-only clients see it too.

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
| `format` | no | Schema enum: `hybrid`, `json`, `markdown`. |

There is no `fetch_content` field. Registered in `internal/handler/media/tools.go`.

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

## get_internal_logs

Registered by `internal/handler/system/tools.go` through `mcplib` `v1.6.0`
`RegisterDiagnosticTool`, with the domain `duckduckgo`. The description
`mcplib` builds starts with `[DIRECTIVE: DUCKDUCKGO TELEMETRY]` and says
the tool retrieves diagnostic logs from that server's memory buffer.

| Field | Required | Meaning |
| :--- | :--- | :--- |
| `session_id` | no | When set, keep only log lines that contain this string. |
| `max_lines` | no | Number of recent lines. Omitted or not positive means 25. Values above 1000 become 1000. |

An empty buffer returns the text `[NO LOGS AVAILABLE]`.

## Names that are not tools

`search_suggest` is not registered.
