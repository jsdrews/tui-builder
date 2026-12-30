---
type: Pipeline Operator
title: filter operator
description: Keeps items for which the where expression is true; on a stream, drops events that don't match.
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

# filter operator

`where:` is an [expression](/templating/expressions.md). The implementation
`internal/pipeline/filter.go` is the template for transform-hook operators
([adding an operator](/playbooks/add-pipeline-operator.md)).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `filter` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Keeps items for which `where` is true. On a single value, returns it or
nothing. On a stream, drops events that don't match.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `where` | expr | — | required | The predicate. A missing field evaluates to nil, so `metadata.namespace == 'default'` is simply false on an item without `metadata`. |

```yaml
running_pods:
  type: filter
  from: pods
  where: "status.phase == 'Running'"

errors_only:
  type: filter
  from: app_logs          # a streamed text source
  where: "item contains 'ERROR'"
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
