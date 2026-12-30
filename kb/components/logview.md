---
type: Component Kind
title: logview component
description: Lines appended over time, with search and an optional filter mode — the natural target for streaming sources.
tags:
- component
- streaming
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# logview component

Renders with tuilib's [pkg/logview](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-logview.md). For paged timelines use an [eventlog](/components/eventlog.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `logview` @ v0.10.0._[^tui-builder-docs-reference-components-md]

Lines appended over time, with search and an optional filter mode. The
natural target for streaming sources.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `lines` | list of template | — | static | Initial lines. |
| `max_lines` | int | `10000` | — | Lines kept before the oldest drop. `-1` is unbounded. |
| `filter_mode` | bool | `false` | `searchable` | Starts in filter mode: the search hides non-matching lines instead of highlighting matches. |
| `line_numbers` | bool | `false` | — | Numbers lines in a gutter, from the start of what's held. Numbers locate a line on screen; they shift as old lines drop. |

When source-bound, a `format: text` body is split on newlines, a JSON
list of strings is used as-is, and a streaming source appends one line
per event. When a stream ends, the log gets a dimmed `— stream ended —`
line; `r` reconnects it and adds `— reconnected —`. `r` leaves a live
stream alone.

```yaml
pod_logs:
  type: logview
  title: Logs
  source: pod_logs        # http with follow: true
  searchable: true
  color_rules:
    - {when: "~ERROR", color: red}
```

## Examples

Example configs that use it: [kube](/examples/kube.md), [kube_multi](/examples/kube_multi.md), [logview](/examples/logview.md), [resume](/examples/resume.md), [stream_exec](/examples/stream_exec.md), [stream_l1](/examples/stream_l1.md), [stream_trades_table](/examples/stream_trades_table.md), [stream_websocket](/examples/stream_websocket.md), [tabs](/examples/tabs.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
