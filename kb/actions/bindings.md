---
type: Schema Reference
title: Bindings
description: A screen's actions list ties registry actions (or inline ones) to keys and to focused or marked rows.
tags:
- schema
- action
- binding
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Bindings

Vocabulary: [binding](/glossary/binding.md), [action group](/glossary/action-group.md).
See [confirm](/actions/confirm.md) and [reserved keys](/actions/reserved-keys.md).
Action argv substitutes at dispatch time, so the current selection wins
([rule 4](/rules/rule-4-selection-substitution-happens-at-push-time-not.md)).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Bindings @ v0.10.0._[^tui-builder-docs-reference-actions-md]

A screen's `actions:` list binds actions to that screen. A binding names
a registry action with `action:`, or declares one inline with `name:`
plus the action fields; inline declarations are moved into the top-level
map at load, so the two forms behave identically.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `action` | string | — | not with an inline declaration | The registry action this binding fires. |
| `name` | string | — | required for an inline declaration | The registry name the inline action gets. |
| `key` | string | — (menu only) | — | `enter` fires directly (a double click is its mouse form). Any other key is a shortcut inside the action menu. Omit it to list the action in the menu only. |
| `label` | string | action name; a push: `open <screen>` | — | The action's name in the menu and help. |
| `group` | string | `read` for a push or an http `GET` / `HEAD`; `write` for any other http method; none for exec | — | The heading the binding sits under in the action menu. Headings appear only when a screen's menu has two or more groups; bindings with no group go last, under `other`. `tab` / `shift+tab` jump between groups in the menu. |
| `from` | string | — | see validation | The list, table, tree or eventlog whose focused row supplies `${selection.*}` (or whose marked rows a `multi` action runs over). |
| `bind` | map of template | — | — | Fills the action's `inputs:` (or, on a push, the destination's source `parameters:`) from `${selection.*}` and `${env.*}`. |
| `confirm` | template or map | — | — | Shows a yes/no dialog before running. Takes `${selection.*}` and `${inputs.*}` (resolved values, after the form). The map form, `{message: …, default: yes}`, starts the dialog on Yes; the default is `no` (Cancel). See [`confirm`](/docs/reference/actions.md#confirm). |
| `interactive` | bool | `false` | exec | Hands the terminal to the process (vim, ssh, `kubectl exec`) instead of capturing its output into the console. |
| `notice` | template | — | `interactive` | Printed once after the TUI suspends, before the process starts. |

**Validation:**

- A `key` can't be reserved or one of the menu's own keys (below), can't be
  any shell key as configured (`app.quit_key`, `app.suspend_key`,
  `app.help_key`, `app.actions_key`, `app.output_key`, `app.theme_key`),
  and can't repeat on one screen.
- `from:` is required when `bind:` or `confirm:` reads `${selection…}`,
  or the action is a push, and forbidden otherwise. It must be a list,
  table, tree or eventlog placed on this screen.
- Every `bind:` key is a declared input (except on a push).
- `interactive: true` isn't allowed on http actions or with `multi`.

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
