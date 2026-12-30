---
type: Source Feature
title: growing
description: Marks a window as gaining items at its end while a condition on another source holds, polling its newest end every follow_every.
tags:
- source
- window
- growing
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# growing

Part of [window](/source-features/window.md). tuilib's matching terms:
[Growing](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/growing.md), [Follow](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/follow.md),
[Probe](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/probe.md). `refresh:` can't be combined with it
([lifecycle](/contracts/lifecycle.md)).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Growing @ v0.10.0._[^tui-builder-docs-reference-sources-md]

`growing:` as a map names another source and a condition on its value,
re-evaluated every time that source answers. That source needn't be shown
anywhere: the screen fetches it when it opens, and polls it on its own
`refresh:`, so give it one.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `source` | string | — | required | The entry whose value decides, e.g. the job a list of events belongs to. |
| `while` | expr | — | required | True while items are still arriving, over that source's value. |

```yaml
data:
  sources:
    job:
      type: http
      url: ${env.AWX_HOST}/api/v2/jobs/${params.id}/
      refresh: 5s
    job_events:
      type: exec
      command: [awx-events, --job, "${params.id}", --offset, "${window.offset}", --limit, "${window.limit}", --search, "${window.search}"]
      window:
        total_path: count
        growing: {source: job, while: 'status in ["pending", "waiting", "running"]'}
        follow_every: 2s
```

**Validation:**

- `window:` only on `http` and `exec`, with json format, not with
  `follow` or `paginate`.
- Only a `type: table` or an `eventlog` may bind a windowed source, and
  an operator can't consume one (it would see one page and present it as
  everything). `growing:` is eventlog-only, can't be combined with
  `refresh:`, and its `source:` must exist and its `while:` compile;
  `follow_every` needs `growing`.
- A seekable window (no `cursor:`) needs `total_path`.
- http: `limit_param` and exactly one of `offset_param` / `page_param`
  are required; `page_start` needs `page_param` and is not negative. `sorts` and
  `sort_desc_prefix` need `sort_param`.
- exec: the http-only fields are errors. `command:` must reference
  `${window.offset}` and `${window.limit}`; every `filters:` entry must
  be referenced; `command[0]` can't use a window token.
- A `filterable: true` table needs somewhere to send the filter: at
  least one of `search_param` / `filters` on http, or `${window.search}`
  / a declared filter token on exec. An Anchored http window can carry
  it as `${window.search}` in `body:`, `older:` or `newer:`. A table
  without `filterable` needs none, which is how to window an API that
  can't filter.
- A `sortable` column on the bound table needs `sort_param` (http), or
  a `command:` that references both `${window.sort}` and
  `${window.sort_dir}` (exec).
- `filter_ops` templates use `${column.value}` and name known
  comparisons, as do `filters:` map entries; both are http-only.
  `filter_except` needs `filter_ops` and names columns a bound table
  has. The rule must cover at least one column, and two tables bound to
  the source can't read different keys under one title.
- With `sort_fields`, `sortable: true` on a column the list doesn't
  match is an error: the API won't sort by it. A listed field no column
  shows is fine. Fields can't be empty.
- `page_size` and `prefetch` are not negative.
- With `cursor:`: http needs both `older:` and `newer:`, which are
  http-only; exec must reference `${window.cursor}`, `${window.dir}` and
  `${window.limit}`; the offset, total and sort fields are rejected.
- `anchor:` needs `cursor:`. A paged window starts where the bound
  component's `start:` says.

**A sort the server refuses.** When an http window's sort request is
answered with a 400 or a 422, the server is saying it won't sort by
that column, so asking again won't help. The table goes back to the
sort its rows were in, without another request, and says once
`can't sort by <column>: HTTP 400 — …`, with the request and the
server's answer in the output console. The column is dimmed and drops
out of the sort keys and header clicks until the screen is rebuilt. If
the very first request's sort is refused, the table asks once more
unsorted. Any other error (401, 404, 429, 5xx, a timeout) fails the
query as usual. Exec windows never refuse. Listing the columns the API
can sort by in [`sort_fields`](/docs/reference/sources.md#window) avoids most refusals.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
