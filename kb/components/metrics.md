---
type: Component Feature
title: Metrics (badge, ratio, bar, spark)
description: metric on a table column or inspector field draws a small inline summary instead of text.
tags:
- component
- metrics
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# Metrics (badge, ratio, bar, spark)

Renders with tuilib's [pkg/metrics](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-metrics.md). See the [metrics](/examples/metrics.md) example.

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § Metrics @ v0.10.0._[^tui-builder-docs-reference-components-md]

`metric:` on a column or an [inspector field](/docs/reference/components.md#inspector-fields) draws a
small inline summary instead of text. It takes exactly one kind key, whose
inputs are dot-paths into the row's item, in this order. Compute anything
that isn't already a field with a [`derive`](/docs/reference/pipelines.md) operator.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `badge` | list of 3 paths | — | one kind key | Status counts, ok / warn / down: `12✓ 3⚠ 1✗`. Zero counts are left out. |
| `ratio` | list of 2 paths | — | one kind key | Done / total, `3/5`: green when complete, yellow partway, red at zero. |
| `bar` | path | — | one kind key | A value drawn as a progress bar against `max`. |
| `spark` | path | — | one kind key | A list of numbers drawn as a sparkline. The data must hold the series. |
| `max` | number or path | — | `bar`, required | The bar's full value. |
| `width` | int | the column's `width`, else `10` | `bar`, `spark` | Width in cells. |
| `color` | color | severity colors (bar), blue (spark) | `bar`, `spark` | A fixed color: a name or a 0–255 index. |

`${selection.<column>}` and `${cursor.<column>}` read a metric column's
first input, not its glyphs, so `ratio: [ready, desired]` binds the ready
count.

```yaml
columns:
  - {title: Ready,  metric: {ratio: [status.readyReplicas, spec.replicas]}}
  - {title: Health, metric: {badge: [ok, warn, down]}}
  - {title: CPU,    metric: {bar: cpu_pct, max: 100, color: blue}}
  - {title: Trend,  metric: {spark: latency_series}}
```

**Validation:** exactly one kind key, with the right number of paths; a
bar needs `max`, and `max`, `color` and `width` are errors on the other
kinds. A metric needs a source-bound table or inspector, and can't share a
column with `value`, `color_rules` or `sortable: true` (or a field with
`value`, `path` or `color_rules`). Lists and trees have no metrics: a row
there is one string, and a table already puts a metric next to text.

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
