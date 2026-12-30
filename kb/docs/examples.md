---
type: Documentation Page
title: Examples
description: Every file in `examples/`, embedded from the repository.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/examples.md
tags:
- docs
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-examples-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/examples.md
  title: 'tui-builder: docs/examples.md @ v0.10.0'
x-okfgen-repo-path: docs/examples.md
---

# Examples

Every file in [`examples/`](https://github.com/jsdrews/tui-builder/tree/main/examples),
embedded from the repository. From a clone, run one with
`task example NAME=<name>` (or `tui-builder examples/<name>.yaml`), or
browse and run them all with `task examples`, which opens
`example-launcher`.

Each file is commented and meant to be copied and adapted. Every one is
loaded by the test suite, so they stay valid as the schema changes.

## Components

### list

Filterable list and navigation keys.

```sh
task example NAME=list
```

- list.yaml: [full config](/examples/list.md)

### table

Filterable, sortable table and the filter syntax (`key:value`, `~regex`).

```sh
task example NAME=table
```

- table.yaml: [full config](/examples/table.md)

### table_columns

Column sizing (fixed, auto, flex, `max_width`) and alignment.

```sh
task example NAME=table_columns
```

- table_columns.yaml: [full config](/examples/table_columns.md)

### table_styled

Colored cells, clickable hyperlinks and `initial_sort`.

```sh
task example NAME=table_styled
```

- table_styled.yaml: [full config](/examples/table_styled.md)

### table_wide

A wide table with horizontal scroll (`←`/`→`, `0`/`$`).

```sh
task example NAME=table_wide
```

- table_wide.yaml: [full config](/examples/table_wide.md)

### logview

A log pane with `/` search, filter mode and `initial_query`.

```sh
task example NAME=logview
```

- logview.yaml: [full config](/examples/logview.md)

### textview

Static text with `content:`, plus a source-bound clock; `/` search and `w` wrap.

```sh
task example NAME=textview
```

- textview.yaml: [full config](/examples/textview.md)

### tree

A static hierarchy: expand, collapse, search, `initial_depth`.

```sh
task example NAME=tree
```

- tree.yaml: [full config](/examples/tree.md)

### tree_source

A source-bound tree bucketed with `group_by:`, keeping its state across `refresh:`.

```sh
task example NAME=tree_source
```

- tree_source.yaml: [full config](/examples/tree_source.md)

### inspector

A label/value record viewer with nested groups.

```sh
task example NAME=inspector
```

- inspector.yaml: [full config](/examples/inspector.md)

### inspector_auto

`auto: true`: an inspector that derives its fields from any JSON response.

```sh
task example NAME=inspector_auto
```

- inspector_auto.yaml: [full config](/examples/inspector_auto.md)

### marking

Multi-select with `markable:` and `mark_key:`; marks stay on rows that reorder every poll.

```sh
task example NAME=marking
```

- marking.yaml: [full config](/examples/marking.md)

### inputs

An `input` driving a table's source through `on_input:` and `${input.NAME}`.

```sh
task example NAME=inputs
```

- inputs.yaml: [full config](/examples/inputs.md)

### metrics

Inline badges, ratios, progress bars and sparklines with `metric:` on table columns and inspector fields.

```sh
task example NAME=metrics
```

- metrics.yaml: [full config](/examples/metrics.md)

## Layout, theme and chrome

### layout

Nested `vstack` / `hstack` with mixed flex weights.

```sh
task example NAME=layout
```

- layout.yaml: [full config](/examples/layout.md)

### tabs

A tabbed screen: `tabs:` in place of `layout:`, each tab with its own layout and actions; a hidden tab pauses its polling and refetches when shown.

```sh
task example NAME=tabs
```

- tabs.yaml: [full config](/examples/tabs.md)

### themes

Every built-in theme.

```sh
task example NAME=themes
```

- themes.yaml: [full config](/examples/themes.md)

### chrome

`app.glyphs` and `app.borders`: an ASCII-safe glyph set, rounded panes and slot brackets.

```sh
task example NAME=chrome
```

- chrome.yaml: [full config](/examples/chrome.md)

### colors

Per-component `colors:` overrides.

```sh
task example NAME=colors
```

- colors.yaml: [full config](/examples/colors.md)

### demo

A list and a table side by side.

```sh
task example NAME=demo
```

- demo.yaml: [full config](/examples/demo.md)

## Data sources

### resume

A stream that drops every few seconds and reconnects with `resume:`, picking up where it left off with nothing missed or repeated.

```sh
task example NAME=resume
```

- resume.yaml: [full config](/examples/resume.md)

### http_countries

A table over public JSON (the mledoze/countries dataset), polled with `refresh: 5m`, with per-column dot-paths.

```sh
task example NAME=http_countries
```

- http_countries.yaml: [full config](/examples/http_countries.md)

### http_refresh

Prices polled every 10s; filter, sort and cursor survive each refresh.

```sh
task example NAME=http_refresh
```

- http_refresh.yaml: [full config](/examples/http_refresh.md)

### http_github

A GitHub drill-down: users → repos → repo detail, templated from the selection.

```sh
task example NAME=http_github
```

- http_github.yaml: [full config](/examples/http_github.md)

### http_github_auth

Authenticated GitHub: `auth:` and `retry:` set once in a `github` preset. Needs `GITHUB_TOKEN`.

```sh
task example NAME=http_github_auth
```

- http_github_auth.yaml: [full config](/examples/http_github_auth.md)

### graphql_github

Your GitHub repositories over the GraphQL API: `graphql:` with Relay
pagination as an ordinary cursor walk. Needs `GITHUB_TOKEN`.

```sh
task example NAME=graphql_github
```

- graphql_github.yaml: [full config](/examples/graphql_github.md)

### exec_local

An `exec` source: `git log` as a table.

```sh
task example NAME=exec_local
```

- exec_local.yaml: [full config](/examples/exec_local.md)

### file_fixture

A `file` source re-read every 5s; edit the file and watch the table change.

```sh
task example NAME=file_fixture
```

- file_fixture.yaml: [full config](/examples/file_fixture.md)

### merge_sources

A `merge` of a file and two commands, tagged by source.

```sh
task example NAME=merge_sources
```

- merge_sources.yaml: [full config](/examples/merge_sources.md)

### params_demo

A source with `parameters:`, bound with `wrangl --param` or a push.

```sh
task example NAME=params_demo
```

- params_demo.yaml: [full config](/examples/params_demo.md)

## Paging

### http_paginated

`paginate:` walks every page up front into one list: a `Link` header
walk over JSONPlaceholder and a zero-based page walk over Hacker News
search, with cursor walks (Slack, Notion, Stripe) in the comments.

```sh
task example NAME=http_paginated
```

- http_paginated.yaml: [full config](/examples/http_paginated.md)

### http_window

`window:` over http: the server pages and filters across millions of rows while the table holds a hundred.

```sh
task example NAME=http_window
```

- http_window.yaml: [full config](/examples/http_window.md)

### http_pages

A page-numbered API (JSONPlaceholder): a `window:` addressed by `page_param:`, field filters without search, a preset shared by sources and actions, a `json:` edit, `segment:` ids, a bold column, an auto inspector colored by path, and a tab that polls only while shown.

```sh
task example NAME=http_pages
```

- http_pages.yaml: [full config](/examples/http_pages.md)

### exec_window

`window:` over exec: `git log --skip/--max-count/--author/--grep` answers the table's paging and filtering.

```sh
task example NAME=exec_window
```

- exec_window.yaml: [full config](/examples/exec_window.md)

## Event logs and Anchored sources

### eventlog

An `eventlog` paging a 2,000-event job log through an exec window: search what's loaded, filter on the "server", enter to open an event.

```sh
task example NAME=eventlog
```

- eventlog.yaml: [full config](/examples/eventlog.md)

### anchored

An eventlog over an **Anchored** source: a log walked by timestamp with `window.cursor:` (the `search_after` shape), opening at the newest line.

```sh
task example NAME=anchored
```

- anchored.yaml: [full config](/examples/anchored.md)

### span_table

A **span table** over the same Anchored log: rows walked from the newest, marks that hold as older pages load, and a `multi` action over them.

```sh
task example NAME=span_table
```

- span_table.yaml: [full config](/examples/span_table.md)

## Streaming

### stream_exec

`exec` with `follow: true` streaming into a logview.

```sh
task example NAME=stream_exec
```

- stream_exec.yaml: [full config](/examples/stream_exec.md)

### stream_websocket

A `websocket` source streaming into a logview.

```sh
task example NAME=stream_websocket
```

- stream_websocket.yaml: [full config](/examples/stream_websocket.md)

### stream_trades_table

A websocket feeding a live table as a ring buffer (`max_rows: 100`).

```sh
task example NAME=stream_trades_table
```

- stream_trades_table.yaml: [full config](/examples/stream_trades_table.md)

### stream_l1

Two streams merged by symbol into one keyed table with `row_key:`.

```sh
task example NAME=stream_l1
```

- stream_l1.yaml: [full config](/examples/stream_l1.md)

## Pipelines

### filter_demo

The operator showroom: filter, project, derive, sort, union, join and pipeline parameters.

```sh
task example NAME=filter_demo
```

- filter_demo.yaml: [full config](/examples/filter_demo.md)

### inline_pipe_demo

Inline `pipe:` chains on a source and on a pipeline.

```sh
task example NAME=inline_pipe_demo
```

- inline_pipe_demo.yaml: [full config](/examples/inline_pipe_demo.md)

## Screens, prompts and actions

### multi

Multi-screen drill-down with breadcrumbs and `${selection}`.

```sh
task example NAME=multi
```

- multi.yaml: [full config](/examples/multi.md)

### push_actions

Push actions: `enter` drills into repos, a keyless action opens starred repos from the menu.

```sh
task example NAME=push_actions
```

- push_actions.yaml: [full config](/examples/push_actions.md)

### menu

A `type: menu` home screen: grouped sections, `/` to filter, `enter` to open, and `bind:` filling a shared screen's parameters.

```sh
task example NAME=menu
```

- menu.yaml: [full config](/examples/menu.md)

### on_cursor

`on_cursor:`: a repos table drives a detail inspector below it.

```sh
task example NAME=on_cursor
```

- on_cursor.yaml: [full config](/examples/on_cursor.md)

### on_cursor_fs

`on_cursor:` from a filesystem tree; `${cursor.path}` feeds `stat`.

```sh
task example NAME=on_cursor_fs
```

- on_cursor_fs.yaml: [full config](/examples/on_cursor_fs.md)

### prompts_boot

`app.prompts`: a boot form whose answers feed the URL, title and a column.

```sh
task example NAME=prompts_boot
```

- prompts_boot.yaml: [full config](/examples/prompts_boot.md)

### action_prompts

The action menu, and inputs collected in a generated form. Runs anywhere.

```sh
task example NAME=action_prompts
```

- action_prompts.yaml: [full config](/examples/action_prompts.md)

### action_http_argocd

`type: http` actions against Argo CD: bearer auth, `success:` and `error_message: ${body.message}`.

```sh
task example NAME=action_http_argocd
```

- action_http_argocd.yaml: [full config](/examples/action_http_argocd.md)

## Row activity

### activity

Pods spin while Pending or Terminating, read from the data every 2s poll; enter claims a row for a pretend restart. Start with `FAIL=1` for the "reads failing" title.

```sh
task example NAME=activity
```

- activity.yaml: [full config](/examples/activity.md)

## Kubernetes

### kube

Namespaces → pods → pod detail and a tailing log. Needs `kubectl proxy --port=8001`.

```sh
task example NAME=kube
```

- kube.yaml: [full config](/examples/kube.md)

### kube2

Contexts from `kubectl config view` as the entry point. Needs `kubectl`.

```sh
task example NAME=kube2
```

- kube2.yaml: [full config](/examples/kube2.md)

### kube_multi

Three clusters merged into one pods table with cross-cluster drill-down.

```sh
task example NAME=kube_multi
```

- kube_multi.yaml: [full config](/examples/kube_multi.md)
