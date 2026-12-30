---
type: Example Config
title: demo.yaml
description: demo.yaml
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/demo.yaml
tags:
- example
- list
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-demo-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/demo.yaml
  title: 'tui-builder: examples/demo.yaml @ v0.10.0'
---

# demo.yaml

demo.yaml

It declares components of kind [`list`](/components/list.md), [`table`](/components/table.md).

Run it with `tui-builder examples/demo.yaml`, or inspect its data layer with `wrangl examples/demo.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Config

```yaml
app:
  surface: filled
  title: TUIQuery Demo
  version: v0.1.0
  theme: nord

tui:
  components:
    cities:
      type: list
      title: Cities
      filterable: true        # '/' to search, esc to clear
      items:
        - London
        - Tokyo
        - Madrid
        - Lima
        - Reykjavík
        - Cairo
        - Buenos Aires

    population:
      type: table
      title: Population
      filterable: true        # '/' to search; supports key:val and ~regex
      columns:
        - {title: City,   width: 16, sortable: true}
        - {title: Region, width: 14, sortable: true}
        - {title: Pop,    width: 8,  sortable: true, sort: si, align: right}
      rows:
        - [London,       Europe,   9M]
        - [Tokyo,        Asia,     13M]
        - [Madrid,       Europe,   3M]
        - [Lima,         Americas, 10M]
        - [Reykjavík,    Europe,   130K]
        - [Cairo,        Africa,   10M]
        - [Buenos Aires, Americas, 15M]
  screen:
    title: Cities
    layout:
      hstack:
        - {flex: 1, component: cities}
        - {flex: 2, component: population}
```
