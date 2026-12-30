---
type: Source Feature
title: Source parameters
description: Typed inputs a source declares and references as ${params.NAME}; callers pass arguments from push bindings, on_cursor, join lookups or wrangl --param.
tags:
- source
- parameters
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Source parameters

Vocabulary: [parameter](/glossary/parameter.md),
[argument](/glossary/argument.md), [readiness](/glossary/readiness.md).
Operators declare [their own parameters](/operators/operator-parameters.md).
Tokens are described in [tokens](/templating/tokens.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Parameters @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Typed inputs on a source, referenced as `${params.NAME}` in its
templated fields (`url`, `method`, `body`, `headers`, `path`, `command`,
`env`, `initial_messages`). Callers pass arguments: a push binding's
`bind:`, `on_cursor.bind`, a join lookup's `on:`, or
`wrangl --param NAME=VALUE`. On an operator, values are available in its
expressions as `params.NAME` (see
[pipelines.md](/docs/reference/pipelines.md#parameters)).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | `string` | — | `string`, `int`, `bool` or `duration`. |
| `required` | bool | `false` | not with `default` | The source can't run until a caller supplies a value. |
| `default` | string | — | not with `required` | Used when no caller supplies one. |
| `description` | string | — | — | One-line summary, shown by `wrangl --describe`. |
| `segment` | bool | `false` | — | The value is one URL path segment: in a `url:` path it's fully escaped, `/` included (`a/b` → `a%2Fb`). Without it `/` is kept, so `owner/repo` spans two segments. An OpenAPI `in: path` parameter. |

The form fields (`label`, `placeholder`, `options`, `mask`, `order`) are
accepted too but only matter where a parameter is rendered as a form
field, which is in [action inputs](/docs/reference/actions.md#inputs) and
[boot prompts](/docs/reference/app.md#appprompts).

Resolution: the caller's value, else `default`, else an error if
`required`, else empty. A supplied name the source doesn't declare is an
error, so typos surface. A `${params.X}` with no declared parameter is
left literal, so it shows up in the URL rather than vanishing.

```yaml
pod:
  type: http
  parameters:
    namespace: {required: true}
    name:      {required: true}
  url: http://localhost:8001/api/v1/namespaces/${params.namespace}/pods/${params.name}
```

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
