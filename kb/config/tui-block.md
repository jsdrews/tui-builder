---
type: Schema Reference
title: tui block
description: components, plus exactly one of screen or screens (with initial).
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

# tui block

See [screens](/config/screens.md), [tabs](/config/tabs.md),
[layout nodes](/config/layout-nodes.md) and [components](/components/overview.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `tui` @ v0.10.0._[^tui-builder-docs-reference-app-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `components` | map of component | — | — | Every component, keyed by name. Layouts place them by name. See [components.md](/docs/reference/components.md). |
| `screen` | screen | — | not with `screens` | Single-screen mode: the one screen the app shows. |
| `screens` | map of screen | — | not with `screen`; needs `initial` | Multi-screen mode: screens keyed by name, reached by push actions. |
| `initial` | string | — | required with `screens` | The name of the root screen in `screens:`. |

**Validation:** exactly one of `screen:` and `screens:` is set;
`initial:` names a defined screen.

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
