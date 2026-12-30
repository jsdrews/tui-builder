---
type: Component Kind
title: textview component
description: One block of text, replaced on each fetch, for help panes, command output and documents.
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

# textview component

Renders with tuilib's [pkg/textview](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-textview.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `textview` @ v0.10.0._[^tui-builder-docs-reference-components-md]

One block of text, replaced on each fetch. For help panes, command
output and documents.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `content` | string | — | static | The text. Replaced by the source's value when source-bound. |
| `wrap` | bool | `false` | — | Word-wrap. `w` toggles it at runtime. |

When source-bound, a `format: text` body passes through verbatim and a
JSON value is shown formatted.

```yaml
help:
  type: textview
  title: Help
  searchable: true
  wrap: true
  content: |
    Press / to search, w to toggle wrap.
```

## Examples

Example configs that use it: [menu](/examples/menu.md), [textview](/examples/textview.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
