---
type: Example Config
title: tree_source.yaml
description: data-driven tree with live updates.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tree_source.yaml
tags:
- example
- file
- tree
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-tree-source-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tree_source.yaml
  title: 'tui-builder: examples/tree_source.yaml @ v0.10.0'
---

# tree_source.yaml

data-driven tree with live updates.

It declares data sources of kind [`file`](/source-kinds/file.md); components of kind [`tree`](/components/tree.md).

Run it with `tui-builder examples/tree_source.yaml`, or inspect its data layer with `wrangl examples/tree_source.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
tree_source.yaml — data-driven tree with live updates.

Feature A from the tui-builder integration batch: `type: tree` now
accepts a `source:` binding. The tree rebuilds in place on every
fetch via tuilib.tree.SetRoot — expand state and cursor survive
refreshes, so periodic polling doesn't clobber the view.

Two shapes:

  Flat (leaves under root):
    tree:
      source: <name>
      label:  <dot-path>         # each leaf's display label

  Grouped (parents per bucket, leaves under each parent — kubectl-shape):
    tree:
      source:   <name>
      label:    <dot-path>       # leaf label
      group_by: <dot-path>       # bucket by this value

This example uses the same fixture as `file_fixture.yaml` (a flat list
of people) and buckets by `team`, producing:

  engineering
  ├── Platform
  │   ├── Ada Lovelace
  │   ├── Alan Turing
  │   └── Donald Knuth
  ├── Engineering
  │   └── Grace Hopper
  ├── Reliability
  │   └── Margaret Hamilton
  └── ...

Edit examples/fixtures/people.json in another window while this is
running (`refresh: 5s`) — cursor + expand state survive each reload.
```

## Config

```yaml
# tree_source.yaml — data-driven tree with live updates.
#
# Feature A from the tui-builder integration batch: `type: tree` now
# accepts a `source:` binding. The tree rebuilds in place on every
# fetch via tuilib.tree.SetRoot — expand state and cursor survive
# refreshes, so periodic polling doesn't clobber the view.
#
# Two shapes:
#
#   Flat (leaves under root):
#     tree:
#       source: <name>
#       label:  <dot-path>         # each leaf's display label
#
#   Grouped (parents per bucket, leaves under each parent — kubectl-shape):
#     tree:
#       source:   <name>
#       label:    <dot-path>       # leaf label
#       group_by: <dot-path>       # bucket by this value
#
# This example uses the same fixture as `file_fixture.yaml` (a flat list
# of people) and buckets by `team`, producing:
#
#   engineering
#   ├── Platform
#   │   ├── Ada Lovelace
#   │   ├── Alan Turing
#   │   └── Donald Knuth
#   ├── Engineering
#   │   └── Grace Hopper
#   ├── Reliability
#   │   └── Margaret Hamilton
#   └── ...
#
# Edit examples/fixtures/people.json in another window while this is
# running (`refresh: 5s`) — cursor + expand state survive each reload.
app:
  surface: filled
  title: Team tree
  theme: nord

data:
  sources:
    people:
      type:    file
      path:    examples/fixtures/people.json
      root:    people      # extract the list from `{"people": [...]}`
      refresh: 5s

tui:
  components:
    org:
      type:          tree
      title:         Team tree
      searchable:    true
      initial_depth: 2
      source:        people
      root_label:    engineering
      group_by:      team    # bucket by this field
      label:         name    # leaves show this field
  screen:
    title: Org
    layout:
      component: org
```
