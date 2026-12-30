---
type: Architecture Rule
title: 'Rule 5: Always strip ANSI when capturing selection'
description: Always strip ANSI when capturing selection.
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

# Rule 5: Always strip ANSI when capturing selection

`color_rules` wrap values with ANSI escapes for display. When that
value flows into `${selection.*}` it must be the logical value, not
the wrapped string. `screen.selectionFrom` calls `xansi.Strip` on
every captured cell / item. Preserve this on any new selection path.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
