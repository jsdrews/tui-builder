---
type: Pipeline Operator
title: passthrough operator
description: Delegates unchanged; a stable public name in front of an entry you expect to swap, and the carrier for a pipe chain.
tags:
- operator
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-pipelines-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/pipelines.md
  title: 'tui-builder: docs/reference/pipelines.md @ v0.10.0'
---

# passthrough operator

Written as `type: passthrough` with `from:`. See [pipe](/operators/pipe.md).

## Reference

_Excerpt from [docs/reference/pipelines.md](/docs/reference/pipelines.md) § `passthrough` @ v0.10.0._[^tui-builder-docs-reference-pipelines-md]

Delegates unchanged. Useful as a stable public name in front of an entry
you expect to swap, and as the carrier for a `pipe:` chain.

```yaml
pods:
  type: passthrough
  from: _pods_raw
```

## Examples

Example configs that use it: [filter_demo](/examples/filter_demo.md), [http_countries](/examples/http_countries.md), [inline_pipe_demo](/examples/inline_pipe_demo.md), [params_demo](/examples/params_demo.md).

[^tui-builder-docs-reference-pipelines-md]: tui-builder: docs/reference/pipelines.md @ v0.10.0
