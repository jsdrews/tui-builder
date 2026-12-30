---
type: Example Config
title: table_styled.yaml
description: colored status cells + clickable URL cells.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/table_styled.yaml
tags:
- example
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-table-styled-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/table_styled.yaml
  title: 'tui-builder: examples/table_styled.yaml @ v0.10.0'
---

# table_styled.yaml

colored status cells + clickable URL cells.

It declares components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/table_styled.yaml`, or inspect its data layer with `wrangl examples/table_styled.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
table_styled.yaml — colored status cells + clickable URL cells.

Cells are usually plain strings, but each cell can also be:
  {value: "ERROR", color: red}          → ansi.CellColor (named or 0-255)
  {label: "open", url: "https://…"}     → ansi.Hyperlink (shift/cmd-click)

Named colors: black, red, green, yellow, blue, magenta, cyan, white,
gray (alias bright_black), bright_*. Or pass an integer 0-255 for any
256-color palette index.
```

## Config

```yaml
# table_styled.yaml — colored status cells + clickable URL cells.
#
# Cells are usually plain strings, but each cell can also be:
#   {value: "ERROR", color: red}          → ansi.CellColor (named or 0-255)
#   {label: "open", url: "https://…"}     → ansi.Hyperlink (shift/cmd-click)
#
# Named colors: black, red, green, yellow, blue, magenta, cyan, white,
# gray (alias bright_black), bright_*. Or pass an integer 0-255 for any
# 256-color palette index.
app:
  surface: filled
  title: Styled Cells
  theme: nord

tui:
  components:
    jobs:
      type: table
      title: Jobs
      filterable: true
      initial_sort: {column: When, desc: true}
      columns:
        - {title: ID,     width: 6,  sortable: true, sort: number, align: right}
        - {title: Job,    width: 22, sortable: true, bold: true}
        - {title: Status, width: 12, sortable: true, align: center}
        - {title: When,   width: 12, sortable: true, sort: si, align: right}
        - {title: Link,   width: 14}
      rows:
        - [1, "build-frontend",  {value: PASS,    color: green},       "2m",  {label: logs, url: "https://ci.example.com/1"}]
        - [2, "build-backend",   {value: PASS,    color: green},       "3m",  {label: logs, url: "https://ci.example.com/2"}]
        - [3, "lint",            {value: WARN,    color: yellow},      "8m",  {label: logs, url: "https://ci.example.com/3"}]
        - [4, "test-integration", {value: FAIL,    color: red},        "15m", {label: logs, url: "https://ci.example.com/4"}]
        - [5, "deploy-staging",  {value: SKIPPED, color: gray},        "30m", {label: logs, url: "https://ci.example.com/5"}]
        - [6, "smoke-test",      {value: PASS,    color: bright_green}, "1h", {label: logs, url: "https://ci.example.com/6"}]
        - [7, "rollback",        {value: ERROR,   color: bright_red},   "2h", {label: logs, url: "https://ci.example.com/7"}]
  screen:
    title: Pipeline
    layout:
      component: jobs
```
