---
type: Schema Reference
title: Common component fields
description: type, title, source, colors, color_rules, filter and search settings, initial state, marking, activity, on_cursor and on_input.
tags:
- schema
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

# Common component fields

See [components](/components/overview.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § Common fields @ v0.10.0._[^tui-builder-docs-reference-components-md]

These apply to every kind unless the column says otherwise.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | — | required | The kind: `list`, `table`, `logview`, `textview`, `tree`, `inspector`, `eventlog`, `input` or `menu`. |
| `title` | template | — | — | Shown on the pane border. |
| `source` | string | — | not input or menu | The `data.sources` entry that populates this component. When set, static content (`items`, `rows`, `lines`, `content`, `root`, `fields` values) is ignored. |
| `colors` | map | — | — | Per-component color overrides. See [`colors`](/docs/reference/components.md#colors). |
| `color_rules` | list | — | list, logview, eventlog, auto inspector (with `path:`) | Colors each item or line by its value; on an `auto: true` inspector, each leaf value, scoped by the rule's `path:`. Tables put rules on each column and declared inspectors on each field. See [color rules](/docs/reference/components.md#color-rules). |
| `filterable` | bool | `false` | list, table, inspector, eventlog | `/` opens a filter that narrows the rows (`f` on an eventlog, where `/` is search). |
| `searchable` | bool | `false` | logview, textview, tree, eventlog | `/` opens a search that highlights matches; `n` / `N` move between them. |
| `filter_placeholder` | template | — | list, table, inspector, logview, textview, tree, eventlog | Hint shown inside the empty filter or search input. |
| `initial_filter` | template | — | list, table | Starts with this filter applied. |
| `initial_query` | template | — | logview, textview, tree, inspector | Starts with this search or filter query applied. |
| `initial_cursor` | int | `0` | list, table, tree, inspector | Row the cursor starts on. |
| `loading_label` | template | — | list, table, tree | Shown beside the spinner while the component has no data yet, e.g. `loading pods…`. |
| `markable` | bool | `false` | list, table, tree | Multi-select: adds a mark gutter and binds `x` (toggle), `X` (extend from the last mark), `A` (all), `D` (none). Actions with `multi: true` then run once per marked row. |
| `mark_key` | path | — | source-bound markable table; span table; table with `activity` | The stable identity marks and activity are held by, read from the source item (not the rendered cells), e.g. `metadata.uid`. Required on a markable source-bound table, on every span table and on a table with `activity`. |
| `activity` | map | — | table, list, tree on a fetched or polled source | Shows a spinner on rows the data says are being worked on. See [`activity`](/docs/reference/components.md#activity). |
| `on_cursor` | map | — | source-bound target | Refetches this component's source as another component's cursor moves. See [`on_cursor`](/docs/reference/components.md#on_cursor). |
| `on_input` | map | — | source-bound target | Refetches this component's source when an input on the screen commits. See [`on_input`](/docs/reference/components.md#on_input). |

**Validation:**

- `type` is one of the nine kinds; `source:` names a defined entry.
- `loading_label`, `line_numbers`, `gutter` and `new_for` are errors on a
  kind their row doesn't list.
- `markable` only on list, table, tree. On a table bound to a source,
  `mark_key` is required. It isn't accepted on lists (they key on the item
  string), trees (the node path), static tables (row position) or without
  `markable: true`. It isn't defaulted to the first column because a
  non-unique column collapses rows onto one mark and a volatile one (AGE,
  STATUS) loses the marks on the next poll.
- `markable` with a windowed source is an error: a window holds rows
  without keys. The exception is a span table (bound to an Anchored
  source), whose rows are keyed, so marking works.

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
