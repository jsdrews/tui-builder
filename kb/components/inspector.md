---
type: Component Kind
title: inspector component
description: Label/value pairs for one record, with nested groups that expand.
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

# inspector component

Renders with tuilib's [pkg/inspector](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-inspector.md). Fields can carry [metrics](/components/metrics.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `inspector` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Label/value pairs for one record, with nested groups that expand.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `fields` | list | — | not with `auto` | The rows. See [inspector fields](/docs/reference/components.md#inspector-fields). |
| `auto` | bool | `false` | source-bound; not with `fields` | Builds the rows from whatever the source returns: maps expand into groups, arrays into `[0]`, `[1]`…, scalars render as-is. |
| `initial_depth` | int | `0` | — | Expands every group shallower than this. |

### Inspector fields

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `label` | template | — | required | The left-hand text. |
| `value` | template | — | — | Static right-hand text. Leave empty for a group header. |
| `path` | string | — | source-bound | Dot-path into the source's value; overrides `value`. |
| `color_rules` | list | — | — | Colors the value. See [color rules](/docs/reference/components.md#color-rules). |
| `children` | list | — | — | Nested fields, shown as an expandable group. |
| `metric` | map | — | source-bound; not with `value`, `path` or `color_rules` | Draws the value as a badge, ratio, bar or sparkline. See [metrics](/docs/reference/components.md#metrics). |

```yaml
pod_detail:
  type: inspector
  source: pod
  fields:
    - {label: Name, path: metadata.name}
    - label: Status
      children:
        - {label: Phase, path: status.phase, color_rules: [{when: Running, color: green}]}
        - {label: Node, path: spec.nodeName}
```

## Examples

Example configs that use it: [colors](/examples/colors.md), [http_github](/examples/http_github.md), [http_github_auth](/examples/http_github_auth.md), [http_pages](/examples/http_pages.md), [inspector](/examples/inspector.md), [inspector_auto](/examples/inspector_auto.md), [kube](/examples/kube.md), [kube_multi](/examples/kube_multi.md), [menu](/examples/menu.md), [metrics](/examples/metrics.md), [multi](/examples/multi.md), [on_cursor](/examples/on_cursor.md), [on_cursor_fs](/examples/on_cursor_fs.md), [push_actions](/examples/push_actions.md), [tabs](/examples/tabs.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
