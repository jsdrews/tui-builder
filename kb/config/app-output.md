---
type: Schema Reference
title: app.output
description: Settings for the output console — record limit and export directory.
tags:
- schema
- config
- app
- output
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app.output

The console is tuilib's [pkg/output](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-output.md). Routing failures there
instead of to a modal is a recorded lesson
([anti-pattern](/anti-patterns/blocking-modals-for-things-the-user-should.md)).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app.output` @ v0.10.0._[^tui-builder-docs-reference-app-md]

The console's colors come from the theme; these are its other settings.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `max_records` | int | tuilib's | — | How many entries the console keeps before dropping the oldest. |
| `export_dir` | string | tuilib's | — | Where the console writes an exported log. |

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
