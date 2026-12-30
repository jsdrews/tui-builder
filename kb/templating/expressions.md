---
type: Template Language
title: Expressions
description: expr-lang expressions used by operators, an action's success, activity.busy_when and window.growing.while.
tags:
- templating
- expression
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/templating.md
  title: 'tui-builder: docs/reference/templating.md @ v0.10.0'
---

# Expressions

Implemented by [internal/expr](/packages/internal-expr.md) over
[expr-lang](/external/expr-lang.md), with built-ins `now`, `parseTime`, `lower` and `upper`
([overview](/overview.md)).

## Reference

_Excerpt from [docs/reference/templating.md](/docs/reference/templating.md) § Expressions @ v0.10.0._[^tui-builder-docs-reference-templating-md]

Operator fields, an action's `success:`, `activity.busy_when` and
`window.growing.while` use
[expr-lang](https://expr-lang.org/docs/language-definition) expressions.

- **In operators**, each item's top-level fields are in scope
  unprefixed: `status.phase == 'Running'`. The whole item is also `item`,
  which is how a plain text line is read: `item contains 'ERROR'`. An
  operator's own parameters are `params.NAME` (strings; convert with
  `int(params.min)`).
- **In `success:`**, the variables are `code`, `output` and `body`.
- **In `activity.busy_when`**, the row's item is in scope, the same way
  as in operators. **In `window.growing.while`**, it's the value of the
  growing `source:`.
- A missing field is `nil`, not an error.
- A predicate (`where`) is true for `true`, non-zero numbers and
  non-empty strings, and false for `false`, `nil`, zero and `""`.
- **Functions:** expr-lang's built-ins (`len`, `hasPrefix`, `hasSuffix`,
  `indexOf`, `contains`, `matches`, `in`, `int`, `float`, `string`,
  `trim`, `split`, `join`, date functions, …) plus `lower`, `upper`,
  `now` and `parseTime` (accepts RFC 3339, with or without fractional
  seconds, and `2006-01-02`).
- **Index syntax** is `items[0]`, not the dotted `items.0` form that
  dot-paths accept.

Built-in names (`count`, `sum`, `len`, `keys`, `values`, `filter`,
`map`, `all`, `any`, `one`, `none`, `sort`, `sortBy`, `contains`,
`startsWith`, `endsWith`) shadow item fields of the same name. Rename
such a field with `project:` before referencing it.

```yaml
where: "status.phase == 'Running' && !(metadata.namespace in ['kube-system'])"
compute:
  containers: "len(spec.containers)"
  name_upper: "upper(metadata.name)"
success: "code == 0 or output contains 'already exists'"
```

[^tui-builder-docs-reference-templating-md]: tui-builder: docs/reference/templating.md @ v0.10.0
