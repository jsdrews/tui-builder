---
type: Agent Guidance
title: Don't write documentation files unless asked
description: Don't write documentation files unless asked.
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

# Don't write documentation files unless asked

**Don't write documentation files unless asked.** Update existing
docs when you change behavior; don't introduce new ones
speculatively. `README.md`, `docs/reference/`, and this file are
the canonical docs — keep them current, don't proliferate. Every
config field needs a row in `docs/reference/`;
`TestReferenceDocumentsEveryField` fails otherwise. The docs site
(`zensical.toml`, `docs/`) is built with `task docs:build`; update the
`docs/guide/` page too when a concept changes, and add new examples
to `docs/examples.md`.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Don't.
