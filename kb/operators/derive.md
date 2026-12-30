---
type: Pipeline Operator
title: derive operator
description: Copies each item and adds the computed fields; every original field survives.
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

# derive operator

Values are [expressions](/templating/expressions.md). Compare [project](/operators/project.md).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `derive` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Copies each item and adds the fields in `compute`. Every original field
survives; a computed key that already exists replaces it. Non-map items
pass through.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `compute` | map of expr | — | required | New field → expression over the item. |

```yaml
labelled_users:
  type: derive
  from: users
  compute:
    is_biz: "hasSuffix(website, '.biz')"
    name_len: "len(username)"
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
