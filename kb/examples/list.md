---
type: Example Config
title: list.yaml
description: a single filterable list.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/list.yaml
tags:
- example
- list
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-list-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/list.yaml
  title: 'tui-builder: examples/list.yaml @ v0.10.0'
---

# list.yaml

a single filterable list.

It declares components of kind [`list`](/components/list.md).

Run it with `tui-builder examples/list.yaml`, or inspect its data layer with `wrangl examples/list.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
list.yaml — a single filterable list.

Keys when focused:
  j / ↓ / k / ↑    move cursor
  g / G            top / bottom
  ctrl+u / ctrl+d  half page
  /                engage filter (esc to clear)
  ← / → / h / l    horizontal scroll on long items
```

## Config

```yaml
# list.yaml — a single filterable list.
#
# Keys when focused:
#   j / ↓ / k / ↑    move cursor
#   g / G            top / bottom
#   ctrl+u / ctrl+d  half page
#   /                engage filter (esc to clear)
#   ← / → / h / l    horizontal scroll on long items
app:
  surface: filled
  title: List Demo
  theme: nord

tui:
  components:
    fruits:
      type: list
      title: Fruits
      filterable: true
      items:
        - Apple
        - Apricot
        - Banana
        - Blueberry
        - Cherry
        - Date
        - Elderberry
        - Fig
        - Grape
        - Honeydew
        - Kiwi
        - Lemon
        - Mango
        - Nectarine
        - Orange
        - Papaya
        - Quince
        - Raspberry
        - Strawberry
        - Tangerine
  screen:
    title: Fruits
    layout:
      component: fruits
```
