---
type: Source Kind
title: http source
description: Requests a URL and parses the response — REST and JSON APIs, GraphQL, kube proxies, and streamed endpoints with follow true.
tags:
- source
- leaf
- http
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# http source

A [leaf](/glossary/leaf.md) kind; it implements
[Source](/contracts/source-interface.md), streams with `follow: true`
([StreamingSource](/contracts/streaming-source.md)), and can be
[windowed](/contracts/windowed-source.md). Its sub-features have their own
concepts: [locators](/source-features/locators.md),
[GraphQL](/source-features/graphql.md),
[auth](/source-features/auth.md), [retry](/source-features/retry.md),
[paginate](/source-features/paginate.md) and
[window](/source-features/window.md). Share base URLs and auth across
sources with a [preset](/source-features/presets.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `http` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Requests a URL and parses the response. For REST and JSON APIs,
GraphQL (see [`graphql`](/docs/reference/sources.md#graphql)), kube proxies, and streamed
endpoints with `follow: true`.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `url` | template | — | required | The endpoint. Tokens are escaped by where they sit; see [requests](/docs/reference/sources.md#requests). |
| `method` | template | `POST` with a body, else `GET` | — | HTTP method. |
| `headers` | map of template | — | — | Request headers. They win over every header set for you (`Accept`, `User-Agent`, `Content-Type`). Credentials belong in `auth:`, which keeps them out of output. |
| `auth` | map | — | — | Authenticates every request: `bearer`, `basic`, `api_key` or `oauth2`. See [`auth`](/docs/reference/sources.md#auth). |
| `retry` | map | — (no retries) | — | Tries a failed request again, honouring the server's rate-limit headers. See [`retry`](/docs/reference/sources.md#retry). |
| `conditional` | bool | `true` | — | Conditional GET: send `If-None-Match` / `If-Modified-Since`, and keep the last value on a `304`. Applies to a `GET` source with no `paginate`, `window` or `follow`. `false` turns it off. |
| `max_body` | size | `50MB` | — | The largest response read (per page): `512KB`, `200MB`. A bigger one fails the source. |
| `query` | map of template or list | — | — | Query parameters, laid over any written in `url`. A list becomes repeated keys; an empty value drops its key. See [requests](/docs/reference/sources.md#requests). |
| `json` | any | — | not with `form`, `body` | Request body written as YAML and sent as JSON, with `Content-Type: application/json`. See [requests](/docs/reference/sources.md#requests). |
| `form` | map of template or list | — | not with `json`, `body` | Request body sent URL-encoded, with `Content-Type: application/x-www-form-urlencoded`. Values work as in `query`. |
| `body` | template | — | not with `json`, `form` | Request body, sent as written after substitution. |
| `graphql` | map | — | not with `json`, `form`, `body` | A GraphQL request: `query` and `variables`. See [GraphQL](/docs/reference/sources.md#graphql). |
| `empty_on` | list of int | — | not a 2xx | Statuses answered with the empty result (`null`) instead of an error, e.g. `[404]` for a lookup. See [responses](/docs/reference/sources.md#responses). |
| `error_path` | [locator](/docs/reference/sources.md#locators) | built-in guesses | — | Where an error's message is. On a 2xx, a value there makes the response an error. See [responses](/docs/reference/sources.md#responses). |
| `follow` | bool | `false` | not with `paginate`, `window` | Streams: holds the response open and emits one event per line (kube `?follow=true`, SSE, NDJSON feeds). |
| `paginate` | map | — | json; not with `follow`, `window` | Walks every page up front into one list. See [`paginate`](/docs/reference/sources.md#paginate). |
| `window` | map | — | json; not with `follow`, `paginate` | Fetches only the rows on screen and lets the server filter and sort. See [`window`](/docs/reference/sources.md#window). |

```yaml
releases:
  type: http
  url: https://api.github.com/repos/jsdrews/tui-builder/releases
  refresh: 5m
  timeout: 15s
  headers:
    Accept: application/vnd.github+json
  auth:
    bearer: ${env.GITHUB_TOKEN}
```

### Requests

**The query string** is built in layers, each winning over the one
before on a shared key:

1. parameters written in `url:`
2. `query:`
3. what a [`window`](/docs/reference/sources.md#window) or [`paginate`](/docs/reference/sources.md#paginate) sets on each
   request

```yaml
issues:
  type: http
  url: https://api.github.com/repos/${params.repo}/issues?per_page=50
  query:
    state: ${params.state}       # left out when the parameter is empty
    labels: [bug, triage]        # ?labels=bug&labels=triage
```

A key that a window writes on every request (`offset_param`,
`limit_param`, and an Anchored window's `older:` / `newer:` keys when
there's no body) can't also be set in `url:` or `query:`, since it would
be overwritten each time; that's a load error. A key it writes only
some of the time (`search_param`, `sort_param`, `filters`) may: the
value written is the default until the user searches, sorts or
filters.

A next URL that `paginate:` follows is used exactly as the server sent
it, without `query:`.

**Tokens in `url:`** are escaped by where they sit, so a value with a
space, `?` or `&` can't break the request:

| Where | Escaping | Example |
|---|---|---|
| before the path | none: it's the base | `${env.API_URL}/items` |
| in the path | path-escaped, keeping `/` | `/repos/${params.full_name}` with `owner/my repo` → `/repos/owner/my%20repo` |
| in the path, [`segment: true`](/docs/reference/sources.md#parameters) | fully path-escaped | `/users/${params.id}` with `a/b` → `/users/a%2Fb` |
| in the query string | query-escaped | `?q=${input.search}` with `a&b` → `?q=a%26b` |

Some servers and proxies decode `%2F` back into a separator, or reject
it; that's the server's behaviour, not something a config can change.

**Bodies:** at most one of `json:`, `form:` and `body:`. `json:` is
any YAML value, encoded as JSON. Its strings are templated *before*
encoding, so a quote in a value can't break it, and a string that is
exactly one token takes a typed value: `"${params.limit}"` is a number
for an `int` parameter and a boolean for a `bool` one. A token inside a
longer string substitutes as text, and an exact-token value that
resolves empty drops its key.

```yaml
search:
  type: http
  url: ${env.ES_URL}/logs/_search          # POST: it has a body
  json:
    size: "${params.limit}"                # a number
    query: {match: {message: "${params.q}"}}
```

A window's `older:` / `newer:` patches and `find.body` deep-merge into
`json:`, and merge as top-level fields into `form:`.

**Headers set for you**, unless `headers:` sets them: `Accept:
application/json`, `User-Agent: tui-builder/<version>` (`wrangl/<version>`
from wrangl), and the `Content-Type` of a `json:` or `form:` body.

### Responses

**Empty results:** a `204`, a `2xx` with no body, and any status listed
in `empty_on:` answer with the empty result (`null`, or `""` with
`format: text`): a component shows nothing, and a join lookup finds no
match.

**Errors:** any other non-`2xx` is an error, reported as
`<source>: HTTP 404 Not Found — <message>`. The message comes from
`error_path:` when it's set; otherwise the first of these that holds a
string: `message`, `error.message`, `error`, `error_description`,
`detail`, `title`, `errors.0.message`; otherwise the first 200 bytes of
the body. The output console shows the request and the body it got
back.

A `2xx` is an error only when `error_path:` is set and finds something
there: the way a GraphQL API reports errors on a `200`. If `root:` still
finds data in an error's body, that data is shown alongside the error.

```yaml
user:
  type: http
  url: https://api.example.com/users/${params.id}
  empty_on: [404]                 # no such user: show nothing
  error_path: error.detail        # where this API puts its message
```

## Examples

Example configs that use it: [action_http_argocd](/examples/action_http_argocd.md), [filter_demo](/examples/filter_demo.md), [graphql_github](/examples/graphql_github.md), [http_countries](/examples/http_countries.md), [http_paginated](/examples/http_paginated.md), [http_refresh](/examples/http_refresh.md), [http_window](/examples/http_window.md), [inline_pipe_demo](/examples/inline_pipe_demo.md), [inspector_auto](/examples/inspector_auto.md), [kube](/examples/kube.md), [kube_multi](/examples/kube_multi.md), [on_cursor](/examples/on_cursor.md), [params_demo](/examples/params_demo.md), [prompts_boot](/examples/prompts_boot.md), [push_actions](/examples/push_actions.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
