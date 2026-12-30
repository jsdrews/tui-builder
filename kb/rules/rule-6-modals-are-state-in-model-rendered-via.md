---
type: Architecture Rule
title: 'Rule 6: Modals are state in `Model`, rendered via `ZStack` in `Layout()`'
description: Modals are state in `Model`, rendered via `ZStack` in `Layout()`.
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

# Rule 6: Modals are state in `Model`, rendered via `ZStack` in `Layout()`

The pattern for a new modal (in addition to the existing `confirm` /
`alert`):

- Field on `Model`: `xModal *xyz.Model`
- Add a branch in `Layout()` returning
  `ZStack(body, Center(W, H, Sized(m.xModal)))`
- Intercept its result message (e.g. `xyz.DismissedMsg`) at the top
  of `Update`
- Forward all other messages to the modal while it's up
- Add it to `IsCapturingKeys` so the app shell suppresses globals
  while it's open

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
