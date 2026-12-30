---
type: External Project
title: expr-lang/expr
description: An expression language and evaluator for Go.
resource: https://expr-lang.org/
tags:
- external
- go
- expression
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v1.17.8
---

# expr-lang/expr

Not owned by this bundle. Upstream: [expr-lang/expr](https://github.com/expr-lang/expr),
language definition at [expr-lang.org](https://expr-lang.org/docs/language-definition).
tui-builder pins v1.17.8 and wraps it in [internal/expr](/packages/internal-expr.md),
so only that package imports the library. Configs use it through
[expressions](/templating/expressions.md).

## Imported by

Packages that import it directly: [internal/expr](/packages/internal-expr.md).
