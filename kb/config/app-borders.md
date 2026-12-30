---
type: Schema Reference
title: app.borders
description: Line shapes for the outlined surface (active, inactive, overlay) and slot brackets on every surface.
tags:
- schema
- config
- app
- surface
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app.borders

See tuilib's [Outlined](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/outlined.md) and [pkg/surface](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-surface.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app.borders` @ v0.10.0._[^tui-builder-docs-reference-app-md]

The line shapes are the `outlined` surface's: they apply whenever it is drawn, whether chosen, cycled to, or fallen back to from another surface. `slot_brackets` applies on every surface.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `active` | string | `normal` | — | Border shape of every component, focused or not; focus is shown by colour. |
| `inactive` | — | — | — | No longer supported, and a load error: every pane is drawn with the same lines. Set `active`. |
| `overlay` | string | `thick` | — | Border shape of what floats over a screen: the key overlay, confirm and alert dialogs, the action menu. |
| `slot_brackets` | string | `none` | — | How a pane's title meets the border line: `none` (`── title ──`), `corners` (`┐ title ┌`, reads as a tab), `tees` (`─┤ title ├─`). |

**Validation:** shapes are one of `normal`, `rounded`, `thick`,
`double`, `hidden`, `block`, `ascii`; `slot_brackets` is one of `none`,
`corners`, `tees`; `inactive` can't be set.

```yaml
app:
  glyphs: {cursor: ">", mark: "*"}
  borders: {active: rounded, overlay: double, slot_brackets: corners}
```

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
