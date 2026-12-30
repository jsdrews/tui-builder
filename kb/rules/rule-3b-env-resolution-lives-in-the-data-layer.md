---
type: Architecture Rule
title: 'Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it'
description: '`${env.*}` resolution lives in the data layer, and each entry point calls it.'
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

# Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it

`Config.SubstituteEnv()` (internal/config/env.go) resolves every
`${env.*}` token in one walk. `cmd/wrangl` calls it right after Load;
`cmd/tui-builder` calls it after `app.prompts:` have been collected and
`os.Setenv`'d, which is why it can't simply live inside `Load` — that
would freeze prompt-backed vars to empty before the prompt ran.

It lives in `internal/config` rather than `internal/build` because
`cmd/wrangl` may not import the TUI layer. When it *did* only live in
`internal/build`, `wrangl` silently emitted configs with literal
`${env.HOST}` in their URLs while `tui-builder` resolved them — the same
config behaving differently depending on which binary opened it, with a
correct-looking load-time warning either way. That is the shape rule 3a
is warning about: a helper both halves need, stranded on the TUI side.

The load-time reference scan (the "unset and not declared" warning) and
the substituter share one walker, `walkTemplates`. Keep it that way. As
two walks they drifted, and the scanner warned about fields the
substituter never touched.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
