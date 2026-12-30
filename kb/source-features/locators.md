---
type: Source Feature
title: Locators
description: Where a response-level value (error_path, paginate.next_path, window.total_path) is read from — a body dot-path, a header, or a Link header entry.
tags:
- source
- http
- locator
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Locators

Vocabulary: [locator](/glossary/locator.md). Used by
[http](/source-kinds/http.md), [paginate](/source-features/paginate.md)
and [window](/source-features/window.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Locators @ v0.10.0._[^tui-builder-docs-reference-sources-md]

The response-level fields (`error_path`, `paginate.next_path`,
`window.total_path`) take a **locator**: where in the response a value
is read from.

| Locator | Reads |
|---|---|
| `meta.total` | a dot-path into the raw response body, before `root:` |
| `header:X-Total-Count` | a response header (any case; the first value if it's sent twice) |
| `link:next` | the URL of the `Link` header entry with that `rel`, resolved against the request URL |
| `last:id` | a dot-path into the last item, after `root:` |

A value that isn't there means "not there": no total, no next page, no
message. A total that isn't a number counts as missing. A `Link` entry
marked `results="false"` (Sentry's last page) counts as missing.

Fields that read inside each item (`window.cursor`, `find.position`, a
column's `value:`, `mark_key:`) take a dot-path only.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
