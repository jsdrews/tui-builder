---
type: Pipeline Operator
title: compose operator
description: Bundles several entries into one object, one key per entry, fetched in parallel.
tags:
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

# compose operator

Snapshot-only, with a custom source implementation ([adding an operator](/playbooks/add-pipeline-operator.md)).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `compose` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Bundles several entries into one object, one key per entry, keeping
their different shapes apart. Children are fetched in parallel.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `parts` | map of string | — | required | Output key → entry name. |
| `on_error` | string | `fail` | — | `fail` aborts on any child error; `skip` leaves that key out (and errors only if every child fails). |

```yaml
fleet:
  type: compose
  parts:
    pods: pods_all
    deployments: deployments_all
  # → {pods: [...], deployments: [...]}
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
