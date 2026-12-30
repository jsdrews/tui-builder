---
type: Anti-pattern
title: Calling `SetLoading(true)` on every poll refresh
description: Calling `SetLoading(true)` on every poll refresh.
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

# Calling `SetLoading(true)` on every poll refresh

**Calling `SetLoading(true)` on every poll refresh.** Causes
flicker. The first fetch is allowed; subsequent fetches swap data
in place without touching loading state. The `entry.loaded` flag in
`screen.Model` gates this.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
