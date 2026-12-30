---
type: Source Feature
title: Window filter rules (filter_ops)
description: Declares once how an API filters every field (Django-style name__icontains, year__gte), instead of listing each filter.
tags:
- source
- window
- filter
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Window filter rules (filter_ops)

Part of [window](/source-features/window.md). Each
[comparison](/glossary/comparison.md) in the user's filter is sent as the
param these rules name. The filter grammar itself is tuilib's
[pkg/query](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-query.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Filter rules @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Many APIs filter every field the same way — Django-style
`?name__icontains=tolk`, `?year__gte=1950` — without the spec listing
each one. `filter_ops` says it once:

```yaml
window:
  search_param: name__icontains              # bare text, as before
  filter_ops:
    contains: "${column.value}__icontains"   # name:tolk     → ?name__icontains=tolk
    eq:       "${column.value}"              # name=tolkien  → ?name=tolkien
    gte:      "${column.value}__gte"         # year>=1950    → ?year__gte=1950
    lte:      "${column.value}__lte"         # year<=2000    → ?year__lte=2000
  filter_except: [Id, Created]
  filters:
    Author: author                           # string: contains only
    Year: {gte: year_from, lte: year_to}     # its own params per comparison
```

- **Comparisons**, as typed in the filter bar: `contains` (`name:x`),
  `eq` (`name=x`), `ne` (`name!=x`), `gt` (`year>x`), `gte` (`year>=x`),
  `lt` (`year<x`), `lte` (`year<=x`). A `~regex` term is sent under
  `contains`, as before.
- **Columns covered:** every visible column of a bound table whose
  `value:` is one plain key, which is `${column.value}`. Nested paths,
  fallback lists, hidden columns, `filter_except` titles and columns
  `filters:` names are left out. Number columns aren't guessed: list
  them in `filter_except`, or give them their own `filters:` map.
- **A comparison the column can't send** (`year<2000` with no `lt`) is
  left out of the request, with a notice: "`<` isn't supported on Year".
  It isn't searched for as text.
- Exec windows get `contains` only, through `${window.filters.NAME}`.
- Only the param name is templated; the value is sent as typed.

`wrangl` on a windowed source returns its first page.

```yaml
books:
  type: http
  url: https://openlibrary.org/search.json?q=tolkien&fields=title,author_name
  root: docs
  window:
    prefetch: 1
    offset_param: offset
    limit_param: limit
    total_path: numFound
    search_param: q          # "hobbit"         → ?q=hobbit
    filters: {Author: author} # "author:tolkien" → ?author=tolkien
```

An API that lists what it can sort by, such as an `order_by` enum,
says so once on the source instead of on every column:

```yaml
things:
  type: http
  url: https://api.example.com/things
  root: entries
  window:
    page_param: page
    limit_param: per_page
    total_path: total
    sort_param: order_by
    sort_desc_prefix: "-"
    sort_fields: [name, created_at]   # columns with value: name / created_at sort
```

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
