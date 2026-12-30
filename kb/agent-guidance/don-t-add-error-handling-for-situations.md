---
type: Agent Guidance
title: Don't add error handling for situations that can't happen
description: Don't add error handling for situations that can't happen.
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

# Don't add error handling for situations that can't happen

**Don't add error handling for situations that can't happen.**
Internal calls are trusted; validation happens at config-load time.
Don't sprinkle defensive checks on internal call sites — they
obscure the real edges of the system.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Don't.
