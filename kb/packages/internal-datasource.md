---
type: Go Package
title: internal/datasource
description: Package datasource fetches arbitrary data and hands it to bound components.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/datasource
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-datasource-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/datasource
  title: github.com/jsdrews/tui-builder/internal/datasource source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/datasource
---

# internal/datasource

Package `github.com/jsdrews/tui-builder/internal/datasource`.

Part of the data layer ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)). It owns the [Source contract](/contracts/source-interface.md) and the [leaf kinds](/source-kinds/index.md).

## Package documentation

Package datasource fetches arbitrary data and hands it to bound components.
Sources are construct-once, fetch-many — the same Source is reused across
polling ticks.

Source kinds in v1:

    http   GET (or other verb) a URL; parse JSON or keep as text.
    exec   Run a command; capture stdout; parse it.
    file   Read a file from disk.
    merge  Fan out to N children, union their results, optionally tag
           each item with which child it came from. Composes any other
           source kind — works recursively (merge of merges) as long as
           the graph has no cycles (validated upstream).

All four implement the same one-method Source interface, so any
component-binding code (list / table / inspector / logview) consumes them
identically.

## Dependencies

It imports [internal/config](/packages/internal-config.md), [internal/expr](/packages/internal-expr.md), [internal/version](/packages/internal-version.md). Third-party imports: [`github.com/coder/websocket`](/external/coder-websocket.md). Imported by [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [cmd/wrangl](/packages/cmd-wrangl.md), [internal/action](/packages/internal-action.md), [internal/build](/packages/internal-build.md), [internal/output](/packages/internal-output.md), [internal/pipeline](/packages/internal-pipeline.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Architecture Rule: [Rule 3: The `Source` interface is the universal contract. Don't extend it lightly](/rules/rule-3-the-source-interface-is-the-universal-contract.md)
- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

## Exported API

```go
const ParamCacheDefaultSize = 100
var ErrNotStreaming = errors.New("source does not support streaming")
var ErrNotWindowed = errors.New("source does not support windowed fetch")
var Notify func(msg string)
var UserAgent = "tui-builder/" + version.String()
func Build(sources map[string]*cfg.Source) (map[string]Source, error)
func FirstString(v any, paths []string) string
func Get(v any, path string) any
func Iter(v any) []any
func ParamsHash(params map[string]string) string
func String(v any, path string) string
type AnchoredSource interface{ ... }
type Comparison struct{ ... }
type EdgePage struct{ ... }
type EdgeQuery struct{ ... }
type Event struct{ ... }
type FindQuery struct{ ... }
type FindResult struct{ ... }
type FindingSource interface{ ... }
type HTTPError struct{ ... }
type ParamCache struct{ ... }
    func NewParamCache(spec *cfg.CacheSpec) (*ParamCache, error)
type RequestAuth struct{ ... }
    func NewRequestAuth(spec *cfg.AuthSpec, base string, headers map[string]string) *RequestAuth
type ResumableSource interface{ ... }
type Source interface{ ... }
    func BuildLeaf(s *cfg.Source, children map[string]Source) (Source, error)
    func NewMerge(d *cfg.Source, children map[string]Source) (Source, error)
type StreamingSource interface{ ... }
type WindowPage struct{ ... }
type WindowQuery struct{ ... }
type WindowedSource interface{ ... }
```

Source: [internal/datasource](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/datasource) at v0.10.0.
