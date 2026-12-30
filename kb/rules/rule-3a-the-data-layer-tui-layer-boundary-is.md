---
type: Architecture Rule
title: 'Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don''t break it'
description: The data-layer / TUI-layer boundary is enforced in CI.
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

# Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it

`scripts/check-data-layer-boundary.sh` fails the build if anything in
`internal/config`, `internal/datasource`, `internal/pipeline`,
`internal/expr`, `internal/output`, or `cmd/wrangl` transitively
imports `internal/screen`, `internal/build`, or any `tuilib` package.

If you're tempted to import a TUI helper from the data layer:

- The right move is almost always to move the helper into the data
  layer (or into a small shared `internal/*` package the data layer
  can own).
- The wrong move is to disable the boundary check or add an
  exception. Don't.
- If the import genuinely belongs in both halves (truly shared, with
  no TUI ties), that's a sign you've found a new data-layer package
  that should exist. Create it cleanly; don't reach across.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
