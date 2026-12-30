---
type: Go Package
title: internal/pipeline
description: Package pipeline composes and transforms data flowing from sources to consumers.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/pipeline
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-pipeline-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/pipeline
  title: github.com/jsdrews/tui-builder/internal/pipeline source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/pipeline
---

# internal/pipeline

Package `github.com/jsdrews/tui-builder/internal/pipeline`.

Part of the data layer ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)). It implements the [pipeline operators](/operators/index.md). The package comment still says operators other than passthrough are "future"; the operator catalog has since shipped (see [AGENTS.md § Pipelines](/operators/overview.md)).

## Package documentation

Package pipeline composes and transforms data flowing from sources to consumers.
A Pipeline wraps an upstream (a source or another pipeline) and either passes
its data through (v1) or applies an operation (future: filter, project, sort,
derive, union, compose, join). Pipelines satisfy datasource.Source so any
consumer that reads from a source can read from a pipeline without changes —
including the TUI's component-binding layer and wrangl's stdout printer.

### Hard import rule

This package — and internal/datasource, internal/output, and internal/config
— MUST NOT import anything from internal/screen, internal/build, or any tuilib
package. The data layer is architecturally independent of the TUI. A CI check
enforces this; see .github/workflows/import-boundary.yml.

Violating this rule defeats the point of the wrangl binary: it should compile
and run with zero TUI code in its dependency graph.

## Dependencies

It imports [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/expr](/packages/internal-expr.md). Imported by [cmd/wrangl](/packages/cmd-wrangl.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

## Exported API

```go
type Pipeline struct{ ... }
type Registry struct{ ... }
    func Build(prebuilt map[string]ds.Source, sources map[string]*cfg.Source, ...) (*Registry, error)
```

Source: [internal/pipeline](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/pipeline) at v0.10.0.
