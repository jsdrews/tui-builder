---
type: Schema Reference
title: app.glyphs
description: Overrides tuilib's default single-character marks (cursor, mark, expand arrows, scrollbar, sort indicators, …) everywhere.
tags:
- schema
- config
- app
- glyphs
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app.glyphs

Maps onto tuilib's [pkg/glyph](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-glyph.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app.glyphs` @ v0.10.0._[^tui-builder-docs-reference-app-md]

Every field is optional; an unset one keeps tuilib's default. They apply everywhere, including the key overlay, the action menu and the output console, and stay the same as palettes and surfaces cycle.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `cursor` | string | tuilib's | — | Marks the focused row in list, logview and the action menu. |
| `mark` | string | tuilib's | — | Marks a selected row where `markable:` is on. |
| `expand_open` | string | tuilib's | — | Disclosure arrow for an open node in tree and inspector. |
| `expand_closed` | string | tuilib's | — | Disclosure arrow for a closed node. |
| `rule` | string | tuilib's | — | The horizontal line under an inline filter. |
| `scroll_thumb` | string | tuilib's | — | Vertical scrollbar thumb. |
| `scroll_track` | string | tuilib's | — | Vertical scrollbar track. |
| `h_scroll_thumb` | string | tuilib's | — | Horizontal scrollbar thumb. |
| `h_scroll_track` | string | tuilib's | — | Horizontal scrollbar track. |
| `sort_asc` | string | tuilib's | — | Follows the sorted column's title, ascending. |
| `sort_desc` | string | tuilib's | — | Follows the sorted column's title, descending. |
| `column_sep` | string | tuilib's | — | Divides table columns. |
| `placeholder` | string | tuilib's | — | Fills a row a windowed table hasn't received yet. |
| `mask` | string | tuilib's | — | Drawn for each typed character in a masked input or prompt. |
| `activity_ok` | string | tuilib's | — | Shown when a row's work finished. |
| `activity_fail` | string | tuilib's | — | Shown when a row's work failed. |
| `activity_changed` | string | tuilib's | — | Shown when a row's work finished and changed it. |

**Validation:** each value must be exactly one character. A wider glyph
shifts every row it's drawn on, so it's rejected.

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
