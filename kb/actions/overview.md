---
type: Concept
title: Actions
description: The write side — named units of work in the top-level actions map, kept out of data.sources because sources are re-fetched on a timer and on r.
tags:
- action
- write-side
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
- id: tui-builder-docs-guide-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/guide/actions.md
  title: 'tui-builder: docs/guide/actions.md @ v0.10.0'
---

# Actions

Vocabulary: [action](/glossary/action.md), [input](/glossary/input.md),
[binding](/glossary/binding.md), [action group](/glossary/action-group.md).
[internal/action](/packages/internal-action.md) resolves an action and
normalises its result. It does not run exec actions; the TUI runs those through tuilib's
[pkg/runner](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-runner.md). Kinds: [exec](/actions/exec-actions.md),
[http](/actions/http-actions.md), [push](/actions/push-actions.md).
`wrangl --list-actions` and `--describe-action` inspect actions without running them.
The narrative guide is [actions](/docs/guide/actions.md).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Actions @ v0.10.0._[^tui-builder-docs-reference-actions-md]

Actions are the write side: named units of work in the top-level
`actions:` map. They are kept out of `data.sources:` on purpose, since
sources are re-fetched on a timer, on `r` and on screen re-entry, and a
re-fetch must never re-run a mutation.

The work is split in two:

- An **action** says what to run, what typed inputs it needs, and how to
  tell success from failure. It never reads a selection, so it can be
  reused on any screen, and `wrangl --list-actions` can describe it.
- A **binding**, on a screen, says which key fires it, which component's
  focused row fills its inputs, and whether to confirm first.

```yaml
actions:
  restart:
    description: Restart a deployment
    run: [kubectl, rollout, restart, "deployment/${inputs.name}", -n, "${inputs.ns}"]
    inputs:
      name: {required: true}
      ns:   {default: default}
    message: "restarted ${inputs.name}"

tui:
  screen:
    layout: {component: deployments}
    actions:
      - key: R
        action: restart
        from: deployments
        bind: {name: "${selection.Name}", ns: "${selection.Namespace}"}
        confirm: "Restart ${selection.Name}?"
```

Every action a screen binds appears in the action menu (`a`, see
`app.actions_key`), with its shortcut and, when it can't run, the
reason. `enter` (or a double click) fires its binding directly.

## The action menu

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § The action menu @ v0.10.0._[^tui-builder-docs-guide-actions-md]

`a` opens a menu of every action the screen has. An action that can't
run right now (because several rows are marked and it isn't `multi`, or
because it's already running on this row) is shown with the reason.

- `key: enter` fires straight from the screen. A double click does too.
- Any other `key:` is a shortcut inside the menu.
- No `key:` at all is fine: the action is in the menu.

## Kinds

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § Kinds @ v0.10.0._[^tui-builder-docs-guide-actions-md]

| Kind | Runs | Success by default |
|---|---|---|
| `exec` (default) | `run:`, an argv, with no shell unless you write `[sh, -c, …]` | exit code 0 |
| `http` | a request to `url:` | status below 400 |
| `push` | opens another screen | — |

`success:` overrides the verdict for tools and APIs that report oddly,
for example `code < 400 or code == 409` for an API that answers "already
running" with 409. `message:` and `error_message:` set the summary; for
JSON APIs, `error_message: ${body.message}` shows the API's own reason.

[^tui-builder-docs-guide-actions-md]: tui-builder: docs/guide/actions.md @ v0.10.0
[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
