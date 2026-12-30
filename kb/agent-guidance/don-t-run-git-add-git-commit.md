---
type: Agent Guidance
title: Don't run `git add`, `git commit`, or `git push`
description: Don't run `git add`, `git commit`, or `git push`
tags:
- agent-guidance
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Don't run `git add`, `git commit`, or `git push`

**Don't run `git add`, `git commit`, or `git push`** without explicit
user instruction. The user owns the staging set, commit boundaries,
and push timing. Read-only git inspection (`git status`, `git diff`,
`git log`) is fine anytime.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Don't.
