---
type: Concept
title: Pipelines and operators
description: Operator entries live in the same data.sources map as leaves and transform one or more upstream entries; components and wrangl address them by name exactly like leaves.
tags:
- pipeline
- operator
- data-layer
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# Pipelines and operators

Vocabulary: [pipeline](/glossary/pipeline.md),
[operator](/glossary/operator.md), [pipe](/glossary/pipe.md).
The implementation is [internal/pipeline](/packages/internal-pipeline.md);
operator expressions are [expr-lang](/templating/expressions.md). To add one,
follow [adding a pipeline operator](/playbooks/add-pipeline-operator.md).
The operator showroom example is [filter_demo](/examples/filter_demo.md).

## Pipelines (AGENTS.md)

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Pipelines: named, addressable data over sources @ v0.10.0._[^tui-builder-agents-md]

Pipelines live alongside leaf sources in the unified `data.sources:`
map — every entry is a `*cfg.Source` whose `Type` field picks its
kind. Leaf kinds (http, exec, file, websocket, static, merge) fetch
externally; operator kinds (passthrough, filter, project, derive,
sort, union, compose, join, cache) transform an upstream named via
`from:` (or fan out over `sources:` / `parts:` / `lookups:`).

```yaml
data:
  sources:
    countries: { type: http, url: …, refresh: 5m }

    all_countries:           # passthrough — stable addressable name
      type: passthrough
      from: countries

    large_countries:         # filter — operators chain through from:
      type: filter
      from: countries
      where: "population > 100000000"

    with_age:                # derive — adds computed fields
      type: derive
      from: countries
      compute:
        is_huge: "population > 100000000"
```

Components bind to any entry by name via `source:` — leaf or
operator, the schema doesn't distinguish:

```yaml
tui:
  components:
    countries:
      type: table
      source: all_countries
```

The full operator catalog layers on top of leaves without changing
the binding contract — the component and `wrangl` both keep asking
for a name; the entry does whatever shaping it does internally.

When asked to add a new operator type, the shape is parallel to
adding a new source kind ("Adding a new pipeline operator" below).

## Pipelines reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § Pipelines @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Operator entries live in the same `data.sources:` map as leaf sources,
each with a `type:`. An operator reads one or more other entries (leaf or
operator) and transforms their output. Components and `wrangl` address
an operator by name exactly as they would a leaf, so a source can be
reshaped or swapped without touching what consumes it.

| Operator | Reads | Does | Streams |
|---|---|---|---|
| [`passthrough`](/docs/reference/pipelines.md#passthrough) | 1 | gives an entry a second, stable name | yes |
| [`filter`](/docs/reference/pipelines.md#filter) | 1 | drops items not matching a predicate | yes |
| [`project`](/docs/reference/pipelines.md#project) | 1 | rebuilds each item from declared keys | yes |
| [`derive`](/docs/reference/pipelines.md#derive) | 1 | adds computed fields to each item | yes |
| [`sort`](/docs/reference/pipelines.md#sort) | 1 | reorders items | no |
| [`union`](/docs/reference/pipelines.md#union) | N | concatenates homogeneous lists, tagging rows | when every child streams |
| [`compose`](/docs/reference/pipelines.md#compose) | N | bundles different shapes into one object | no |
| [`join`](/docs/reference/pipelines.md#join) | 1 + lookups | enriches each row with per-row fetches | no |
| [`cache`](/docs/reference/pipelines.md#cache) | 1 | holds one snapshot for a TTL | passes through |

Expressions (`where`, `keep`, `compute`, `by`, `on`) use the expression
language described in [templating.md](/docs/reference/templating.md#expressions). Each
item's top-level fields are in scope unprefixed (`status.phase`); for a
plain text line the line is `item`.

Names starting with `_` are hidden from `wrangl --list` (`--all` shows
them) but stay usable everywhere. Inline `pipe:` stages use this for the
intermediate entries they create.

**Validation:** every name an operator reads must be defined, the graph
must have no cycles, and no operator may read a windowed source.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
