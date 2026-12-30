---
type: Component Kind
title: list component
description: One string per row.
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

# list component

Renders with tuilib's [pkg/list](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-list.md). Lists don't stream yet ([limitation](/limitations/list-streaming.md)).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `list` @ v0.10.0._[^tui-builder-docs-reference-components-md]

One string per row.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `items` | list of template | — | static | The rows. |
| `item` | string | — | required when source-bound | Dot-path to each element's display string. |

```yaml
regions:
  type: list
  title: Regions
  source: regions
  item: name
  filterable: true
```

## Examples

Example configs that use it: [action_prompts](/examples/action_prompts.md), [chrome](/examples/chrome.md), [colors](/examples/colors.md), [demo](/examples/demo.md), [http_github](/examples/http_github.md), [kube](/examples/kube.md), [kube2](/examples/kube2.md), [layout](/examples/layout.md), [list](/examples/list.md), [marking](/examples/marking.md), [multi](/examples/multi.md), [push_actions](/examples/push_actions.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
