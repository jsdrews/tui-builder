---
type: Component Feature
title: on_input
description: Refetches a component's source when an input on the same screen commits, binding the input values into the source's parameters.
tags:
- component
- input
- parameters
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# on_input

See [input component](/components/input.md) and [the formal model](/testing/formal-model.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `on_input` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Refetches this component's source when an [input](/docs/reference/components.md#input) on
the same screen commits, binding their values into the source's
`parameters:`. Use it on a component with no cursor driver; it's fetched
with the inputs' `initial` values when the screen opens.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `bind` | map of template | — | required | Maps source parameters to templates over `${input.NAME}`, plus `${env.*}`. |

**Validation:** the component has a `source:` that declares each bound
parameter; `${input.NAME}` names an input on this screen; a
parameter can't be bound by both `on_input` and `on_cursor`.

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
