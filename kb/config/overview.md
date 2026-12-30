---
type: Schema Reference
title: Config top level
description: A config has four top-level blocks — data (read by both binaries), tui (read only by tui-builder), actions (the write side) and app.
tags:
- schema
- config
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# Config top level

Parsed by [internal/config](/packages/internal-config.md) with
[yaml.v3](/external/yaml-v3.md). How a field travels from YAML to the screen is in
[tracing a field](/playbooks/trace-yaml-field-to-pixels.md).

## Introduction

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § App, screens and layout @ v0.10.0._[^tui-builder-docs-reference-app-md]

A config has four top-level blocks. `data:` is the data layer, read by
both `wrangl` and `tui-builder`. `tui:` is the presentation layer, read
only by `tui-builder`. `actions:` is the write side, kept apart from
`data:` so nothing that re-fetches can ever re-run a mutation.

```yaml
app:
  title: Pods
data:
  sources:
    pods: {type: http, url: http://localhost:8001/api/v1/pods, root: items, refresh: 5s}
tui:
  components:
    pods_table:
      type: table
      source: pods
      columns:
        - {title: Name,  value: metadata.name}
        - {title: Phase, value: status.phase}
  screen:
    layout: {component: pods_table}
actions:
  delete_pod:
    run: [kubectl, delete, pod, "${inputs.name}"]
    inputs: {name: {required: true}}
```

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § Top level @ v0.10.0._[^tui-builder-docs-reference-app-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `app` | map | — | — | App shell settings. See [`app`](/docs/reference/app.md#app). |
| `data` | map | — | — | The data layer. Holds `sources:`, the single map of every leaf source and operator. See [`data`](/docs/reference/app.md#data). |
| `tui` | map | — | — | Components and screens. See [`tui`](/docs/reference/app.md#tui). Ignored by `wrangl`. |
| `actions` | map of action | — | — | Named units of work, bound to keys by screens. See [actions.md](/docs/reference/actions.md). |

### `data`

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `sources` | map of source | — | — | Every data entry, keyed by name. Each entry's `type:` picks a leaf kind ([sources.md](/docs/reference/sources.md)) or an operator ([pipelines.md](/docs/reference/pipelines.md)). Components and `wrangl` address entries by these names. |
| `presets` | map of preset | — | — | Named, partial leaf sources that sources `extends:` to share settings. A preset produces nothing and can't be bound or run. See [presets](/docs/reference/sources.md#presets). |

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
