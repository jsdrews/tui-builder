---
type: Go Package
title: internal/output
description: Package output is the data layer's stdout-side sink.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/output
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-output-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/output
  title: github.com/jsdrews/tui-builder/internal/output source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/output
---

# internal/output

Package `github.com/jsdrews/tui-builder/internal/output`.

Part of the data layer: the sink [wrangl](/docs/cli/wrangl.md) writes through.

## Package documentation

Package output is the data layer's stdout-side sink. It takes a
datasource.Source (which includes pipelines, since Pipeline satisfies Source)
and writes its data to an io.Writer in JSON (one-shot polled sources) or NDJSON
(streamed sources, one event per line).

Like internal/pipeline, this package MUST NOT import internal/screen,
internal/build, or any tuilib package — the boundary that makes the wrangl
binary TUI-free.

## Dependencies

It imports [internal/datasource](/packages/internal-datasource.md). Imported by [cmd/wrangl](/packages/cmd-wrangl.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

## Exported API

```go
func Run(ctx context.Context, src ds.Source, w io.Writer, opts Options) error
type Options struct{ ... }
```

Source: [internal/output](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/output) at v0.10.0.
