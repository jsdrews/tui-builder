---
type: Template Language
title: Dot-paths
description: Paths that walk into parsed data (metadata.name, items.0.status); a missing key gives an empty result rather than an error.
tags:
- templating
- paths
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/templating.md
  title: 'tui-builder: docs/reference/templating.md @ v0.10.0'
---

# Dot-paths

Used by `root:`, column `value:` and many other fields. The commonest cause of "nothing appears" is a path that plucks `""` ([tracing a field](/playbooks/trace-yaml-field-to-pixels.md)).

## Reference

_Excerpt from [docs/reference/templating.md](/docs/reference/templating.md) § Dot-paths @ v0.10.0._[^tui-builder-docs-reference-templating-md]

A dot-path walks into parsed data: `metadata.name`, `items.0.status` or
`items[0].status`. An empty path is the value itself. A missing key, an
out-of-range index or a type mismatch gives an empty result rather than
an error.

Fields typed `path` (a column's `value`, a tree's `label`, `children`
and `group_by`, `mark_key`, `row_key`) also accept a list, tried in
order until one gives a non-empty value. This is how a kubectl-style
STATUS column falls back through container states:

```yaml
value:
  - status.containerStatuses.0.state.waiting.reason
  - status.containerStatuses.0.state.terminated.reason
  - status.phase
```

[^tui-builder-docs-reference-templating-md]: tui-builder: docs/reference/templating.md @ v0.10.0
