---
type: Example Config
title: inspector_auto.yaml
description: auto-derive fields from any JSON response.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/inspector_auto.yaml
tags:
- example
- http
- inspector
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-inspector-auto-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/inspector_auto.yaml
  title: 'tui-builder: examples/inspector_auto.yaml @ v0.10.0'
---

# inspector_auto.yaml

auto-derive fields from any JSON response.

It declares data sources of kind [`http`](/source-kinds/http.md); components of kind [`inspector`](/components/inspector.md).

Run it with `tui-builder examples/inspector_auto.yaml`, or inspect its data layer with `wrangl examples/inspector_auto.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
inspector_auto.yaml — auto-derive fields from any JSON response.

Instead of declaring every `{label:, path:}` up front, set `auto: true`
and the inspector walks the fetched value directly:

  - map[string]any → one field per key (keys sorted alphabetically for
    determinism), with nested maps rendered as expandable Children
    rather than stringified.
  - []any → numbered `[0]`, `[1]`, … children.
  - scalars → their natural rendering (numbers without trailing `.0`,
    booleans as `true`/`false`, `nil` as `null`).

This is the "show me whatever this endpoint returns" mode — handy for
REST responses you haven't mapped yet, k8s manifests, or any object
whose shape varies too much to declare statically.

Trade-offs:
  - No column formatting / no ColorRules (they're per-declared-field).
  - Labels are the raw JSON keys — `metadata`, not `Metadata`. If you
    want relabeling or coloring, switch to the declared `fields:` mode.

The example fetches a single GitHub repo record — a good stand-in
because the response has strings, numbers, booleans, nested objects
(`owner`, `license`, `permissions`), and arrays (`topics`).
```

## Config

```yaml
# inspector_auto.yaml — auto-derive fields from any JSON response.
#
# Instead of declaring every `{label:, path:}` up front, set `auto: true`
# and the inspector walks the fetched value directly:
#
#   - map[string]any → one field per key (keys sorted alphabetically for
#     determinism), with nested maps rendered as expandable Children
#     rather than stringified.
#   - []any → numbered `[0]`, `[1]`, … children.
#   - scalars → their natural rendering (numbers without trailing `.0`,
#     booleans as `true`/`false`, `nil` as `null`).
#
# This is the "show me whatever this endpoint returns" mode — handy for
# REST responses you haven't mapped yet, k8s manifests, or any object
# whose shape varies too much to declare statically.
#
# Trade-offs:
#   - No column formatting / no ColorRules (they're per-declared-field).
#   - Labels are the raw JSON keys — `metadata`, not `Metadata`. If you
#     want relabeling or coloring, switch to the declared `fields:` mode.
#
# The example fetches a single GitHub repo record — a good stand-in
# because the response has strings, numbers, booleans, nested objects
# (`owner`, `license`, `permissions`), and arrays (`topics`).
app:
  surface: filled
  title: Inspector auto-derive
  theme: nord

data:
  sources:
    repo:
      type: http
      url:     https://api.github.com/repos/charmbracelet/bubbletea
      refresh: 10m
      timeout: 15s
      headers:
        Accept:               application/vnd.github+json
        X-GitHub-Api-Version: "2022-11-28"

tui:
  components:
    repo_inspector:
      type: inspector
      title: charmbracelet/bubbletea
      filterable: true
      initial_depth: 1     # show top-level keys, hide their subtrees until expanded
      source: repo
      auto: true           # walk the response; no `fields:` needed
      # Rules on an auto inspector say which fields they color by
      # `path:` from the record root; `*` matches any one key or index.
      color_rules:
        - {path: archived, when: "true", color: red}
        - {path: license.spdx_id, color: cyan}
        - {path: stargazers_count, when: ">= 10K", color: green}

  screen:
    title: Repo (auto)
    layout:
      component: repo_inspector
```
