---
type: Action Kind
title: http actions
description: An action that sends a request to url and succeeds on a status below 400.
tags:
- action
- http
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-guide-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/guide/actions.md
  title: 'tui-builder: docs/guide/actions.md @ v0.10.0'
---

# http actions

Can [extend a preset](/actions/extending-presets.md) shared with the API's
sources. `error_message: ${body.message}` surfaces the API's own reason
([tokens](/templating/tokens.md)). See the
[action_http_argocd](/examples/action_http_argocd.md) example.

## Calling an API

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § Calling an API @ v0.10.0._[^tui-builder-docs-guide-actions-md]

An `http` action sends a request. Give it the same
[preset](/docs/reference/sources.md#presets) as the API's sources and it
takes the base url, headers, query, auth and timeout from there, so a
write and the read beside it can't drift apart. A body written as
`json:` is templated before it's encoded: a quote in an input can't
break it, `"${inputs.count}"` is sent as a number for an `int` input,
and a blank optional input is left out.

```yaml
data:
  presets:
    api:
      type: http
      url: ${env.API_URL}/v1
      auth: {bearer: "${env.API_TOKEN}"}

actions:
  rename:
    extends: api
    method: PATCH
    url: /items/${inputs.id}         # → ${env.API_URL}/v1/items/…
    inputs:
      id:   {required: true, segment: true}
      name: {required: true}
    json: {name: "${inputs.name}"}
```

`segment: true` keeps an id one path segment: `a/b` is sent as `a%2Fb`.
The token is masked as `•••` in anything the action reports. Actions
never retry. See [Reference → extending presets](/docs/reference/actions.md#extending-presets)
and [`examples/http_pages.yaml`](/docs/examples.md#http_pages).

## Examples

Example configs that use it: [action_http_argocd](/examples/action_http_argocd.md).

[^tui-builder-docs-guide-actions-md]: tui-builder: docs/guide/actions.md @ v0.10.0
