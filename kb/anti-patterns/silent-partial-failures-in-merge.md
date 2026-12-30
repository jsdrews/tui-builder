---
type: Anti-pattern
title: Silent partial failures in `merge`
description: Silent partial failures in `merge`.
tags:
- anti-pattern
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Silent partial failures in `merge`

**Silent partial failures in `merge`.** Fixed by returning
`(data, error)` simultaneously on `on_error: skip` so the user sees
both halves. Any new composer-style source should follow this
pattern.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
