---
type: Example Config
title: layout.yaml
description: nested layout primitives.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/layout.yaml
tags:
- example
- list
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-layout-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/layout.yaml
  title: 'tui-builder: examples/layout.yaml @ v0.10.0'
---

# layout.yaml

nested layout primitives.

It declares components of kind [`list`](/components/list.md), [`table`](/components/table.md).

Run it with `tui-builder examples/layout.yaml`, or inspect its data layer with `wrangl examples/layout.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
layout.yaml — nested layout primitives.

Nodes: vstack | hstack | zstack | component (ref by name).
Items inside a stack carry sizing:
  flex: K    proportional share of leftover space (default if both unset)
  fixed: N   exact number of rows (vstack) or cols (hstack)

Tab cycles focus between components in walk order.
```

## Config

```yaml
# layout.yaml — nested layout primitives.
#
# Nodes: vstack | hstack | zstack | component (ref by name).
# Items inside a stack carry sizing:
#   flex: K    proportional share of leftover space (default if both unset)
#   fixed: N   exact number of rows (vstack) or cols (hstack)
#
# Tab cycles focus between components in walk order.
app:
  surface: filled
  title: Layout Showcase
  theme: dracula

tui:
  components:
    left_top:
      type: list
      title: Top-Left
      filterable: true
      items: [alpha, beta, gamma, delta, epsilon, zeta, eta, theta]

    left_bottom:
      type: list
      title: Bottom-Left
      items: [North, South, East, West]

    right:
      type: table
      title: Right
      filterable: true
      columns:
        - {title: Key,   width: 12, sortable: true}
        - {title: Value, width: 18}
        - {title: Rank,  width: 6, sortable: true, sort: number, align: right}
      rows:
        - [alpha,   primary,   1]
        - [beta,    secondary, 2]
        - [gamma,   tertiary,  3]
        - [delta,   quaternary,4]
  screen:
    title: Layout
    layout:
      hstack:
        - flex: 1
          vstack:
            - {flex: 2, component: left_top}
            - {flex: 1, component: left_bottom}
        - flex: 2
          component: right
```
