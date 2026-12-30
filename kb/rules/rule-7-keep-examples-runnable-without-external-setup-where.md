---
type: Architecture Rule
title: 'Rule 7: Keep examples runnable without external setup where possible'
description: Keep examples runnable without external setup where possible.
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

# Rule 7: Keep examples runnable without external setup where possible

Examples are the primary documentation. An example that requires the
user to spin up a cluster / get an API token / install something is
costly. Default to examples that work out of the box (file sources,
synthesized exec output, public unauthenticated APIs like
jsonplaceholder or coingecko). Reserve external-setup examples (kube,
authenticated APIs) for things that can't be demoed otherwise.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
