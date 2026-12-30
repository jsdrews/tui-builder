---
type: Source Feature
title: GraphQL requests
description: graphql sends {query, variables} as a JSON POST and treats errors reported on a 200 as errors.
tags:
- source
- http
- graphql
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# GraphQL requests

A field of the [http source](/source-kinds/http.md). See the
[graphql_github](/examples/graphql_github.md) example.

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § GraphQL @ v0.10.0._[^tui-builder-docs-reference-sources-md]

`graphql:` sends `{query, variables}` as a JSON `POST`. A GraphQL API
reports errors on a `200`, so the source sets `error_path:
errors.0.message` unless you set your own: a response with errors is an
error, and whatever `root:` finds alongside them is still shown.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `query` | string | — | required | The GraphQL document, sent exactly as written. It's never templated: pass values through `variables`. |
| `variables` | map | — | — | Templated like `json:`: `"${params.first}"` is a number for an `int` parameter, and a value that resolves empty is left out. |

Every path reads the raw response, so they start at `data.`; there's no
shortcut for `root:`. Relay pagination is an ordinary cursor walk, with
the cursor going into the variables:

```yaml
repos:
  type: http
  url: https://api.github.com/graphql
  auth: {bearer: "${env.GITHUB_TOKEN}"}
  graphql:
    query: |
      query($after: String) { viewer { repositories(first: 50, after: $after) {
        nodes { name } pageInfo { endCursor hasNextPage } } } }
  root: data.viewer.repositories.nodes
  paginate:
    strategy: cursor
    cursor_path: data.viewer.repositories.pageInfo.endCursor
    more_when: data.viewer.repositories.pageInfo.hasNextPage
    patch: {variables: {after: "${paginate.cursor}"}}
```

Window `older:` / `newer:` patches merge into the request the same way.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
