---
type: Pipeline Operator
title: project operator
description: Rebuilds each item with only the keys in keep, where each value is an expression, so one entry can rename, flatten and compute.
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

# project operator

Values are [expressions](/templating/expressions.md). Compare [derive](/operators/derive.md), which keeps every original field.

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `project` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Rebuilds each item with only the keys in `keep`. The left side is the
output key and the right side an expression, so one entry can rename,
flatten and compute. Non-map items are dropped.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `keep` | map of expr | — | required | Output key → expression over the input item. |

```yaml
user_summary:
  type: project
  from: users
  keep:
    username: username
    city: address.city
    domain: "lower(website)"
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
