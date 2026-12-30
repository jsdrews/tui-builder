---
type: Example Config
title: http_paginated.yaml
description: walk every page of an API up front, into one list.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_paginated.yaml
tags:
- example
- http
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-http-paginated-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_paginated.yaml
  title: 'tui-builder: examples/http_paginated.yaml @ v0.10.0'
---

# http_paginated.yaml

walk every page of an API up front, into one list.

It declares data sources of kind [`http`](/source-kinds/http.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/http_paginated.yaml`, or inspect its data layer with `wrangl examples/http_paginated.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
http_paginated.yaml — walk every page of an API up front, into one list.

`paginate:` fetches page after page and concatenates them. APIs say
"there's another page" in different ways, and each `strategy:` reads
one of them:

  link    the response names the next page's URL (in the body, or in a
          `Link:` header — `next_path: "link:next"`)
  cursor  the response names a token for the next page, which goes back
          in the query string (cursor_param) or the body (patch:)
  offset  the walk counts items: ?offset=0, 30, 60, …
  page    the walk counts pages: ?page=1, 2, 3, … (page_start: 0 for
          zero-based APIs)

Each stops on its own signal (no next URL, no cursor, the total
reached, an empty page), on `more_when:` turning false, or at
`max_pages` (20 unless set). Both APIs here are public, with no key.

Try it:

  task wrangl -- examples/http_paginated.yaml photos | jq length       # 150
  task wrangl -- examples/http_paginated.yaml hn_stories | jq length   # 100

A cursor walk looks the same. Slack, with the cursor in the query:

  paginate:
    strategy: cursor
    cursor_path: response_metadata.next_cursor   # "" on the last page
    cursor_param: cursor
    limit_param: limit
    page_size: 200

Notion, with the cursor in the JSON body:

  json: {page_size: 100}
  paginate:
    strategy: cursor
    cursor_path: next_cursor
    more_when: has_more
    patch: {start_cursor: "${paginate.cursor}"}   # left out on page 1

And Stripe, where the cursor is the last item's id:

  paginate:
    strategy: cursor
    cursor_path: "last:id"
    cursor_param: starting_after
    more_when: has_more
```

## Config

```yaml
# http_paginated.yaml — walk every page of an API up front, into one list.
#
# `paginate:` fetches page after page and concatenates them. APIs say
# "there's another page" in different ways, and each `strategy:` reads
# one of them:
#
#   link    the response names the next page's URL (in the body, or in a
#           `Link:` header — `next_path: "link:next"`)
#   cursor  the response names a token for the next page, which goes back
#           in the query string (cursor_param) or the body (patch:)
#   offset  the walk counts items: ?offset=0, 30, 60, …
#   page    the walk counts pages: ?page=1, 2, 3, … (page_start: 0 for
#           zero-based APIs)
#
# Each stops on its own signal (no next URL, no cursor, the total
# reached, an empty page), on `more_when:` turning false, or at
# `max_pages` (20 unless set). Both APIs here are public, with no key.
#
# Try it:
#
#   task wrangl -- examples/http_paginated.yaml photos | jq length       # 150
#   task wrangl -- examples/http_paginated.yaml hn_stories | jq length   # 100
#
# A cursor walk looks the same. Slack, with the cursor in the query:
#
#   paginate:
#     strategy: cursor
#     cursor_path: response_metadata.next_cursor   # "" on the last page
#     cursor_param: cursor
#     limit_param: limit
#     page_size: 200
#
# Notion, with the cursor in the JSON body:
#
#   json: {page_size: 100}
#   paginate:
#     strategy: cursor
#     cursor_path: next_cursor
#     more_when: has_more
#     patch: {start_cursor: "${paginate.cursor}"}   # left out on page 1
#
# And Stripe, where the cursor is the last item's id:
#
#   paginate:
#     strategy: cursor
#     cursor_path: "last:id"
#     cursor_param: starting_after
#     more_when: has_more

app:
  surface: filled
  title: Paginated fetch demo

data:
  sources:
    # JSONPlaceholder sends `Link: <…?_page=2…>; rel="next"`, GitHub-style.
    photos:
      type: http
      url: https://jsonplaceholder.typicode.com/photos?_page=1&_limit=30
      paginate:
        strategy: link
        next_path: "link:next"
        max_pages: 5

    # Hacker News search (Algolia) counts pages from 0 and says how many
    # there are.
    hn_stories:
      type: http
      url: https://hn.algolia.com/api/v1/search_by_date
      query: {tags: story, hitsPerPage: "25"}
      root: hits
      paginate:
        strategy: page
        page_param: page
        page_start: 0
        more_when: "page + 1 < nbPages"
        max_pages: 4

tui:
  components:
    photos:
      type: table
      title: Photos
      source: photos
      columns:
        - {title: ID,     width: 6,  value: id,        sort: number}
        - {title: Album,  width: 6,  value: albumId,   sort: number}
        - {title: Title,  width: 60, value: title}
      filterable: true
    stories:
      type: table
      title: Newest HN stories
      source: hn_stories
      columns:
        - {title: Points, width: 7,  value: points, sort: number, align: right}
        - {title: Title,  width: 60, value: title}
        - {title: By,     width: 16, value: author}
      filterable: true
  screen:
    layout:
      hstack:
        - {component: photos}
        - {component: stories}
```
