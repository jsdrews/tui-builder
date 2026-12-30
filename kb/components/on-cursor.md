---
type: Component Feature
title: on_cursor
description: Refetches a component's source whenever another component's cursor moves, binding the driver's focused row into the source's parameters.
tags:
- component
- cursor
- parameters
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# on_cursor

The "table on top, detail below" pattern. Tokens are `${cursor…}`
([tokens](/templating/tokens.md)); vocabulary [focused row](/glossary/focused-row.md).
Fetch ordering under fast cursor movement is model-checked in
[the formal model](/testing/formal-model.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `on_cursor` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Refetches this component's source whenever another component's cursor
moves, binding the driver's focused row into the source's
`parameters:`. This is the "table on top, detail below" pattern, without
pushing a screen. Repeat visits to a row hit the source's param cache.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `source` | string | — | required | The driver: a table, list or tree on the same screen. (It names a component, not a data source.) |
| `bind` | map of template | — | — | Maps this component's source parameters to templates over the driver's focused row: `${cursor}`, `${cursor.N}`, `${cursor.Title}`, `${cursor.path}`, plus `${env.*}`. See [templating.md](/docs/reference/templating.md#cursor). |

**Validation:** the driver is a table, list or tree placed on the same
screen; the component declaring `on_cursor` must itself have a `source:`.

```yaml
repo_detail:
  type: inspector
  source: repo            # declares parameters: owner, name
  auto: true
  on_cursor:
    source: repos_table
    bind:
      owner: ${cursor.Owner}
      name:  ${cursor.Repo}
```

`${input.NAME}` works in `on_cursor.bind` too, so one source can follow a
cursor and an input at once.

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
