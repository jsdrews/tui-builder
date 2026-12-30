---
type: Pipeline Operator
title: join operator
description: For each driver row, runs lookup sources with parameters computed from the row and attaches the results, in parallel and cached by parameter values.
tags:
- operator
- parameters
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# join operator

Lookups are ordinary sources with [parameters](/source-features/parameters.md);
`on:` computes their [arguments](/glossary/argument.md) with
[expressions](/templating/expressions.md). `Config.Validate` enforces the
join-lookup constraints ([tracing a field](/playbooks/trace-yaml-field-to-pixels.md)).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `join` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

For each row of a driver list, runs one or more lookup sources with
parameters computed from that row, and attaches the results. Lookups run
in parallel per row and are cached by parameter values (see
[`cache`](/docs/reference/sources.md#cache)).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `driver` | map | — | required | `from`: the entry whose rows drive the join. |
| `lookups` | map | — | required, at least one | Output name → lookup. Each lookup has `from` (a leaf source that declares `parameters:`) and `on` (that source's parameter → expression over the driver row). |
| `emit` | string | `separate` | — | `separate` gives `{row: <driver row>, <lookup>: <result>, …}` per row; `merged` flattens lookup fields into the row (both must be maps; colliding keys become `<lookup>_<key>`). |
| `on_error` | string | `fail` | — | `fail` aborts the join on any lookup error; `skip` drops that row. |

**Validation:** each lookup's `from` is a leaf source with `parameters:`,
and every `on:` key is one of its parameters.

```yaml
users_with_posts:
  type: join
  driver: {from: users}
  lookups:
    posts:
      from: user_posts     # declares parameters: user_id
      on: {user_id: id}
  emit: separate
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
