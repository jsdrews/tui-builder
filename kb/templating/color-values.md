---
type: Template Language
title: Colour values
description: How colours are written in the schema, including theme:<token> values that follow the palette.
tags:
- templating
- color
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/templating.md
  title: 'tui-builder: docs/reference/templating.md @ v0.10.0'
---

# Colour values

Used by [color rules](/components/color-rules.md) and [colors](/components/colors.md).

## Reference

_Excerpt from [docs/reference/templating.md](/docs/reference/templating.md) § Color values @ v0.10.0._[^tui-builder-docs-reference-templating-md]

| Form | Example | Notes |
|---|---|---|
| Named | `red`, `bright_green` | `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, `gray` / `grey`, and `bright_` versions of each |
| Palette index | `"160"` | 0–255 |
| Hex | `"#ff8800"` | Not usable for `column_separator`, `header_rule` or a metric's `color`, which need a palette color. In color rules it's matched to the terminal's colors |
| Theme token | `theme:accent` | Follows the active palette, including when themes cycle: `accent`, `current`, `muted`, `subtle`, `key`, `border-active`, `border-inactive`, `bar-bg`, `bar-fg`, `info-bg`, `info-fg`, `error-bg`, `error-fg`, and for status values `success`, `warning`, `error` |

[^tui-builder-docs-reference-templating-md]: tui-builder: docs/reference/templating.md @ v0.10.0
