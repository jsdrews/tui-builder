---
type: Concept
title: Templating, paths and expressions
description: The four small languages in the schema — tokens, dot-paths, expressions and colour values (plus durations).
tags:
- templating
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/templating.md
  title: 'tui-builder: docs/reference/templating.md @ v0.10.0'
- id: tui-builder-docs-guide-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/guide/templating.md
  title: 'tui-builder: docs/guide/templating.md @ v0.10.0'
---

# Templating, paths and expressions

Concepts: [tokens](/templating/tokens.md), [dot-paths](/templating/dot-paths.md),
[expressions](/templating/expressions.md), [colour values](/templating/color-values.md),
[durations](/templating/durations.md). The narrative guide is
[templating](/docs/guide/templating.md).

## Reference

_Excerpt from [docs/reference/templating.md](/docs/reference/templating.md) § Templating, paths and expressions @ v0.10.0._[^tui-builder-docs-reference-templating-md]

Four small languages appear in the schema:

- **Templates** are strings with `${…}` tokens, substituted before use
  (`url`, `command`, `title`, `confirm`, …).
- **Dot-paths** name a value inside data (`root`, a column's `value`, a
  field's `path`).
- **Expressions** compute a value per item (`where`, `keep`, `compute`,
  `by`, `on`, `success`, `activity.busy_when`, `window.growing.while`).
- **Color values** are used in `color_rules` and `colors`.

Field tables in the other pages give each field's type as `template`,
`path`, `expr` or `color`.

## The namespaces

_Excerpt from [docs/guide/templating.md](/docs/guide/templating.md) § The namespaces @ v0.10.0._[^tui-builder-docs-guide-templating-md]

| Token | Comes from | Typical use |
|---|---|---|
| `${env.NAME}` | the environment, including boot prompts | tokens, hosts, user choices |
| `${params.NAME}` | values a caller binds to a source | reusable source definitions |
| `${selection…}` | the row a binding or push started from | `bind:`, `confirm:`, a pushed screen |
| `${cursor…}` | the live cursor of an `on_cursor` driver | `on_cursor.bind` |
| `${inputs.NAME}` | an action's inputs, after the form | an action's argv, URL, body, messages |
| `${body.PATH}` | an action's JSON response | `message:`, `error_message:` |
| `${window.*}` | the page or edge a windowed source is asked for | a windowed exec `command`, an Anchored http `body` / `older` / `newer` |

`${selection}` alone is a list's item or a table's first cell;
`${selection.Name}` is the cell in the column titled `Name`, and
`${selection.2}` the second cell. `${cursor…}` works the same way. On an
eventlog item, `${selection}` is the item's key and every field is a
path: `${selection.event}`, `${selection.event_data.host}`.

[^tui-builder-docs-guide-templating-md]: tui-builder: docs/guide/templating.md @ v0.10.0
[^tui-builder-docs-reference-templating-md]: tui-builder: docs/reference/templating.md @ v0.10.0
