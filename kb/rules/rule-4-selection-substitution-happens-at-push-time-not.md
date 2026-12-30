---
type: Architecture Rule
title: 'Rule 4: Selection substitution happens at push time, not fetch time'
description: Selection substitution happens at push time, not fetch time.
tags:
- rule
- architecture
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Rule 4: Selection substitution happens at push time, not fetch time

`${selection.*}` tokens substitute when a screen is pushed — they
become baked-in static strings in the pushed screen's config. The
substitution machinery lives in `internal/build/template.go`. Action
argv is the exception: it substitutes at dispatch time (when the user
hits the action key), so the focused row's *current* selection wins.

When adding new fields that can carry templates, decide consciously
between push-time and dispatch-time. Most new fields want push-time.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
