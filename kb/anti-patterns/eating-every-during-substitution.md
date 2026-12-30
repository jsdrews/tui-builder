---
type: Anti-pattern
title: Eating every `${...}` during substitution
description: Eating every `${...}` during substitution.
tags:
- anti-pattern
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Eating every `${...}` during substitution

**Eating every `${...}` during substitution.** An exec argv routinely
contains shell syntax that only looks like a token —
`sh -c "… | ${PAGER:-less} -R"` is a POSIX default-value expansion the
shell must receive intact. `internal/action` substitutes only
`${inputs.*}`, `${env.*}`, `${body.*}` and leaves everything else
verbatim. Eating `${PAGER:-less}` yields `| -R`, which fails nowhere
near the cause.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Anti-patterns we've already encountered.
