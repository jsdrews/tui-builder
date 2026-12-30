---
type: Testing Practice
title: Real-binary smoke verification
description: task verify:smoke builds the three binaries and drives them in tmux the way a user does, one function per user-facing feature.
tags:
- testing
- verification
- tmux
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
---

# Real-binary smoke verification

CI runs it as the `smoke` job. The agent-facing instructions are the
[verify-tui-builder skill](/agent-skills/verify-tui-builder/SKILL.md) and its
[feature notes](/agent-skills/verify-tui-builder/features/README.md).
Scripts live in [verify/smoke](https://github.com/jsdrews/tui-builder/tree/v0.10.0/verify/smoke)
and [verify/vtb](https://github.com/jsdrews/tui-builder/tree/v0.10.0/verify/vtb).
