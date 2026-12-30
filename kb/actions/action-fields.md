---
type: Schema Reference
title: Action fields
description: type, description, inputs, run or request fields, extends, timeout, push, success/message/error_message, multi, exclusive and claim.
tags:
- schema
- action
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Action fields

See [actions](/actions/overview.md).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Action fields @ v0.10.0._[^tui-builder-docs-reference-actions-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | `exec`, or `push` when `push:` is set | — | `exec`, `http` or `push`. |
| `description` | string | — | — | One line, shown by `wrangl --list-actions`. |
| `inputs` | map | — | exec, http | Typed slots referenced as `${inputs.NAME}`. Filled from the binding's `bind:`, else collected in a generated form, else `default`. See [inputs](/docs/reference/actions.md#inputs). |
| `run` | list of template | — | required on exec | The argv. Not run through a shell: use `[sh, -c, "…"]` explicitly, so the quoting is visible. `${inputs.*}` and `${env.*}` substitute; other `${…}` (such as a shell's `${PAGER:-less}`) is left as written. |
| `method` | template | `POST` | http | HTTP method. |
| `url` | template | — | required on http | The endpoint. Tokens are escaped by where they sit, as in a [source url](/docs/reference/sources.md#http): path-escaped (keeping `/`, unless the input is `segment: true`) or query-escaped. |
| `headers` | map of template | — | http | Request headers. |
| `body` | template | — | http; one of `body` / `json` / `form` | Request body, sent as written after substitution. `Content-Type: application/json` unless `headers:` sets one. |
| `json` | any | — | http; one of `body` / `json` / `form` | Request body as any YAML value, encoded as JSON. Strings are templated before encoding, so a quote in an input can't break it. A string that is exactly one token, `"${inputs.count}"`, takes the input's type (a number for `int`, a boolean for `bool`), and drops its key when it resolves empty, so blank optional inputs are left out. |
| `form` | map of template or list | — | http; one of `body` / `json` / `form` | Request body as form fields, `application/x-www-form-urlencoded`. A list repeats the key; empty values are dropped. |
| `query` | map of template or list | — | http | Query parameters laid over the url's, templated and escaped. A list repeats the key; empty values are dropped. |
| `auth` | map | — | http | Authenticates the request, as on a source: one of `bearer`, `basic`, `api_key`, `oauth2`. See [auth](/docs/reference/sources.md#auth). Its secrets are masked as `•••` in console entries, error messages and `wrangl` dry runs. oauth2 tokens are shared with sources that have the same auth. |
| `extends` | string | — | http (implies it) | Takes the request from a [preset](/docs/reference/sources.md#presets): see [extending presets](/docs/reference/actions.md#extending-presets). |
| `unset` | list of string | — | with `extends` | Inherited fields to drop: `url`, `headers`, `query`, `auth`, `timeout`. |
| `timeout` | duration | `30s` | http | Request limit. |
| `push` | string | — | push | Opens this screen from `tui.screens`. See [push actions](/docs/reference/actions.md#push-actions). |
| `success` | expr | exec: `code == 0`; http: `code < 400` | exec, http | Decides whether the run worked, over `code` (exit or HTTP status), `output` (stdout or response body) and `body` (the parsed JSON body). For tools that exit non-zero on success, or an API's harmless 409: `code < 400 or code == 409`. |
| `message` | template | `action complete` | exec, http | Summary on success: shown in the statusbar and heading the console entry. Takes `${inputs.*}`, `${env.*}`, `${code}`, `${output}` and `${body.PATH}` (a field of a JSON response). |
| `error_message` | template | last stderr line (exec), status code (http) | exec, http | Summary on failure; same tokens. For JSON APIs, `${body.message}` (or wherever the API puts its reason) beats a bare status code. |
| `multi` | bool | `false` | exec, http | Runs over every marked row: one run per row, each tracked, cancellable and logged on its own. With `false`, the action is shown disabled while several rows are marked, rather than picking one. |
| `exclusive` | bool | `true` on http, `false` otherwise | — | Refuses a second run against a target it's already running on; the menu shows why until the first finishes. Other targets are unaffected. |
| `claim` | string or map | — | exec, http; not push or interactive | Makes the rows this action targets spin from the moment it starts, on a component with `activity:`. See [claims](/docs/reference/actions.md#claims). |

**Validation:**

- exec needs `run:` and takes no `url`, `method`, `headers`, `body`,
  `json` or `form`.
- http needs `url:` (or one from its preset) and takes no `run:`;
  `json`, `form` and `body` are mutually exclusive. `auth:` follows the
  source rules, including that `headers:` can't also set the header it
  owns.
- push needs `push:` and takes no `run:`, `url:`, `inputs:` or
  `multi: true`. The screen it names must exist in `tui.screens`, whether
  or not anything binds the action; a single-screen config has nothing
  to push to.
- Inputs follow the [input rules](/docs/reference/actions.md#inputs).

```yaml
actions:
  sync_app:
    type: http
    url: ${env.ARGOCD_URL}/api/v1/applications/${inputs.app}/sync
    headers: {Authorization: "Bearer ${env.ARGOCD_TOKEN}"}
    inputs: {app: {required: true}}
    success: code < 400 or code == 409
    error_message: ${body.message}
```

A PATCH that sends only what was filled in, and clears a field with a
literal (a literal `""` or `null` isn't a token, so it's kept):

```yaml
actions:
  edit_item:
    type: http
    method: PATCH
    url: ${env.API_URL}/items/${inputs.id}
    inputs:
      id:    {required: true, segment: true}
      name:  {}
      count: {type: int}
    json:
      name: ${inputs.name}       # left out when blank
      count: ${inputs.count}     # a number
      note: null                 # always sent, clearing the note
```

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
