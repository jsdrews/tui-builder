---
type: Pipeline Operator
title: cache operator
description: Holds one snapshot of an upstream entry for a TTL, so several consumers within the window cause one fetch; errors aren't cached.
tags:
- operator
- cache
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# cache operator

For per-parameter memoisation on a leaf, use the [cache field](/source-features/leaf-cache.md).
`internal/pipeline/cache.go` is the template for custom-source operators
([adding an operator](/playbooks/add-pipeline-operator.md)).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `cache` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Holds one snapshot of an entry for a TTL, so several consumers of the
same upstream within the window cause one fetch. Errors aren't cached.
Streams pass through. For per-parameter caching on a leaf source, use the
[`cache:` field](/docs/reference/sources.md#cache).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `ttl` | duration | — | required | How long the snapshot stays fresh. |

```yaml
cached_pods:
  type: cache
  from: pods
  ttl: 30s
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
