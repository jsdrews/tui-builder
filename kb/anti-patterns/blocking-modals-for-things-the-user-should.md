---
type: Anti-pattern
title: Blocking modals for things the user should be able to re-read
description: Blocking modals for things the user should be able to re-read.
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

# Blocking modals for things the user should be able to re-read

**Blocking modals for things the user should be able to re-read.** The
statusbar's centre slot wipes on the next keypress, which is why error
modals existed. tuilib v0.19.0's `pkg/output` is the real fix: a ring
buffer, a screen, and a persistent unread badge that does NOT wipe.
Route failures to `app.ErrorDetail`, not a modal.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
