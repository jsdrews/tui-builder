---
type: Schema Reference
title: Shell keys
description: The app-wide keys (quit, help, theme, surface, output, actions, suspend), mouse and double-click settings, and their validation rules.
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

# Shell keys

The shell is tuilib's [app shell](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/docs/guide/app-shell.md). Keys reserved inside the
action menu are listed in [reserved keys](/actions/reserved-keys.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § Shell keys @ v0.10.0._[^tui-builder-docs-reference-app-md]

**Validation:** `quit_key` and `help_key` can't be `-`. Two shell
features can't share a key, and none can be `esc`, `tab`, `shift+tab` or
`r`. `mouse` is `click` or `off`; `double_click` is a positive duration;
`form_spacing` and `output.max_records` can't be negative.

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
