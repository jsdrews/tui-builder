---
type: Source Feature
title: cache (leaf field)
description: Memoises a leaf's fetches keyed on its bound parameter values, so sweeping a cursor over rows already visited doesn't refetch them.
tags:
- source
- cache
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# cache (leaf field)

Not to be confused with the [cache operator](/operators/cache.md), which
holds one snapshot of an upstream for a TTL. Most useful under
[on_cursor](/components/on-cursor.md) and [join](/operators/join.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `cache` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Memoises a source's fetches, keyed on its bound parameter values: many
calls with the same values within the TTL make one upstream request.
For sources fed by `on_cursor` or join lookups, so sweeping a cursor
over rows already visited doesn't refetch them. Streamed events pass
through uncached, and errors aren't cached. Distinct from the
[`type: cache`](/docs/reference/pipelines.md#cache) operator, which holds one snapshot.

Join lookups get a cache automatically (60s TTL, 100 entries); declare
`cache:` to change the numbers.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `ttl` | duration | — | required | How long an entry stays fresh. |
| `size` | int | `100` | — | Maximum entries; the least recently used is evicted. Negative is unbounded. |

```yaml
user_posts:
  type: http
  parameters: {user_id: {type: int, required: true}}
  url: https://api.example.com/users/${params.user_id}/posts
  cache: {ttl: 5m, size: 200}
```

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
