---
type: Anti-pattern
title: Backgrounding subprocesses via task on macOS
description: Backgrounding subprocesses via task on macOS.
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

# Backgrounding subprocesses via task on macOS

**Backgrounding subprocesses via task on macOS.** `nohup` + `disown`
+ closed stdin isn't enough; task's shell cleanup reaps the child.
Solution: foreground tasks per terminal. Don't try to revive the
background pattern without a different mechanism (e.g., `setsid`
via util-linux, or a tiny daemonize helper binary).

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
