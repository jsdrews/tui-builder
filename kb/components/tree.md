---
type: Component Kind
title: tree component
description: A hierarchy with expand and collapse; static trees declare root, source-bound trees build nodes from the data.
tags:
- component
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# tree component

Renders with tuilib's [pkg/tree](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-tree.md). See the [tree limitation](/limitations/tree-streaming-tree-data-binding.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `tree` @ v0.10.0._[^tui-builder-docs-reference-components-md]

A hierarchy with expand and collapse. Static trees declare `root:`;
source-bound trees build nodes from the data.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `root` | node | — | required when static | The root node: `label` (template) and `children` (a list of nodes). |
| `label` | path | — | required when source-bound | Dot-path to each node's display label. |
| `children` | path | — | source-bound; not with `group_by` | Dot-path on each node to its list of child nodes, for nested data (filesystem trees, org charts). Nodes with none are leaves. |
| `group_by` | path | — | source-bound; not with `children` | Buckets a flat list by this value; each bucket becomes a parent node labelled with it (e.g. `group_by: kind`). |
| `root_label` | template | `title`, then the source name | source-bound | Label of the root node. Kept stable across refreshes so expansion state survives. |
| `initial_depth` | int | `0` | — | Expands every node shallower than this: `0` root only, `1` root expanded, `2` one level more. |

Cursor and expansion state survive refreshes.

```yaml
by_team:
  type: tree
  title: People
  source: people
  label: name
  group_by: team
  initial_depth: 1
  searchable: true
```

## Examples

Example configs that use it: [chrome](/examples/chrome.md), [marking](/examples/marking.md), [on_cursor_fs](/examples/on_cursor_fs.md), [tree](/examples/tree.md), [tree_source](/examples/tree_source.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
