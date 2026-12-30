---
type: Architecture Rule
title: 'Rule 3: The `Source` interface is the universal contract. Don''t extend it lightly'
description: The `Source` interface is the universal contract.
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

# Rule 3: The `Source` interface is the universal contract. Don't extend it lightly

Adding a new source type means writing one Go file (~50 LOC) that
satisfies `Source` (and optionally `StreamingSource`). It does NOT
mean changing the screen, the bindings, or any other source. That's
the whole point of having one interface.

If you find yourself wanting to extend the `Source` interface itself —
stop. Most "I need richer source semantics" are actually:

- "I need a new field on the source's config" — add to `cfg.Source`
- "I need to compose sources" — that's `merge` (leaf) or `union` (operator)
- "I need transformations" — that's an operator pipeline (filter /
  project / derive / sort / cache), or wrap with `exec` if the
  transform belongs in a CLI

Two extensions have cleared that bar, both for a genuinely different
lifecycle rather than richer configuration:

- `StreamingSource` — push-based events instead of snapshots.
- `WindowedSource` — the set is bigger than anyone wants to hold, so
  "give me everything" isn't a question the source can answer. The
  request carries which rows, matching what, in what order, and the
  answer changes as the user scrolls and types.

Note what adding `exec` windowing did NOT touch: `internal/screen` and
`internal/build` needed zero changes, because they only ever knew
`ds.WindowedSource`. That's the interface doing its job — a third
windowed kind should cost one file in `internal/datasource` plus its
validator, and nothing else.

Don't add a third without a comparable structural reason.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
