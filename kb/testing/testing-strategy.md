---
type: Testing Practice
title: Testing strategy
description: Pick the lowest-fidelity test that catches the regression — unit tests for sources and build helpers, the app-shell e2e drain loop, tmux smoke journeys, and the TLA+ model.
tags:
- testing
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Testing strategy

See [real-binary smoke verification](/testing/smoke-verification.md) and
[the formal model](/testing/formal-model.md).

## Testing (AGENTS.md)

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Testing @ v0.10.0._[^tui-builder-agents-md]

Patterns in `internal/datasource/source_test.go` and
`internal/screen/`:

- **Unit tests for sources** use direct `Build()` + `Fetch()` calls,
  no app shell. Use `httptest.Server` for http; `sh -c 'echo …'` for
  exec; in-memory or `t.TempDir()` for file. See `TestMergeFanout`,
  `TestMergeWithRootedChildren`.
- **End-to-end through the app shell** — spin up stub servers, build
  a `cfg.Config`, construct the screen, wrap in `app.New`, send
  `tea.WindowSizeMsg`, then drain the cmd queue with a bounded
  iteration counter, then assert on `m.View()`. See
  `multi_e2e_test.go`. The cmd-queue drain pattern handles
  `tea.BatchMsg` by unpacking it inline — copy that loop verbatim.
- **TTY-dependent runs** — anything that calls `tea.NewProgram(...).Run()`
  will fail in headless environments with "could not open a new TTY".
  Smoke-test by parsing-and-immediately-erroring; assert on the early
  output via `head -1`. See the per-example smoke loop in commit
  history.

- **Real-binary journeys** — `task verify:smoke` (`verify/smoke`) builds
  the three binaries and drives them in tmux the way a user does: keys in,
  screen text out, side effects checked on disk. CI runs it as the `smoke`
  job. One function per user-facing feature. The why and the gotchas for
  each live in `.cursor/skills/verify-tui-builder/features/`. Use
  `verify/vtb` directly for a one-off proof the script doesn't cover.
- **Formal model** — `task verify:formal` model-checks cursor-driven
  fetch ordering with TLA+ (`verify/cursor-fetch-order/`). CI runs it as
  the `formal` job. It passes when each config gives its *expected*
  result, and today that includes a known violation (#141). A change to
  the code it covers updates the model and its sync commit in the same
  change. Its README says how.

When adding a feature, always pick the lowest-fidelity test that
catches regressions: unit-test the source / build helper / template
substitution before reaching for an end-to-end harness.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
