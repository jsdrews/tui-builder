---
type: Source Feature
title: Anchored windows
description: Windows read by walking from an edge item to the items before or after it, for APIs that can't jump to row N — set window.cursor.
tags:
- source
- window
- anchored
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Anchored windows

Makes the source an [AnchoredSource](/contracts/anchored-source.md).
Vocabulary: [anchored](/glossary/anchored.md), [cursor](/glossary/cursor.md),
[patch](/glossary/patch.md). Often displayed in an
[eventlog](/components/eventlog.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Anchored windows @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Some APIs can't jump to row N: Elasticsearch past 10,000 hits
(`search_after`), log APIs filtered by timestamp, and any API that pages
with an `?after=<token>`. They're **Anchored**: read by walking from an
edge item to the items before or after it. Setting `cursor:` makes a
window Anchored. An eventlog bound to one opens at the newest item and
walks older as you scroll up, or, with `anchor: oldest`, opens at the
oldest and walks newer.

Each request carries the edge item's cursor, which direction to walk,
and the page size:

- **http:** the `older:` or `newer:` map is merged into `body:` (a JSON
  object), or, for a request with no body, set as query parameters. A
  value that is exactly `${window.cursor}` takes the cursor's JSON value
  (an ES sort array stays an array) and is left out of the first request,
  which has no cursor yet. Inside `body:` text, `${window.limit}` is a
  number and `${window.search}` / `${window.filters.NAME}` are escaped for
  a JSON string. `search_param` and, with no body, `filters:` still name
  query parameters.
- **exec:** the command reads `${window.cursor}` (a string cursor
  unquoted, anything else as JSON), `${window.dir}` (`older` or `newer`)
  and `${window.limit}`, plus the usual filter tokens.

Answer an older walk newest first, as a descending sort does; tui-builder
reverses it. `${window.limit}` is one more than the page size: whether the
extra item comes back is how tui-builder knows that edge has more.

Items are held by cursor plus the component's `key:`, so two items with
the same cursor (log lines stamped the same millisecond) both stay.

```yaml
logs:
  type: http
  method: POST
  url: ${env.ES_URL}/app-logs/_search
  root: hits.hits
  body: '{"query": {"query_string": {"query": "${window.search}*"}}, "size": ${window.limit}}'
  window:
    cursor: sort
    older: {sort: [{"@timestamp": desc}, {_id: desc}], search_after: "${window.cursor}"}
    newer: {sort: [{"@timestamp": asc},  {_id: asc}],  search_after: "${window.cursor}"}
```

An Anchored window has no offsets, total or user sort, so `offset_param`,
`total_path`, `sort_param`, `sorts`, `sort_desc_prefix` and `prefetch`
don't apply. Where it opens is `anchor:`; the eventlog's `start:` is for
paged sources and is rejected here. An eventlog or a table can bind one;
a table over an Anchored source is a span table (see
[components.md](/docs/reference/components.md#table)).

### Jumping to a cursor

`anchor:` can be a template instead of `newest` / `oldest`. It resolves
to a cursor (a timestamp, an id), and the view opens there. When it
reads an [input](/docs/reference/components.md#input) (`${input.NAME}`), committing that
input jumps again. A template that resolves empty means `newest`.
Templates take `${input.*}` and `${env.*}`.

The value is sent as the cursor: text a JSON parser can't read is sent
as a JSON string, so a typed `2026-10-11T09:00:00Z` reaches
`search_after` as a string, and `[1760173200000]` stays an array.

The first request walks older from the cursor, which most APIs answer
*excluding* the item at the cursor itself. That item arrives with the
newer side, so the view settles a row from where it jumped. For a
typed time, which rarely matches an item exactly, that's the item you
wanted anyway.

```yaml
jump_to: {type: input, title: Jump to (RFC 3339)}

logs:
  # …as above…
  window:
    cursor: sort
    anchor: "${input.jump_to}"
```

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
