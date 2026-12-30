---
type: Source Feature
title: window
description: Fetches only the rows a table is showing and fetches again as the user scrolls, filters or sorts, so the server answers filter and sort over the whole set.
tags:
- source
- window
- remote-data
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# window

Makes the source a [WindowedSource](/contracts/windowed-source.md).
Related: [anchored windows](/source-features/anchored-windows.md),
[find](/source-features/find.md), [growing](/source-features/growing.md),
[filter rules](/source-features/filter-rules.md). Vocabulary:
[window](/glossary/window.md), [seekable](/glossary/seekable.md),
[refusal](/glossary/refusal.md), [comparison](/glossary/comparison.md).
The narrative version is in [the data guide § Big remote sets](/docs/guide/data.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `window` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Fetches only the rows a table is showing, and fetches again as the user
scrolls, filters or sorts, so the **server** answers the filter and sort
over the whole set.

| | `paginate:` | `window:` |
|---|---|---|
| Requests before the first frame | one per page | one |
| Rows held | all of them | the window on screen |
| Who filters and sorts | the table, over what it holds | the server, over everything |

Supported on `http` (the request goes in the query string) and `exec`
(the request is templated into the argv).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `page_size` | int | `100` | — | Rows per request. |
| `prefetch` | int | `0` | — | Extra pages fetched beyond the screen. `1` hides the placeholder flash at page boundaries, for one extra request. |
| `total_path` | [locator](/docs/reference/sources.md#locators) | — | required, except with `cursor` | Where the total match count is: a dot-path into the raw response (before `root:`), or a header such as `header:X-Total-Count`. Without a total the table never scrolls past its first window, so it's required; a response that lacks it posts one notice. |
| `filters` | map of string, or of map | — | exec, http; a map value: http only | Maps a column **title** to where a scoped `title:value` filter term goes: a query parameter on http, a `${window.filters.NAME}` token name on exec. On http a value can instead be a map of [comparisons](/docs/reference/sources.md#filter-rules) to params, `{gte: year_from, lte: year_to}`. An entry here replaces `filter_ops` for that column. Terms on unmapped columns are treated as bare terms. Without `search_param` (or `${window.search}` on exec), bare terms aren't sent: the table says so and its placeholder shows the column syntax. |
| `filter_ops` | map of string | — | http only | One [filter rule](/docs/reference/sources.md#filter-rules) for every column instead of a `filters:` entry each: a param template per comparison, each using `${column.value}`. |
| `filter_except` | list of string | — | needs `filter_ops` | Column titles `filter_ops` leaves alone: numbers, ids, enums the API can't match on. |
| `offset_param` | string | — | http: this or `page_param`; not on exec | Query parameter for the first row wanted (`offset`, `_start`, `skip`). |
| `page_param` | string | — | http: this or `offset_param`; not on exec | Query parameter for a page number, for APIs that page by number (`?page=3&per_page=50`). A window that spans several pages is fetched a page at a time, in order, and trimmed. |
| `page_start` | int | `1` | with `page_param` | The first page's number; `0` for zero-based APIs. |
| `limit_param` | string | — | required on http; not on exec | Query parameter for the page size (`limit`, `per_page`). With `page_param` it always carries `page_size`, which must not exceed the API's maximum: a server that caps it posts a notice. |
| `search_param` | string | — | http only | Query parameter for bare filter terms, joined with spaces. |
| `sort_param` | string | — | http only | Query parameter for the sort field. |
| `sorts` | map of string | — | http only; needs `sort_param` | Maps a column title to the sort field the API expects. Unlisted columns send their title. |
| `sort_fields` | list of string | — | http: needs `sort_param`; exec: `command:` references `${window.sort}`; not Anchored | The sort fields the API accepts, e.g. an `order_by` enum. A bound table's column whose `sorts:` entry, or else whose `value:` is one plain key, is listed becomes sortable without `sortable: true`, and on http sends that field. `sortable: false` opts a column out. On exec it only decides which columns sort; the command still gets the title. |
| `sort_desc_prefix` | string | — | http only; needs `sort_param` | Prepended for a descending sort, e.g. `-` for Django REST (`ordering=-created`). Empty means both directions send the same value. |
| `cursor` | string | — | eventlog and span-table sources | Makes the source **Anchored**: walked from an edge instead of paged by offset. The dot-path to each item's cursor, the value the next request walks from (ES `sort`, a timestamp, an id). See [Anchored windows](/docs/reference/sources.md#anchored-windows). |
| `older` | map | — | http, with `cursor` | What the request changes to walk towards older items, merged into `body:` or set as query parameters. |
| `newer` | map | — | http, with `cursor` | The same, walking towards newer items. |
| `anchor` | string | `newest` | with `cursor` | Where an Anchored view starts: `newest` (and follows), `oldest` (and walks newer as you scroll down), or a template that resolves to a cursor, `${input.jump_to}`, to jump there. See [jumping](/docs/reference/sources.md#jumping-to-a-cursor). |
| `find` | map | — | http, exec | Searches past what's loaded: `n` / `N` ask the source where the next match is. See [`find`](/docs/reference/sources.md#find). |
| `viewport_delay` | duration | tuilib's | — | How long scrolling must pause before rows are requested. `-` asks at once. |
| `growing` | `true` or map | — | eventlog only; not with `refresh` | The set is still gaining items at its newest end. A bound eventlog follows the newest item and the source is polled every `follow_every`; when growth stops, one final read picks up the last items. `true` grows for as long as the screen is open. The map form ties it to another source; see [growing](/docs/reference/sources.md#growing). |
| `follow_every` | duration | `2s` | needs `growing` | Poll interval while growing. |

On exec, `command:` uses these tokens instead of the `*_param` fields:

| Token | Value |
|---|---|
| `${window.offset}` | First row wanted. Required. |
| `${window.limit}` | Page size. Required. |
| `${window.search}` | Bare filter terms joined with spaces; empty when none. |
| `${window.filters.NAME}` | A scoped term's value, where `NAME` is what `filters:` maps the column to. |
| `${window.sort}` | The sort column's title; the command maps it itself. |
| `${window.sort_dir}` | `asc` or `desc`; empty when unsorted. A sortable column needs `command:` to reference both this and `${window.sort}`. |
| `${window.cursor}` | Anchored only: the edge item's cursor; empty on the first request. |
| `${window.dir}` | Anchored only: `older` or `newer`. |

An argv element whose window tokens all resolve empty is dropped, so
`--author=${window.filters.author}` disappears when no author term is
typed. Substitution is literal, so in a `sh -c` script the quoting
around a token is what keeps it safe; plain argv elements are passed as
single arguments.

Query parameters already on an http `url:` are kept on every request; a
parameter the window also sets is overwritten, so `?q=x` on the URL acts
as a default search the user's filter replaces. `refresh:` and `r`
refetch the window on screen in place.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
