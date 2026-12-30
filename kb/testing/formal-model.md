---
type: Testing Practice
title: Formal model of cursor-driven fetch ordering
description: task verify:formal model-checks with TLA+/TLC that an on_cursor or on_input pane ends up showing data for the row the user is on now, whatever order fetches answer in.
tags:
- testing
- formal-methods
- tla-plus
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
---

# Formal model of cursor-driven fetch ordering

CI runs it as the `formal` job, and it passes when each config gives its *expected*
result, which today includes a known violation (#141). The model lives in
[verify/cursor-fetch-order](/docs/verify/cursor-fetch-order.md). The agent
skill is [verify-cursor-fetch-order](/agent-skills/verify-cursor-fetch-order/SKILL.md).
It covers [on_cursor](/components/on-cursor.md) and
[on_input](/components/on-input.md), using [TLA+](/external/tla-plus.md).
