---
type: Architecture Rule
title: 'Rule 8: Comment WHY, not WHAT'
description: Comment WHY, not WHAT.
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

# Rule 8: Comment WHY, not WHAT

Code in this repo has a high "comment density that explains the
non-obvious." Maintain that bar. Examples worth keeping:

- Why we strip ANSI before capturing selection (color leaks into URLs)
- Why each source applies its own root in Fetch (merge composition)
- Why `interactive: false` exists for actions (no alt-screen flicker
  for one-shot commands)
- Why merge returns (data, partial-error) on `on_error: skip` (silent
  failures hide unreachable clusters)

Don't write comments that restate the code. Do write comments that
explain why the obvious-looking alternative was wrong.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
