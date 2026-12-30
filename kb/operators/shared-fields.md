---
type: Schema Reference
title: Fields shared by operators
description: type, from, parameters and pipe.
tags:
- schema
- operator
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# Fields shared by operators

See [pipelines and operators](/operators/overview.md).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § Fields shared by operators @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | — | required | `passthrough`, `filter`, `project`, `derive`, `sort`, `union`, `compose`, `join` or `cache`. |
| `from` | string | — | passthrough, filter, project, derive, sort, cache | The entry this operator reads. |
| `parameters` | map | — | — | Typed inputs, available in this operator's expressions as `params.NAME`. See [parameters](/docs/reference/pipelines.md#parameters). |
| `pipe` | list | — | `passthrough` only | Further stages applied to this entry's output. Other operators chain with `from:` instead. See [`pipe`](/docs/reference/pipelines.md#pipe). |

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
