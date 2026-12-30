---
type: Source Kind
title: merge source
description: Fetches several sources and concatenates their results into one list, optionally tagging each row with where it came from.
tags:
- source
- leaf
- merge
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# merge source

A [leaf](/glossary/leaf.md) kind. New configs should prefer the
[union](/operators/union.md) operator, whose children can be operators too.
With `on_error: skip`, merge returns the data and the partial error together. Failing
silently instead is a recorded
[anti-pattern](/anti-patterns/silent-partial-failures-in-merge.md). It works
only because each child applies its own `root:` inside `Fetch`
([Source contract](/contracts/source-interface.md)).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `merge` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Fetches several sources and concatenates their results into one list,
optionally tagging each row with where it came from. Streams when every
child streams; otherwise polls. Prefer the [`union`](/docs/reference/pipelines.md#union)
operator in new configs; `merge` remains for its leaf fields (`refresh`,
`timeout`).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `sources` | list of string | — | not with `children` | Child entries, by name. |
| `tag_field` | string | — | `sources` | Each row gets a tag under this key whose value is the child's name. |
| `children` | list | — | not with `sources` | Child entries with per-child tags. See [merge children](/docs/reference/sources.md#merge-children). |
| `meta_key` | string | `_meta` | — | Where tags are written on each row. `""` writes them at the top level of the row instead. |
| `on_error` | string | `fail` | — | `fail` aborts on any child error; `skip` drops failed children and returns the rest. |

**Validation:** exactly one of `sources` and `children`; `tag_field`
only with `sources`; `on_error` is `fail` or `skip`.

### Merge children

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `source` | string | — | required | The child entry's name. |
| `tags` | map of string | — | — | Key/value tags added to every map-shaped row from this child. Existing keys are kept. |

```yaml
pods_all:
  type: merge
  children:
    - {source: pods_prod,    tags: {cluster: prod,    cluster_url: "http://localhost:8001"}}
    - {source: pods_staging, tags: {cluster: staging, cluster_url: "http://localhost:8002"}}
  on_error: skip
  refresh: 5s
```

## Examples

Example configs that use it: [kube_multi](/examples/kube_multi.md), [merge_sources](/examples/merge_sources.md), [stream_l1](/examples/stream_l1.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
