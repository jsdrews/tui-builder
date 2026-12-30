---
type: Component Feature
title: activity (row spinners)
description: Shows a spinner on the rows being worked on according to the data, re-evaluated on every fetch; the server is the source of truth.
tags:
- component
- activity
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# activity (row spinners)

Built on tuilib's [pkg/activity](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-activity.md); the vocabulary is
tuilib's [row activity](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/activity.md) section ([busy](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/busy.md),
[settled](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/settled.md), [claim](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/claim.md)). Actions can
[claim](/actions/claims.md) rows so they spin before the next poll.

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `activity` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Shows a spinner on the rows that are being worked on, according to the
data: a pod `Pending`, a sync `Running`, a job queued. The server is the
source of truth. Every fetch re-evaluates every row, so a row starts
spinning when a read says it's busy and stops when a read says it isn't.
Without `activity:` nothing changes; with it, a busy row shows the spinner
and its status (`⣾ Pending`) in the activity column, and the rest render as
usual.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `status` | path | — | required | The field that says what a row is doing. Its value is shown beside the spinner while the row is busy. |
| `busy` | list of string | — | not with `busy_when` | The `status` values that mean busy, matched exactly. |
| `busy_when` | expr | — | not with `busy` | An [expression](/docs/reference/templating.md#expressions) over the row's item, true while it's busy, for when busy-ness isn't one field's value: `status.observedGeneration < generation`. |
| `column` | string | the column whose `value:` is `status` | table | The column the spinner draws in. A list or tree draws it beside the row. |
| `revision` | path | — | — | A value that moves when work on the row finishes, e.g. `metadata.resourceVersion`. With it, a request whose status ends where it began (`Synced`, then `Synced`) still ends the spinner as done, and the report can say whether anything changed. Without it, the spinner waits out the claim's `settle`. |

```yaml
pods_table:
  type: table
  source: pods            # refresh: 5s
  mark_key: metadata.uid
  activity:
    status: status.phase
    busy: [Pending, Terminating]
  columns:
    - {title: Name,  value: metadata.name}
    - {title: Phase, value: status.phase, width: 14}   # the spinner draws here
```

Give the activity column a `width:` that fits the spinner and the longest
busy status; the indicator never widens a column.

**Reads failing.** When a polled source's fetches start failing, every
component bound to it shows `· reads failing` on its title until a fetch
succeeds again, and the error is reported once rather than on every poll.
Rows keep what the last good read said; rows that were busy then show a
static, muted marker instead of spinning. This applies to every polled
component, with or without `activity:`.

**No rows.** When a fetch answers with nothing to show (no rows for a
list, table, tree or logview, nothing at all for an inspector), the
component shows `· no rows` on its title until a fetch brings some, so
an empty answer doesn't look like a broken one. With both, the title
reads `Orgs · no rows · reads failing`. A textview's empty text gets no
note, and neither does a filter that hides every row.

**Validation:** `status` and exactly one of `busy` / `busy_when` are
required, and `busy_when` must compile. A table needs `mark_key:` (activity
is tracked per row) and a column to draw in. Activity isn't available on
streaming sources (one event isn't a whole read of the rows) or windowed
ones (their rows have no keys).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
