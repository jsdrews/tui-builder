---
type: Schema Reference
title: app.keys
description: Remaps navigation keys in every list, table and tree by binding name; there are no per-component keymaps.
tags:
- schema
- config
- keys
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app.keys

Maps onto tuilib's `Options.Keys` ([rule 26](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/rule-26-override-component-keybindings-via-options-keys.md)).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app.keys` @ v0.10.0._[^tui-builder-docs-reference-app-md]

Remaps navigation keys in every list, table and tree, by binding name.
Each value is one key or a list of keys, and replaces that binding's
default keys. There are no per-component keymaps: a remap is a habit,
not a per-pane choice.

| Binding | Default | On |
|---|---|---|
| `up`, `down` | `↑`/`k`, `↓`/`j` | list, table, tree |
| `top`, `bottom` | `g`, `G` | list, table, tree |
| `half_up`, `half_down` | `ctrl+u`, `ctrl+d` | list, table |
| `filter` | `/` | list, table; on a tree, its `/` search |
| `mark`, `mark_all`, `clear_marks`, `mark_range` | `x`, `A`, `D`, `X` | list, table, tree with `markable:` |
| `sort_prev`, `sort_next`, `sort_dir` | `[`, `]`, `s` | table |
| `col_prev`, `col_next` | `shift+left`, `shift+right` | table |

```yaml
app:
  keys:
    up: [k, up]
    down: [j, down]
    filter: /
```

**Validation:** names must be from the table; each needs at least one
key; a key can't be one the shell or the screen already owns (the
quit, suspend, help, console, theme and menu keys, `ctrl+c`, `esc`,
`tab`, `shift+tab`, `r`).

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
