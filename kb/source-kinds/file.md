---
type: Source Kind
title: file source
description: Reads a file from disk.
tags:
- source
- leaf
- file
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# file source

A [leaf](/glossary/leaf.md) kind, and the usual choice for examples that
must run without external setup ([rule 7](/rules/rule-7-keep-examples-runnable-without-external-setup-where.md)).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `file` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Reads a file from disk.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `path` | template | — | required | Path to the file. Re-read on each fetch, so with `refresh:` edits show up live. |

```yaml
people:
  type: file
  path: ./examples/fixtures/people.json
  refresh: 5s
```

## Examples

Example configs that use it: [file_fixture](/examples/file_fixture.md), [merge_sources](/examples/merge_sources.md), [tree_source](/examples/tree_source.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
