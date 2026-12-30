---
type: Known Limitation
title: Streams leak on screen pop
description: Streams leak on screen pop.
tags:
- limitation
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Streams leak on screen pop

**Streams leak on screen pop.** When a screen with a streaming
source is popped, the source's goroutine keeps running. v1 accepts
this; sessions are short and OS reaps subprocesses on exit. A
cleaner fix would require a "screen popped" hook in tuilib's stack
(not present today).

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Known limitations.
