---
type: Concept
title: Cadence and readiness
description: Two properties of every source, inferred from the config and never written — how it emits over time, and whether it can run without arguments.
tags:
- data-layer
- lifecycle
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-data-layer-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/data-layer.md
  title: 'tui-builder: docs/data-layer.md @ v0.10.0'
---

# Cadence and readiness

See the glossary entries [cadence](/glossary/cadence.md),
[stream](/glossary/stream.md) and [readiness](/glossary/readiness.md).
`wrangl --list` and `--describe` report both ([wrangl](/docs/cli/wrangl.md)).

## Lifecycle

_Excerpt from [docs/data-layer.md](/docs/data-layer.md) § Lifecycle @ v0.10.0._[^tui-builder-docs-data-layer-md]

Two independent properties, **cadence** and **readiness**, both inferred
from the config (there is no `lifecycle:` field), and reported by
`wrangl --list` and `--describe`:

| Cadence | When |
|---|---|
| `streamed` | `websocket`, or `exec` / `http` with `follow: true` |
| `polled` | `refresh:` is set |
| `one-shot` | neither |

| Readiness | When |
|---|---|
| self-contained | no parameters, or every required one has a default |
| `needs params` | at least one required parameter without a default |

They combine: `polled (refresh: 5s) · needs params`,
`streamed (follow) · needs params`.

A windowed source is fetched a page at a time as the bound component
scrolls, filters and sorts, rather than on a cadence. One with
`window.growing:` also polls its newest end every `window.follow_every`
(default `2s`) while its `while:` expression holds; `refresh:` can't be
combined with it.

[^tui-builder-docs-data-layer-md]: tui-builder: docs/data-layer.md @ v0.10.0
