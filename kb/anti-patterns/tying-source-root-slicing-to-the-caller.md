---
type: Anti-pattern
title: Tying source root slicing to the caller
description: Tying source root slicing to the caller.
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

# Tying source root slicing to the caller

**Tying source root slicing to the caller.** Previously screen.go
did `Get(msg.data, entry.root)` after fetch — broke merge because
children's roots never applied. Fixed by moving root into `Fetch`.
Don't move it back out.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
