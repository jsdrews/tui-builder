---
type: Go Interface
title: datasource.Source
description: The one interface every leaf source and pipeline operator satisfies — Fetch returns the useful value with root applied, Refresh reports the polling interval.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/internal/datasource/source.go
tags:
- contract
- data-layer
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# datasource.Source

Defined in `internal/datasource/source.go` ([internal/datasource](/packages/internal-datasource.md)).
It has three optional extensions:
[StreamingSource](/contracts/streaming-source.md),
[WindowedSource](/contracts/windowed-source.md) and
[AnchoredSource](/contracts/anchored-source.md). Changing the interface
itself is governed by [rule 3](/rules/rule-3-the-source-interface-is-the-universal-contract.md).
Applying `root:` in the caller instead of inside `Fetch` is a recorded
[anti-pattern](/anti-patterns/tying-source-root-slicing-to-the-caller.md).

## The contract (AGENTS.md)

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § The universal contract: `datasource.Source` @ v0.10.0._[^tui-builder-agents-md]

Every data source — http, exec, file, websocket, merge — implements:

```go
// internal/datasource/source.go
type Source interface {
    Fetch(ctx context.Context) (any, error)
    Refresh() time.Duration
}

type StreamingSource interface {
    Source
    Subscribe(ctx context.Context) (<-chan Event, error)
}

type WindowedSource interface {
    Source
    FetchWindow(ctx context.Context, q WindowQuery) (WindowPage, error)
}
```

**`Fetch` returns the useful value.** `root:` slicing happens *inside*
each source's `Fetch`, not in the caller. This is load-bearing: it's
how `merge` composes children correctly. Don't move root handling out
of the source.

**Streaming sources** implement `Subscribe` *additionally*. The screen
detects the interface at `OnEnter`, opens the subscription, and pumps
events into the bound logview. Non-streaming sources fall back to the
poll-via-`tea.Tick` path.

**Windowed sources** implement `FetchWindow` *additionally* — a slice of
a remote set, with the filter and sort pushed into the request.
Implemented by `http` (into the query string) and `exec` (into the argv
via `${window.*}` tokens); the two share `WindowConfig`, and validation
rejects the fields that can't apply to the kind in use rather than
ignoring them.

The screen registers a tuilib `pkg/source` coordinator per bound table
(`internal/screen/window.go`) and drives it from the table's viewport and
query messages; the ordinary fetch wave skips these sources entirely,
because `SetRows` would collapse the window into the page it holds.
`Fetch` still works and returns the first page, so `wrangl` gets
something sensible.

`WindowQuery` / `WindowPage` deliberately mirror tuilib's
`pkg/source.Query` and `pkg/table`'s window setter *without importing
them* — the data layer never imports the TUI. `internal/screen` owns the
translation, which is the one place both halves are already in scope.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
