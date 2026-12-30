---
type: Component Feature
title: colors (per-component overrides)
description: Overrides individual theme colours on one component; theme:<token> values follow the palette as themes cycle.
tags:
- component
- color
- theme
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# colors (per-component overrides)

See [colour values](/templating/color-values.md) and [palette](/glossary/palette.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `colors` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Overrides individual theme colors on one component. Unset fields keep
the theme's. Values are [color values](/docs/reference/templating.md#color-values),
including `theme:<token>`, which follows the palette when themes cycle.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `border_active` | color | theme | all | Border color when focused. |
| `border_inactive` | color | theme | all | Border color when unfocused. |
| `spinner` | color | theme | all | The loading spinner. |
| `selected` | color | theme | list | The focused item. |
| `selected_fg` | color | theme | table, eventlog | Focused row text. |
| `selected_bg` | color | theme | table, eventlog | Focused row background. |
| `header` | color | theme | table | Header text. |
| `cell` | color | theme | table, eventlog | Ordinary cell text. |
| `column_separator` | color | theme | table | The line between columns. Palette colors only (named or 0–255). |
| `header_rule` | color | theme | table | The line under the header. Palette colors only. |
| `label` | color | theme | inspector | Field labels. |
| `value` | color | theme | inspector | Field values. |
| `match` | color | theme | inspector, logview, tree | Search-match highlight. |
| `current_line_bg` | color | theme | inspector, logview, tree | Background of the cursor line. |
| `mark` | color | theme | list, table, tree | The ✓ on a marked row that isn't under the cursor. |
| `gutter` | color | theme | logview, eventlog | The line-number or position gutter. |
| `new` | color | theme | eventlog | Positions of items that just loaded. |

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
