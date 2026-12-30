---
type: Example Config
title: params_demo.yaml
description: parameterized HTTP source via the new `parameters:`
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/params_demo.yaml
tags:
- example
- http
- passthrough
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-params-demo-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/params_demo.yaml
  title: 'tui-builder: examples/params_demo.yaml @ v0.10.0'
---

# params_demo.yaml

parameterized HTTP source via the new `parameters:`

It declares data sources of kind [`http`](/source-kinds/http.md), [`passthrough`](/operators/passthrough.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/params_demo.yaml`, or inspect its data layer with `wrangl examples/params_demo.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
params_demo.yaml — parameterized HTTP source via the new `parameters:`
block.

The point of this example is the schema, not the data. Each source can
declare typed inputs that callers (wrangl --param, TUI push site,
pipeline operators) must supply before the source can run. Inputs are
referenced in URL / header / body templates as ${params.<name>} — same
substitution machinery as ${env.*}.

Try it:

  # required param missing → clear error
  task wrangl -- examples/params_demo.yaml posts_by_user

  # required param supplied; optional `limit` falls back to default
  task wrangl -- examples/params_demo.yaml posts_by_user --param user_id=1

  # both params supplied
  task wrangl -- examples/params_demo.yaml posts_by_user --param user_id=3 --param limit=10

Public API: jsonplaceholder.typicode.com — no auth, stable, 10 users.
```

## Config

```yaml
# params_demo.yaml — parameterized HTTP source via the new `parameters:`
# block.
#
# The point of this example is the schema, not the data. Each source can
# declare typed inputs that callers (wrangl --param, TUI push site,
# pipeline operators) must supply before the source can run. Inputs are
# referenced in URL / header / body templates as ${params.<name>} — same
# substitution machinery as ${env.*}.
#
# Try it:
#
#   # required param missing → clear error
#   task wrangl -- examples/params_demo.yaml posts_by_user
#
#   # required param supplied; optional `limit` falls back to default
#   task wrangl -- examples/params_demo.yaml posts_by_user --param user_id=1
#
#   # both params supplied
#   task wrangl -- examples/params_demo.yaml posts_by_user --param user_id=3 --param limit=10
#
# Public API: jsonplaceholder.typicode.com — no auth, stable, 10 users.
app:
  surface: filled
  title: Params Demo
data:
  sources:
    posts_by_user:
      type: http
      # parameters declares the source's required and optional inputs.
      # Each entry is a typed slot; callers bind values, sources reference
      # them via ${params.<name>}.
      parameters:
        user_id:
          type: int
          required: true
          description: jsonplaceholder user id (1-10)
        limit:
          type: int
          default: 5
          description: maximum posts to return
      url: https://jsonplaceholder.typicode.com/users/${params.user_id}/posts?_limit=${params.limit}
      timeout: 10s
    user_posts:
      type: passthrough
      from: posts_by_user
tui:
  # Minimal table so the YAML validates as a complete tui-builder config.
  # wrangl ignores components / screen entirely; this only matters if you
  # point tui-builder at the file. For TUI use, params would need to be
  # bound from env (`from_env:`) or from a boot prompt — not part of this
  # POC. wrangl is the focal point.
  components:
    posts:
      type: table
      title: Posts
      columns:
        - {title: ID, width: 6, sortable: true, value: id}
        - {title: User, width: 6, sortable: true, value: userId}
        - {title: Title, flex: 2, value: title}
      source: user_posts
  screen:
    layout:
      component: posts
```
