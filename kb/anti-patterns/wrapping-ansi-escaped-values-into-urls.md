---
type: Anti-pattern
title: Wrapping ANSI-escaped values into URLs
description: Wrapping ANSI-escaped values into URLs.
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

# Wrapping ANSI-escaped values into URLs

**Wrapping ANSI-escaped values into URLs.** Fixed via `xansi.Strip`
at selection capture. Any new selection-flow code path must do the
same.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
