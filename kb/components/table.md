---
type: Component Kind
title: table component
description: Rows and columns, with sorting, filtering and horizontal scroll.
tags:
- component
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# table component

Renders with tuilib's [pkg/table](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-table.md). Columns and inline
metrics have their own concepts: [columns](/components/table-columns.md),
[metrics](/components/metrics.md). Bound to a
[windowed source](/contracts/windowed-source.md), it is driven through a
tuilib [pkg/source](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-source.md) coordinator.

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `table` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Rows and columns, with sorting, filtering and horizontal scroll.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `columns` | list | — | required | Column definitions. See [columns](/docs/reference/components.md#columns). |
| `rows` | list of list | — | static | Each row is a list of cells. A cell is a string, `{value, color}` for a colored cell, or `{label, url}` for a hyperlink. |
| `initial_sort` | map | — | — | Sort to start with: `column` (a column title, case-insensitive prefix, or a 1-based number) and `desc` (bool). Only `sortable` columns match; anything else is ignored. |
| `max_items` | int | `5000` | span table | Rows held at once; the end furthest from the view is trimmed. |
| `sort_debounce` | duration | tuilib's (400ms) | windowed source | How long sort input must go quiet before the source is asked for the new order, so stepping through columns with `[` / `]` sends one request. `0` sends every change. |
| `max_rows` | int | `100` | streaming source, no `row_key` | Ring-buffer size: each arriving event is prepended as a row and the oldest drop past this size. `-1` is unbounded. |
| `row_key` | path | — | streaming source | Keyed-upsert mode: an event whose key matches a row updates it in place; a new key appends. Without it, a streaming table is a ring buffer. Distinct from `mark_key`. |

How a table fills depends on its source:

- **Fetched or polled:** the rows are replaced on each fetch; cursor,
  filter, sort and marks survive.
- **Streaming** (`follow: true`, websocket): each event adds or updates a
  row, per `max_rows` / `row_key`.
- **Windowed** (the source declares `window:`): the table holds only the
  rows on screen and the server answers the filter and sort. It switches
  to remote filtering and sorting automatically. Committing a filter or
  sort keeps the current rows on screen, dimmed, until the answer lands;
  a failed query keeps the rows and the typed filter, and `r` retries.
  Each query's outcome is logged to the output console under the
  source's name. See [sources.md](/docs/reference/sources.md#window).
- **Span** (the source is [Anchored](/docs/reference/sources.md#anchored-windows)): the
  table holds a run of rows walked from an edge, oldest at the top and
  newest at the bottom, growing as you scroll towards either end and
  trimmed past `max_items`. It opens at the end `window.anchor:` names.
  Rows are keyed by their cursor and `mark_key`, so `mark_key` is
  required and marking works. The order is the walk's, so columns can't
  be sorted; the filter is remote, and committing one re-walks from the
  anchor.

**Validation:** `columns` is required. When source-bound, every column
needs `value:`. On a windowed table, a `sortable` column needs
`window.sort_param:`. `sort_debounce` is only accepted on a windowed
table, since a local sort is instant. A span table needs `mark_key`, and
rejects `sortable` columns, `initial_sort` and `sort_debounce`;
`max_items` is only accepted on span tables (and eventlogs).

## Examples

Example configs that use it: [action_http_argocd](/examples/action_http_argocd.md), [activity](/examples/activity.md), [chrome](/examples/chrome.md), [colors](/examples/colors.md), [demo](/examples/demo.md), [exec_local](/examples/exec_local.md), [exec_window](/examples/exec_window.md), [file_fixture](/examples/file_fixture.md), [filter_demo](/examples/filter_demo.md), [graphql_github](/examples/graphql_github.md), [http_countries](/examples/http_countries.md), [http_github](/examples/http_github.md), [http_github_auth](/examples/http_github_auth.md), [http_pages](/examples/http_pages.md), [http_paginated](/examples/http_paginated.md), [http_refresh](/examples/http_refresh.md), [http_window](/examples/http_window.md), [inline_pipe_demo](/examples/inline_pipe_demo.md), [inputs](/examples/inputs.md), [kube](/examples/kube.md), [kube_multi](/examples/kube_multi.md), [layout](/examples/layout.md), [marking](/examples/marking.md), [menu](/examples/menu.md), [merge_sources](/examples/merge_sources.md), [metrics](/examples/metrics.md), [on_cursor](/examples/on_cursor.md), [params_demo](/examples/params_demo.md), [prompts_boot](/examples/prompts_boot.md), [push_actions](/examples/push_actions.md), [span_table](/examples/span_table.md), [stream_l1](/examples/stream_l1.md), [stream_trades_table](/examples/stream_trades_table.md), [table](/examples/table.md), [table_columns](/examples/table_columns.md), [table_styled](/examples/table_styled.md), [table_wide](/examples/table_wide.md), [tabs](/examples/tabs.md), [themes](/examples/themes.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
