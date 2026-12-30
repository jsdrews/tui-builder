---
type: Go Package
title: internal/expr
description: Package expr is the data layer's expression evaluator.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/expr
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-expr-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/expr
  title: github.com/jsdrews/tui-builder/internal/expr source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/expr
---

# internal/expr

Package `github.com/jsdrews/tui-builder/internal/expr`.

Part of the data layer. It wraps [expr-lang](/external/expr-lang.md); the language as configs see it is in [expressions](/templating/expressions.md).

## Package documentation

Package expr is the data layer's expression evaluator. Pipeline operators that
need conditional logic (filter `where:`, derive `compute:`, join `on:`) compile
expressions once at Build time and evaluate them per item at Fetch / Subscribe
time.

The package wraps github.com/expr-lang/expr behind a tiny Go interface so the
rest of the codebase doesn't import the library directly. Centralizing this
boundary lets us:

  - Swap evaluators later (cel-go, govaluate, custom) without touching every
    operator that compiles expressions.
  - Concentrate built-in functions (now, len, lower, upper, …) in one place —
    operator implementations get a consistent set of helpers automatically.
  - Format error messages uniformly so configs surface compile and runtime
    errors the same way regardless of evaluator.

Like the rest of the data layer, this package never imports anything
TUI-related. A CI check enforces.

## Dependencies

Third-party imports: [`github.com/expr-lang/expr`](/external/expr-lang.md), [`github.com/expr-lang/expr/vm`](/external/expr-lang.md). Imported by [internal/action](/packages/internal-action.md), [internal/build](/packages/internal-build.md), [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/pipeline](/packages/internal-pipeline.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

## Exported API

```go
func Eval(p *Program, env any) (any, error)
func EvalBool(p *Program, env any) (bool, error)
func EvalBoolWithParams(p *Program, env any, params map[string]string) (bool, error)
func EvalWithParams(p *Program, env any, params map[string]string) (any, error)
type Program struct{ ... }
    func Compile(src string) (*Program, error)
```

Source: [internal/expr](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/expr) at v0.10.0.
