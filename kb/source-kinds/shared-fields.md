---
type: Schema Reference
title: Fields shared by leaf sources
description: type, parameters, root, format, refresh, poll_hidden, timeout, cache, pipe, extends, unset and resume.
tags:
- schema
- source
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Fields shared by leaf sources

Every [leaf](/glossary/leaf.md) kind accepts these. Operators have their own
[shared fields](/operators/shared-fields.md).

## Sources

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Sources @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Every entry in `data.sources:` has a `type:`. **Leaf** kinds fetch from
outside the program and are covered here: `http`, `exec`, `file`,
`websocket`, `static` and `merge`. **Operator** kinds transform other
entries and are covered in [pipelines.md](/docs/reference/pipelines.md). Both share one
map, so a component or `wrangl` addresses either by name.

How a source delivers data over time follows from its fields; there is
no `lifecycle:` setting:

| Cadence | When |
|---|---|
| streamed | `websocket`, or `http` / `exec` with `follow: true`: events arrive as they happen |
| polled | `refresh:` is set: fetched again on that interval |
| one-shot | neither: fetched once (and again on `r`) |

A source that declares a required parameter with no default "needs
params": it can only run once a caller passes arguments for them (a push binding,
`on_cursor`, a join, or `wrangl --param`).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Fields shared by leaf sources @ v0.10.0._[^tui-builder-docs-reference-sources-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | — | required | `http`, `exec`, `file`, `websocket`, `static` or `merge` (or an operator, see [pipelines.md](/docs/reference/pipelines.md)). |
| `parameters` | map | — | any kind | Typed inputs the source references as `${params.NAME}`. See [parameters](/docs/reference/sources.md#parameters). |
| `root` | string | — (whole value) | — | Dot-path selecting the iterable inside the response, e.g. `items` or `data.results`. |
| `format` | string | `json` | — | `json` parses the response; `text` keeps it as a raw string (for logs and plain-text endpoints). |
| `refresh` | duration | — (fetch once) | not with `follow` | Poll interval. A hidden tab or a screen under a push skips its polls and refetches when shown again. |
| `poll_hidden` | bool | `false` | — | Keeps polling while the source's tab is hidden or its screen is covered by a push. TUI-only: `wrangl` ignores it. |
| `timeout` | duration | `10s` | http, exec, websocket | Per-fetch limit. On websocket it bounds only the initial connect; ignored with `follow: true`. |
| `cache` | map | — | sources with `parameters:` | Memoises fetches per parameter combination. See [`cache`](/docs/reference/sources.md#cache). |
| `pipe` | list | — | — | Transform stages applied to this source's output. See [pipelines.md](/docs/reference/pipelines.md#pipe). |
| `extends` | string | — | any leaf kind | The [preset](/docs/reference/sources.md#presets) this source inherits fields from. |
| `unset` | list | — | with `extends` | Inherited fields to drop, by name: `unset: [paginate, refresh]`. |
| `resume` | map | — | streams: websocket, or exec / http with `follow: true` | Reconnects exactly: tracks each line's timestamp, resumes from the last one and skips repeats. See [`resume`](/docs/reference/sources.md#resume). |

**Validation:** `format` is `json` or `text`; `refresh`, `timeout` and
`cache.ttl` parse as durations. Every `${params.NAME}` in a templated
field names a declared parameter.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
