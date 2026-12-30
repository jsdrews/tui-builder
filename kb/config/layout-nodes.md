---
type: Schema Reference
title: Layout nodes
description: A node is exactly one of vstack, hstack, zstack or component; stack items carry flex or fixed sizing.
tags:
- schema
- config
- layout
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# Layout nodes

A tagged union in [internal/config](/packages/internal-config.md), built into
tuilib [pkg/layout](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-layout.md) nodes by
[internal/build](/packages/internal-build.md). tuilib's guidance is
[rule 2](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/rule-2-describe-layout-declaratively-not-with-m-h.md): no size arithmetic.

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § Layout nodes @ v0.10.0._[^tui-builder-docs-reference-app-md]

A node is exactly one of a vertical stack, a horizontal stack, an
overlay, or a component.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `vstack` | list of item | — | exactly one per node | Children stacked top to bottom. |
| `hstack` | list of item | — | exactly one per node | Children side by side, left to right. |
| `zstack` | map | — | exactly one per node | Draws `overlay` on top of `base`; both fill the node. |
| `component` | string | — | exactly one per node | A component name from `tui.components`. |

### Stack items

An item is a node plus a sizing hint.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `flex` | int | `1` | set one of `flex` / `fixed` | Share of the space left after fixed items. Used when neither is set. |
| `fixed` | int | — | set one of `flex` / `fixed` | Exact size in rows (vstack) or columns (hstack). An input in a vstack is always `3` rows. |

**Validation:** setting both `flex` and `fixed` on one item is an error.

### `zstack`

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `base` | node | — | required | The node underneath. |
| `overlay` | node | — | required | The node drawn on top. |

```yaml
layout:
  vstack:
    - fixed: 10
      component: summary
    - flex: 1
      hstack:
        - {flex: 2, component: pods_table}
        - {flex: 1, component: pod_logs}
```

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
