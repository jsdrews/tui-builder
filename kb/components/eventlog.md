---
type: Component Kind
title: eventlog component
description: A timeline of events or lines read in pages from a source too large to hold, each item drawn as the lines of its text.
tags:
- component
- remote-data
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# eventlog component

Renders with tuilib's [pkg/eventlog](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-eventlog.md) (tuilib glossary:
[Eventlog](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/eventlog.md)), usually over an
[anchored window](/source-features/anchored-windows.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `eventlog` @ v0.10.0._[^tui-builder-docs-reference-components-md]

A timeline of events or lines read in pages from a source too large to
hold: an AWX job's events, a search index, a long log. Each item draws as
the lines of its text. Unlike a logview, which holds a stream whole, an
eventlog binds only to a [windowed source](/docs/reference/sources.md#window) and fetches
as you scroll. Over an [Anchored](/docs/reference/sources.md#anchored-windows) source it
opens at the end `window.anchor:` names and walks from there.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `key` | path | — | required | Each item's identity. Bare `${selection}` when enter fires an action. |
| `text` | path | — | required | The text an item draws as, split on newlines. An empty value draws as a dim "· no output" line: the item still happened, and enter still opens it. |
| `mark` | path | — | — | Shown as-is in the gutter, normally the server's timestamp. |
| `start` | string | `oldest` | paged (not Anchored) sources | Where the view opens once the source isn't growing: `oldest` or `newest`. A [growing](/docs/reference/sources.md#window) source always opens at the newest item and follows. An [Anchored](/docs/reference/sources.md#anchored-windows) source uses `window.anchor:` instead. |
| `max_items` | int | tuilib's | — | Items held at once; the end furthest from the view is trimmed. |
| `gutter` | bool | `true` | — | The gutter of positions down the left. `false` hides it. |
| `new_for` | duration | `2s` | — | How long items that just loaded stay marked in the gutter. `-` never marks them. |

**Keys:** `/` searches the items held, and `n` / `N` jump between
matches. `f` filters (narrowing the query the source answers) when
`filterable:` is set. `G` goes to the newest item and follows it; moving
away while the source is growing counts new items as "↓ N new" instead
of moving you.

**Enter** (or a double click) fires the screen's `key: enter` action if
one is bound with this eventlog as `from:`, with the item as
`${selection}`: bare `${selection}` is the key, and every field of the
item is `${selection.PATH}` (`${selection.event}`,
`${selection.event_data.host}`). With no action bound, enter opens the
item's raw data in an inspector; `esc` closes it.

**Validation:** `source:` must declare `window:`; `key` and `text` are
required; `start` is `oldest` or `newest`. These fields are rejected on
other kinds. An eventlog can't be `markable`.

```yaml
events:
  type: eventlog
  title: Job events
  source: job_events      # declares window:
  key: id
  text: stdout
  mark: created
  searchable: true
  color_rules:
    - {when: "~^fatal|FAILED", color: red}
```

## Examples

Example configs that use it: [anchored](/examples/anchored.md), [eventlog](/examples/eventlog.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
