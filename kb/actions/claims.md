---
type: Schema Reference
title: Claims
description: An action's claim makes the targeted rows spin as soon as it runs, covering the gap until the next poll reports them busy.
tags:
- schema
- action
- activity
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Claims

Works with the [activity](/components/activity.md) component feature. tuilib's
vocabulary: [Claim](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/claim.md), [Confirm](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/confirm-a-claim.md),
[Retire](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/retire-a-claim.md), [Retract](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/retract-a-claim.md).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Claims @ v0.10.0._[^tui-builder-docs-reference-actions-md]

Without a claim, a row on an [`activity:`](/docs/reference/components.md#activity)
component starts spinning only when the next poll reports it busy. A
claim covers that gap: the targeted rows spin as soon as the action
starts (after any confirm), labelled with the claim, until the data can
take over.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `label` | string | — | required | Shown beside the spinner. Use the server's own word for the work (`Running`), so the row reads the same from the keypress to the poll that confirms it. `claim: Restarting` is shorthand for `{label: Restarting}`. |
| `until` | string | `done` | — | Who knows when the work ends. `done`: the action does; the claim ends when it returns (a command that blocks until it's finished). `status`: the server does; the action only acknowledges (an HTTP 202), and the claim hands over to the polled status. |
| `settle` | int | `1` | `until: status` | How many reads may repeat the status from before the action before the claim gives up, for a server that reports new work late. Each claim has its own, so a slow verb's allowance doesn't hold up a fast one on the same component. |

- **Targets** are the binding's selection: the marked rows, or the cursor
  row, of its `from:` component, which must have `activity:`.
- **Fan-out** (`multi: true`) makes one claim per row, so a row whose run
  fails stops on its own.
- **A failed run** (non-zero exit, HTTP error) withdraws the claim at once;
  the error is reported as usual.
- **Finished between polls.** When an `until: status` claim ends without
  any read seeing the row busy, the console says so (`sync web: no change
  observed`, or `finished between polls` when the status moved), so the
  action doesn't look ignored.
- **Success message.** Without `message:`, a claiming action reports
  "<label> requested" for `until: status` (the work has only started)
  and "<label> completed" for `until: done`.

```yaml
actions:
  restart:
    run: [kubectl, rollout, restart, "deploy/${inputs.name}", --wait]
    inputs: {name: {required: true}}
    claim: Restarting                 # until: done
  sync:
    type: http
    url: ${env.ARGOCD_URL}/api/v1/applications/${inputs.app}/sync
    inputs: {app: {required: true}}
    claim: {label: Running, until: status, settle: 2}
```

**Validation:** `label` is required; `until` is `done` or `status`;
`settle` only with `until: status`. A claiming action can't be a push,
and a binding that fires one needs `from:` naming a component with
`activity:`, and can't be `interactive`.

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
