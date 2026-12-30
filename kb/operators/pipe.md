---
type: Pipeline Operator
title: pipe chains
description: An inline chain of single-input stages on an entry, which ExpandSourcesPipe desugars into hidden named pipelines.
tags:
- operator
- pipe
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# pipe chains

Vocabulary: [pipe](/glossary/pipe.md). The hidden intermediates have names
starting with `_`; `wrangl --list --all` shows them ([wrangl](/docs/cli/wrangl.md)).
See the [inline_pipe_demo](/examples/inline_pipe_demo.md) example.

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `pipe` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

A chain of single-input stages applied to an entry's output, without
naming each step. Each stage is a `filter`, `project`, `derive`, `sort`
or `cache` entry written without `from:` (its input is the previous
stage).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `pipe` | list | — | leaf kinds except `merge`; `passthrough` | The stages, in order. |

At load, a leaf with `pipe:` becomes a hidden `_NAME_raw` entry plus the
chain, and the chain's final stage takes the original name. Intermediate
stages are hidden `_NAME_stepN` entries. `parameters:` on the leaf still
bind to the raw fetch.

**Validation:** `pipe:` is only accepted on a leaf or a `passthrough`;
on any other operator it fails to load, so chain those with `from:`.
Stages have a `type:` from the five allowed and no
`from:`. Multi-input operators (`union`, `compose`, `join`) can't be
stages; declare them as named entries instead.

```yaml
biz_users:
  type: http
  url: https://jsonplaceholder.typicode.com/users
  pipe:
    - {type: filter, where: "hasSuffix(website, '.biz')"}
    - {type: project, keep: {name: name, site: website}}
    - {type: sort, by: name}
```

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
