---
type: Agent Skill
title: verify-cursor-fetch-order
description: Model-checks (TLA+/TLC) that a tui-builder pane driven by `on_cursor:` or `on_input:` ends up showing the data for the row or input the user is on now, not a row they already left, whatever order the fetches answer in. Use when changing handleCursorChange / startCursorFetch / applyCursorFetch / commitInput in internal/screen, cursorFetchMsg, ParamCache.FetchOrLoad, or how replies reach Update.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-cursor-fetch-order/SKILL.md
tags:
- docs
- tui-builder
- skills
- verify-cursor-fetch-order
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cursor-skills-verify-cursor-fetch-order-skill-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-cursor-fetch-order/SKILL.md
  title: 'tui-builder: .cursor/skills/verify-cursor-fetch-order/SKILL.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-cursor-fetch-order/SKILL.md
---

# Verify cursor-driven fetch ordering

The check is a repo tool. Humans run the same command, and CI runs it as the `formal` job.

1. Read `verify/cursor-fetch-order/README.md` in full. It has the property, the expected results, how to read a counterexample, the steps for a change, and the coverage record with its sync commit.
2. Run `task verify:formal`.
3. Read every TLC result (`/tmp/verify-cursor-fetch-order/<config>.out`) with the pstack `/statechart` skill. It gives the shortest path to a violation in plain words, and a chart on a pass.
4. When you change covered code, follow "When a change touches this code" in the README. Update the model, the expectations in `check`, and the sync commit in the same change.
