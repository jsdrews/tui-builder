---
type: Source Kind
title: static source
description: Inline data in the YAML with no I/O, for fixtures, lookup tables, offline demos and building a pipeline before pointing it at a real source.
tags:
- source
- leaf
- static
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# static source

A [leaf](/glossary/leaf.md) kind.

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `static` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Inline data in the YAML. No I/O. For fixtures, lookup tables, offline
demos and building a pipeline before pointing it at a real source.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `data` | any | — | required | The value: a list, an object or a scalar. `root:` slices into it. |

```yaml
regions:
  type: static
  data:
    - {code: us-east-1, name: N. Virginia}
    - {code: eu-west-1, name: Ireland}
```

## Examples

Example configs that use it: [menu](/examples/menu.md), [metrics](/examples/metrics.md), [tabs](/examples/tabs.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
