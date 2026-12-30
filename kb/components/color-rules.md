---
type: Component Feature
title: Color rules
description: Ordered matcher/colour pairs; the first match colours the text, and the selected-row background passes through.
tags:
- component
- color
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# Color rules

Colour values are in [colour values](/templating/color-values.md). Coloured
values must be stripped of ANSI before they become a selection
([rule 5](/rules/rule-5-always-strip-ansi-when-capturing-selection.md)).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § Color rules @ v0.10.0._[^tui-builder-docs-reference-components-md]

A rule pairs a matcher with a color. Rules are tried in order and the
first match colors the text; with no match it renders plain. The
selected-row background passes through.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `when` | string | — (always matches) | — | Exact text (case-insensitive), `~regex` (case-insensitive), or a numeric comparison: `> 5`, `<= 10`, `== 0`, `!= 0`, with an optional K/M/B/G/T suffix on the number. Empty matches everything, which makes a final default rule. |
| `color` | color | — | required | See [color values](/docs/reference/templating.md#color-values). |
| `path` | string | — (every leaf) | an `auto: true` inspector's own `color_rules` | The fields the rule applies to: a dot-path from the record root (`status`, `spec.replicas`, `items.0.state`), where `*` matches any one key or index (`items.*.state`). Only leaf values are colored. |

A `theme:` color in a rule is re-rendered when the theme cycles. On a
windowed table or an eventlog, rows already loaded keep their colors
until the next page is fetched.

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
