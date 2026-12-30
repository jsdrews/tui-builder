---
type: Pipeline Operator
title: union operator
description: Concatenates several entries' lists into one, tagging each row with where it came from; children can be operators as well as leaves.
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

# union operator

The operator form of the [merge source](/source-kinds/merge.md), preferred in new configs.

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `union` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Concatenates several entries' lists into one, tagging each row with
where it came from. Like the [`merge`](/docs/reference/sources.md#merge) source, but its
children can be operators as well as leaves, so each one can be filtered
or reshaped first.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `sources` | list of string | — | not with `children` | Child entries, by name. |
| `tag_field` | string | — | `sources` | Each row gets a tag under this key whose value is the child's name. |
| `children` | list | — | not with `sources` | Children with per-child `tags` (`source`, `tags`), as on [merge](/docs/reference/sources.md#merge-children). |
| `meta_key` | string | `_meta` | — | Where tags are written on each row. `""` writes them at the top level. |
| `on_error` | string | `fail` | — | `fail` aborts on any child error; `skip` drops failed children. |

```yaml
all_running:
  type: union
  sources: [prod_running, staging_running]
  tag_field: cluster
  on_error: skip
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
