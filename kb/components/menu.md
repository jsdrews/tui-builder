---
type: Component Kind
title: menu component
description: A grouped list of screens to open, for configs with more sections than tabs can hold.
tags:
- component
- navigation
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# menu component

Vocabulary: [menu](/glossary/menu.md) (not the action menu). Renders with
tuilib's [pkg/menu](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-menu.md); tuilib's
[rule 36](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/rule-36-for-a-set-of-places-to-go.md) is the library-side guidance.

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `menu` @ v0.10.0._[^tui-builder-docs-reference-components-md]

A list of screens to open, for a config with more sections than tabs can
hold: put a menu on a home screen and give each section a screen of its
own. `enter` or a double click opens the focused item (pushing its
screen; `esc` comes back), `/` filters on label and group, and `[` / `]`
jump between groups. A menu can sit next to other components on any
screen or tab.

Its `items:` are maps, not strings:

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `label` | string | — | required | The item's text. The filter matches it, and the group. |
| `screen` | string | — | required | The screen in `tui.screens` the item opens. |
| `group` | string | — | — | The heading the item sits under. Headings appear once the items name two or more groups; items with no group go last, under `other`. |
| `description` | string | — | — | Drawn dimmed beside the label, cut off when space runs out. Not searched. |
| `bind` | map of template | — | — | Fills the destination's source `parameters:`, as a push binding's `bind:` does. Literals or `${env.*}` only: a menu has no selection. |

```yaml
home_menu:
  type: menu
  title: Sections
  items:
    - {group: database, label: "postgres › instance", screen: db_pg_instance, description: "GET /…/instance"}
    - {group: database, label: "mysql › instance",    screen: generic_instance, bind: {engine: mysql}}
```

**Validation:** a menu takes no `source:` and needs at least one item;
each item needs `label` and a `screen` that exists in `tui.screens` (so
a single-`screen:` config can't have one); `bind:` values can't use
`${selection.*}`, `${input.*}` or any token but `${env.*}`. A menu owns
`enter`, so it can't be an action binding's `from:`, and a screen-wide
`enter` binding doesn't fire while a menu has focus.

## Examples

Example configs that use it: [menu](/examples/menu.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
