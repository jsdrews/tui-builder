---
type: Schema Reference
title: Actions extending presets
description: An http action can extend the same preset its API's sources do, so reads and writes share one base URL and one auth.
tags:
- schema
- action
- preset
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Actions extending presets

See [presets](/source-features/presets.md).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Extending presets @ v0.10.0._[^tui-builder-docs-reference-actions-md]

An http action can `extends:` the same [preset](/docs/reference/sources.md#presets) its
API's sources do, so reads and writes share one base url and one auth.

```yaml
data:
  presets:
    api:
      type: http
      url: ${env.API_URL}/v1
      auth: {bearer: "${env.API_TOKEN}"}
  sources:
    items: {extends: api, url: /items, root: entries}

actions:
  delete_item:
    extends: api
    method: DELETE
    url: /items/${inputs.id}       # joins onto the preset's url
    inputs: {id: {required: true, segment: true}}
```

**Inherited:** `url` (a relative action url joins onto it, as a
source's does), `headers` and `query` (merged key by key, the action's
winning; `""` drops one), `auth` and `timeout` (the action's own, else
the preset's, else 30s).

**Ignored:** every other preset field — `format`, `root`, `paginate`,
`window`, `refresh`, `retry`, `max_body`, `conditional` and the rest
belong to sources. In particular actions never retry: a POST or DELETE
isn't safe to send twice. `method` stays POST unless the action says
otherwise.

A preset whose inherited fields use `${params.*}` can't be extended by
an action, which fills `${inputs.*}` instead — declare the value in the
action's own url or headers.

Every http action sends `User-Agent: tui-builder/<version>` unless
`headers:` sets one.

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
