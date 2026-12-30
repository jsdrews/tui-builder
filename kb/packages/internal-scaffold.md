---
type: Go Package
title: internal/scaffold
description: 'Package scaffold writes config for the user: the starter `tui-builder init` prints.'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/scaffold
tags:
- go-package
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-scaffold-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/scaffold
  title: github.com/jsdrews/tui-builder/internal/scaffold source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/scaffold
---

# internal/scaffold

Package `github.com/jsdrews/tui-builder/internal/scaffold`.

## Package documentation

Package scaffold writes config for the user: the starter `tui-builder init`
prints.

## Dependencies

It imports [internal/columns](/packages/internal-columns.md), [internal/config](/packages/internal-config.md). Third-party imports: [`gopkg.in/yaml.v3`](/external/yaml-v3.md). Imported by [cmd/tui-builder](/packages/cmd-tui-builder.md).

## Exported API

```go
const DefaultExecTimeout = 10 * time.Second
var ComponentKinds = config.ComponentKinds ...
var StreamWindow = 3 * time.Second ...
var Components = []string{ ... }
var Places = []string{ ... }
func Kinds() []string
func SampleArgv(argv []string) []string
func ShellJoin(argv []string) string
func Starter(title string) []byte
func WriteAtomic(path string, b []byte) error
type ColumnSpec struct{ ... }
    func ParseColumns(s string) ([]ColumnSpec, error)
type Example struct{ ... }
    func Kind(kind, title, dir string) (Example, error)
type ExecOptions struct{ ... }
type Field struct{ ... }
type Follow int
    const FollowAuto Follow = iota ...
type Output struct{ ... }
    func Run(ctx context.Context, argv []string, timeout time.Duration, follow Follow) (Output, error)
type Param struct{ ... }
    func ParseParam(s string) (Param, error)
type Result struct{ ... }
    func ExecConfig(opts ExecOptions, out Output) (Result, error)
    func ExecConfigNoRun(opts ExecOptions) (Result, error)
type Spliced struct{ ... }
    func SpliceInto(old []byte, res Result, place, dir string) (Spliced, error)
type WindowMark struct{ ... }
    func ParseWindow(s string) (WindowMark, error)
type WindowOptions struct{ ... }
```

Source: [internal/scaffold](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/scaffold) at v0.10.0.
