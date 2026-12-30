---
type: Action Kind
title: exec actions
description: The default action kind — runs an argv (no shell unless you write sh -c) and succeeds on exit code 0.
tags:
- action
- exec
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-guide-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/guide/actions.md
  title: 'tui-builder: docs/guide/actions.md @ v0.10.0'
---

# exec actions

Run through tuilib's [runner.CaptureWith](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-runner.md), so output
streams into the [output console](/config/app-output.md). Hand-rolled
capture was a recorded [anti-pattern](/anti-patterns/hand-rolling-subprocess-capture.md).
Only `${inputs.*}`, `${env.*}` and `${body.*}` are substituted in argv, so shell syntax like
`${PAGER:-less}` survives ([anti-pattern](/anti-patterns/eating-every-during-substitution.md)).

## Where results go

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § Where results go @ v0.10.0._[^tui-builder-docs-guide-actions-md]

Every run reports to the output console (`o`): its output streams in as
it happens, the summary shows in the statusbar, and a badge counts unread
results and turns red after a failure. Nothing pops up a blocking error.

Actions don't refresh views. A view that should reflect a change polls
(`refresh:`), and `r` refetches on demand.

## Interactive commands

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § Interactive commands @ v0.10.0._[^tui-builder-docs-guide-actions-md]

`interactive: true` on a binding hands the terminal to the command
(`vim`, `ssh`, `kubectl exec -it`) and returns to the TUI when it exits.

## Examples

Example configs that use it: [action_prompts](/examples/action_prompts.md), [activity](/examples/activity.md), [http_pages](/examples/http_pages.md), [inputs](/examples/inputs.md), [kube](/examples/kube.md), [marking](/examples/marking.md), [metrics](/examples/metrics.md), [span_table](/examples/span_table.md), [tabs](/examples/tabs.md).

[^tui-builder-docs-guide-actions-md]: tui-builder: docs/guide/actions.md @ v0.10.0
