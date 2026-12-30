---
type: Example Config
title: tree.yaml
description: hierarchical view with expand / collapse / search.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tree.yaml
tags:
- example
- tree
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-tree-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tree.yaml
  title: 'tui-builder: examples/tree.yaml @ v0.10.0'
---

# tree.yaml

hierarchical view with expand / collapse / search.

It declares components of kind [`tree`](/components/tree.md).

Run it with `tui-builder examples/tree.yaml`, or inspect its data layer with `wrangl examples/tree.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
tree.yaml — hierarchical view with expand / collapse / search.

Keys when focused:
  ↓/j ↑/k          cursor
  →/l              expand (or descend into already-expanded children)
  ←/h              collapse (or jump to parent)
  space            toggle
  E / C            expand-all / collapse-all
  g / G            top / bottom
  /                search (esc clears)
  n / N            next / previous match
  \                filter mode — hides non-matching subtrees

Schema:
  root:             recursive {label, children} structure (required)
  searchable:       enable /
  initial_depth:    0=root only, 1=root expanded, 2=root + first level, …
  initial_query:    pre-populate the search query
```

## Config

```yaml
# tree.yaml — hierarchical view with expand / collapse / search.
#
# Keys when focused:
#   ↓/j ↑/k          cursor
#   →/l              expand (or descend into already-expanded children)
#   ←/h              collapse (or jump to parent)
#   space            toggle
#   E / C            expand-all / collapse-all
#   g / G            top / bottom
#   /                search (esc clears)
#   n / N            next / previous match
#   \                filter mode — hides non-matching subtrees
#
# Schema:
#   root:             recursive {label, children} structure (required)
#   searchable:       enable /
#   initial_depth:    0=root only, 1=root expanded, 2=root + first level, …
#   initial_query:    pre-populate the search query
app:
  surface: filled
  title: Tree Demo
  theme: nord

tui:
  components:
    project:
      type: tree
      title: Project
      searchable: true
      initial_depth: 2
      root:
        label: tui-builder
        children:
          - label: cmd
            children:
              - label: tui-builder
                children:
                  - {label: main.go}
          - label: internal
            children:
              - label: build
                children:
                  - {label: component.go}
                  - {label: layout.go}
              - label: config
                children:
                  - {label: config.go}
                  - {label: load.go}
              - label: screen
                children:
                  - {label: screen.go}
          - label: examples
            children:
              - {label: demo.yaml}
              - {label: list.yaml}
              - {label: table.yaml}
              - {label: table_columns.yaml}
              - {label: table_styled.yaml}
              - {label: logview.yaml}
              - {label: tree.yaml}
              - {label: layout.yaml}
              - {label: themes.yaml}
          - label: docs
            children:
              - {label: components.md}
          - {label: go.mod}
          - {label: go.sum}
  screen:
    title: Project tree
    layout:
      component: project
```
