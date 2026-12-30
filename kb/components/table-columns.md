---
type: Schema Reference
title: Table columns
description: title, value, width, flex, alignment, sorting, hidden and distinct columns, color rules, bold and metric.
tags:
- schema
- component
- table
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# Table columns

Part of the [table](/components/table.md). `value:` is a
[dot-path](/templating/dot-paths.md); colouring uses
[color rules](/components/color-rules.md). The ranking and styling of
columns tui-builder generates is in [internal/columns](/packages/internal-columns.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § Columns @ v0.10.0._[^tui-builder-docs-reference-components-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `title` | template | — | required | Header text. Also the name used by `${selection.Title}`, `${cursor.Title}`, `title:value` filter terms and `window.filters`. |
| `value` | path | — | required when source-bound | Dot-path to the cell value in each item. A list of paths is tried in order and the first non-empty wins. A list of plain values shows joined with `, ` (`web, prod`). `.` is the item itself, for a source that returns a list of strings. |
| `width` | int | `0` | — | `0` sizes to content; a positive number is a fixed width. |
| `flex` | int | `0` | — | Share of leftover width. |
| `max_width` | int | — | — | Caps a flex or auto column. |
| `align` | string | `left` | — | `left`, `right` or `center`. |
| `sortable` | bool | `false`, or `true` when a windowed source's `sort_fields` lists the column | — | The column can be sorted from the keyboard. `false` opts out of `sort_fields`. |
| `sort` | string | `string` | `sortable` | Comparator: `string` (case-insensitive), `number` (commas stripped), `si` (a number with a unit: K, M, G or T in any case, binary as in `12Ki` or `2GiB`, bytes as in `900kB` or `187MB`; a bare B is billions, as in `1.2B`). |
| `hidden` | bool | `false` | — | Not drawn, but still in the row: it matches filters and resolves in `${selection.*}` / `${cursor.*}`. For identity columns a drilldown needs. |
| `distinct` | list or map | — | windowed tables | The values this column's filter suggests and completes, which otherwise come only from the page that's loaded. A list (`[Running, Pending, Failed]`), or `{source: NAME}` for a source that returns a list of strings; it's fetched and polled alongside the table. The source can't be windowed. |
| `color_rules` | list | — | — | Colors each cell by its value. See [color rules](/docs/reference/components.md#color-rules). |
| `bold` | bool | `false` | not with `metric` | Cells render bold; combines with `color_rules`, and the selected-row background passes through. The header keeps the theme's style. |
| `metric` | map | — | source-bound tables; not with `value`, `color_rules`, `sortable` or `bold` | Draws the cell as a badge, ratio, progress bar or sparkline. See [metrics](/docs/reference/components.md#metrics). |

```yaml
pods_table:
  type: table
  source: pods
  filterable: true
  markable: true
  mark_key: metadata.uid
  initial_sort: {column: Restarts, desc: true}
  columns:
    - {title: Name, value: metadata.name, flex: 1}
    - {title: Namespace, value: metadata.namespace, hidden: true}
    - title: Status
      value: [status.containerStatuses.0.state.waiting.reason, status.phase]
      color_rules:
        - {when: Running, color: green}
        - {when: "~Err|Crash", color: red}
    - {title: Restarts, value: status.containerStatuses.0.restartCount, align: right, sortable: true, sort: number}
```

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
