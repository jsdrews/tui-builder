---
type: Go Interface
title: datasource.AnchoredSource
description: A Source walked from an edge item to the items older or newer than a cursor, with no offsets and no total.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/internal/datasource/anchored.go
tags:
- contract
- data-layer
- window
- anchored
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
---

# datasource.AnchoredSource

`FetchEdge(ctx, EdgeQuery) (EdgePage, error)`, defined in `internal/datasource/anchored.go`.
Setting `window.cursor:` makes a windowed source Anchored instead of seekable
([anchored windows](/source-features/anchored-windows.md)). The vocabulary is
[anchored](/glossary/anchored.md), [cursor](/glossary/cursor.md)
and [patch](/glossary/patch.md); tuilib's matching terms are
[Anchored](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/anchored.md), [Span](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/span.md) and
[Edge](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/glossary/edge-remote-data-shapes.md).

**Drift:** [rule 3](/rules/rule-3-the-source-interface-is-the-universal-contract.md)
in AGENTS.md says only two extensions (Streaming and Windowed) have cleared the bar
and warns against adding a third. The code and the
[data layer page](/docs/data-layer.md) have this third one, so the rule's
text lags the code.
