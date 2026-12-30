---
type: Anti-pattern
title: Stdout tee to the terminal for action errors
description: Stdout tee to the terminal for action errors.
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

# Stdout tee to the terminal for action errors

**Stdout tee to the terminal for action errors.** Old behavior wrote
subprocess stderr to both the alt-screen AND a buffer. Caused
garbled output behind the alert modal. Fixed by capturing stderr
only to the buffer; alert shows it cleanly.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
