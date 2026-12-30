---
type: Anti-pattern
title: Hand-rolling subprocess capture
description: Hand-rolling subprocess capture.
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

# Hand-rolling subprocess capture

**Hand-rolling subprocess capture.** `dispatch()` used to run
non-interactive actions via `cmd.Run()` into two `bytes.Buffer`s. That
predates tuilib v0.19.0, which added `runner.Capture` — and the
hand-rolled version had a latent hang: with a non-`*os.File` writer,
`os/exec` spawns a copy goroutine that `Wait()` blocks on, so any
descendant outliving the process wedges the action forever. Use
`runner.CaptureWith`. It uses real `os.Pipe`s, bounds memory, preserves
per-line stdout/stderr order, sets a process group, and gives the
console's kill picker a handle.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
