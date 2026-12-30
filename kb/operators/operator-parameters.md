---
type: Source Feature
title: Operator parameters
description: Operators declare their own typed parameters, visible in their expressions as params.NAME and not forwarded upstream.
tags:
- operator
- parameters
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# Operator parameters

Same field vocabulary as [source parameters](/source-features/parameters.md).
`wrangl --param` fills an operator's parameter when it declares one, and otherwise falls
through to the underlying leaf's ([overview](/overview.md)).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § Parameters @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

An operator can declare `parameters:` (same fields as
[source parameters](/docs/reference/sources.md#parameters)). Bound values are available
in its expressions as `params.NAME`, separate from the item's fields.
They apply only to that operator's own expressions and are not forwarded
to the entries it reads. `wrangl --param` binds an operator's parameters
when it declares some, and otherwise passes through to the underlying
source.

```yaml
long_usernames:
  type: filter
  from: users
  parameters:
    min: {type: int, default: "8"}
  where: "len(username) >= int(params.min)"
```

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
