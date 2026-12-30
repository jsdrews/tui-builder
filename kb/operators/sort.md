---
type: Pipeline Operator
title: sort operator
description: Reorders a list by a key expression, stable on ties, with typed comparison rules.
tags:
- operator
- expression
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# sort operator

Snapshot-only, so it doesn't stream ([StreamingSource](/contracts/streaming-source.md)). `by:` is an [expression](/templating/expressions.md).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `sort` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Reorders a list by a key expression. Stable on ties. Numbers compare
numerically, strings lexically, `false` before `true`, times
chronologically; mixed types fall back to their string form; missing
keys sort first in ascending order. A non-list passes through. Not
available on streams.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `by` | expr | — | required | Evaluated per item to produce its sort key. |
| `order` | string | `asc` | — | `asc` or `desc`. |

```yaml
by_restarts:
  type: sort
  from: pods
  by: "status.containerStatuses[0].restartCount"
  order: desc
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
