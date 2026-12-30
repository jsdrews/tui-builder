---
type: Go Interface
title: datasource.WindowedSource
description: A Source read one slice at a time, with the filter and sort pushed into the request, for sets too big to hold.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/internal/datasource/window.go
tags:
- contract
- data-layer
- window
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
---

# datasource.WindowedSource

`FetchWindow(ctx, WindowQuery) (WindowPage, error)`, defined in
`internal/datasource/window.go`. It is implemented by [http](/source-kinds/http.md)
(the query goes into the query string) and [exec](/source-kinds/exec.md)
(into argv via `${window.*}` tokens), configured with the
[`window` field](/source-features/window.md). The vocabulary is
[window](/glossary/window.md) and [seekable](/glossary/seekable.md).

On the TUI side, [internal/screen](/packages/internal-screen.md)
registers a tuilib [pkg/source](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-source.md) coordinator per
bound table and skips these sources in the ordinary fetch wave. `WindowQuery` and
`WindowPage` mirror tuilib's types without importing them, so the data layer stays
TUI-free ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)).
`Fetch` still returns the first page, so `wrangl` gets representative data. The
tuilib side of the same idea is the [remote data guide](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/docs/guide/remote.md).
