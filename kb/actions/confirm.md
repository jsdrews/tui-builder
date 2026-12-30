---
type: Schema Reference
title: Binding confirm
description: A confirm message (or map with a default button) shown before an action runs.
tags:
- schema
- action
- modal
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Binding confirm

Rendered with tuilib's [pkg/confirm](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-confirm.md), hosted as a modal ([rule 6](/rules/rule-6-modals-are-state-in-model-rendered-via.md)).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § `confirm` @ v0.10.0._[^tui-builder-docs-reference-actions-md]

A string is the message. The map form also picks the button the dialog
starts on.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `message` | template | — | required | The question, as in the string form. |
| `default` | string | `no` | — | `no` starts on Cancel, the safe side for a destructive action; `yes` starts on Yes. |

```yaml
- key: R
  action: restart
  from: pods
  confirm: {message: "Restart ${selection}?", default: yes}
```

`default: yes` applies when the action runs from `enter`, after its
input form, or over marked rows. A single-row action picked from the
action menu is confirmed by the app shell's own dialog, which always
starts on Cancel.

**Validation:** `default` is `yes` or `no`, and the map form needs a
`message`.

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
