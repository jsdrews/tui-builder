---
type: Go Package
title: internal/action
description: 'Package action is the write side of the data layer: it turns a declared cfg.Action plus a set of input values into something concrete, and normalises whatever comes back into one Result.'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/action
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-action-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/action
  title: github.com/jsdrews/tui-builder/internal/action source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/action
---

# internal/action

Package `github.com/jsdrews/tui-builder/internal/action`.

Part of the data layer: the write side. See [actions](/actions/index.md).

## Package documentation

Package action is the write side of the data layer: it turns a declared
cfg.Action plus a set of input values into something concrete, and normalises
whatever comes back into one Result.

It sits alongside internal/pipeline rather than inside it. Pipelines are the
read side — polled, refreshed, cached — and an action is the one thing in the
config that must never be re-run just because a timer fired. Keeping them in
separate packages is that invariant made structural.

Like the rest of the data layer this package MUST NOT import internal/screen,
internal/build, or any tuilib package; the boundary is enforced by
scripts/check-data-layer-boundary.sh. That constraint is what splits resolution
from execution: Resolve turns inputs into a concrete argv or *http.Request and
stops. Running an exec action in a TUI wants tuilib's runner.CaptureWith (so
output streams into the console), which lives on the other side of the boundary
— so the consumer runs it, we only say what to run.

## Dependencies

It imports [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/expr](/packages/internal-expr.md). Imported by [cmd/wrangl](/packages/cmd-wrangl.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Anti-pattern: [Eating every `${...}` during substitution](/anti-patterns/eating-every-during-substitution.md)

## Exported API

```go
type Inputs map[string]string
type Resolved struct{ ... }
    func Resolve(a *cfg.Action, in Inputs) (*Resolved, error)
type Result struct{ ... }
```

Source: [internal/action](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/action) at v0.10.0.
