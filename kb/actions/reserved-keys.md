---
type: Schema Reference
title: Reserved keys in the action menu
description: Keys a binding can't use as a shortcut because the action menu or shell handles them first.
tags:
- schema
- action
- keys
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Reserved keys in the action menu

tuilib's key vocabulary is in [keys reference](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/docs/reference/keys.md) and [rule 25](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/rule-25-reserve-arrows-hjkl-for-scroll-library-wide.md).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Reserved keys @ v0.10.0._[^tui-builder-docs-reference-actions-md]

| Key | Owned by |
|---|---|
| `q` (`app.quit_key`), `ctrl+c` | quits the app |
| `ctrl+z` (`app.suspend_key`) | suspends the app |
| `?` (`app.help_key`) | opens the key overlay |
| `esc` | pops the current screen |
| `tab`, `shift+tab` | cycles focus |
| `r` | refreshes every bound source |

Every key except `enter` is a shortcut inside the action menu, so the
menu's own keys are reserved too. The menu handles them first, so a
shortcut on one would never fire:

| Key | Inside the menu |
|---|---|
| `up`, `k`, `down`, `j` | moves the cursor |
| `g`, `G` | jumps to the first or last action |
| `ctrl+u`, `ctrl+d` | scrolls half a page |

`/` and `enter` are not reserved: `/` belongs to the focused component
only while it has focus, and `enter` is the direct activation key.

```yaml
actions:
  - key: enter
    action: open_detail
    from: pods_table
    bind: {name: "${selection.Name}"}
  - action: delete_pod          # menu only
    from: pods_table
    bind: {name: "${selection.Name}"}
    confirm: "Delete ${selection.Name}?"
  - key: n
    name: new_namespace         # inline declaration
    run: [kubectl, create, namespace, "${inputs.ns}"]
    inputs: {ns: {required: true}}
```

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
