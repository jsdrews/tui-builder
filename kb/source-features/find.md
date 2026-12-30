---
type: Source Feature
title: find
description: Lets / search with n and N ask the source where the next match is, instead of searching only the items loaded.
tags:
- source
- window
- search
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# find

Part of [window](/source-features/window.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `find` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Without `find:`, `/` searches only the items loaded, and `n` / `N` stop
at the edge of what's held. With it, they ask the source where the next
match is. On http, `find:` is a patch over the source's request, like
`older:` / `newer:`; on exec it's a `command:` of its own:

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `params` | map | — | http: one of `params` / `body` | Query parameters set on the search request. |
| `body` | map | — | http: one of `params` / `body` | Fields merged into the request's JSON body. |
| `command` | list of template | — | exec; required there | The argv that prints the match, in the source's own shape (its `root:` and fields). Must reference `${window.term}`. |
| `position` | path | — | required on a paged source; not on an Anchored one | The path in the matching item to its 0-based position in the (filtered) set. |

Its tokens are `${window.term}` (what was searched for), `${window.dir}`
(`older` / `newer`: before or after the current item),
`${window.cursor}` (the current item's cursor) and `${window.from}` (its
position, on a paged source), plus the view's filter as on any window
request. `${window.limit}` is `1`.

The reply's first item is the match; none means there's no further
match. An Anchored view re-anchors at the match's cursor; a paged one
scrolls to its position.

```yaml
window:
  cursor: sort
  older: {…}
  newer: {…}
  find:
    body:
      query: {query_string: {query: "${window.term}"}}
      search_after: "${window.cursor}"
      sort: [{"@timestamp": desc}]
```

On exec, the same tokens go into `command:`, so one script can answer
both the window and the search:

```yaml
command: [sh, -c, &script "…", sh, page, "${window.offset}", "${window.limit}"]
window:
  total_path: total
  find:
    command: [sh, -c, *script, sh, find, "${window.term}", "${window.dir}", "${window.from}"]
    position: pos
```

`tui-builder init eventlog` writes a working one.

**Validation:** `find` needs `params` or `body` on http, and `command`
(which references `${window.term}`, and whose program isn't a template)
on exec; each refuses the other's. `position` is required on a paged
source and an error on an Anchored one.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
