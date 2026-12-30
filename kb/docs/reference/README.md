---
type: Documentation Page
title: Config reference
description: Every field tui-builder's YAML accepts, one page per area.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/README.md
tags:
- docs
- tui-builder
- reference
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-readme-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/README.md
  title: 'tui-builder: docs/reference/README.md @ v0.10.0'
x-okfgen-repo-path: docs/reference/README.md
---

# Config reference

Every field tui-builder's YAML accepts, one page per area. Each section
has a field table, the validation rules that apply, and a minimal
example. For a guided tour, start with the [README](https://github.com/jsdrews/tui-builder/blob/main/README.md); for
complete, runnable configs, browse [`examples/`](https://github.com/jsdrews/tui-builder/tree/main/examples).

| Page | Covers |
|---|---|
| [app.md](/docs/reference/app.md) | The top-level shape, `app:` (title, theme, glyphs, borders, keys, boot prompts, env), `tui.screen` / `tui.screens`, and layout nodes |
| [components.md](/docs/reference/components.md) | Every component kind: list, table, logview, textview, tree, inspector, eventlog, input, menu, plus columns, metrics, color rules, colors, `activity:`, `on_cursor:` and `on_input:` |
| [sources.md](/docs/reference/sources.md) | Leaf sources: http, exec, file, websocket, static, merge, plus `parameters:`, `paginate:`, `window:` and `cache:` |
| [pipelines.md](/docs/reference/pipelines.md) | Operator sources: passthrough, filter, project, derive, sort, union, compose, join, cache, and inline `pipe:` chains |
| [actions.md](/docs/reference/actions.md) | The `actions:` registry, screen action bindings, inputs and generated forms, reserved keys |
| [templating.md](/docs/reference/templating.md) | Every `${…}` token and where it resolves, dot-paths, the expression language, color values |

## Conventions

- **Field tables** use the columns **Field | Type | Default | Valid
  on/with | What it does**. "—" means no default (unset) or no
  restriction.
- **Types:** `string`, `int`, `bool`, `duration` (a Go duration string
  such as `500ms`, `30s`, `5m`), `path` (a dot-path, or a list of
  dot-paths tried in order; see [templating.md](/docs/reference/templating.md#dot-paths)),
  `expr` (an expression; see
  [templating.md](/docs/reference/templating.md#expressions)), `template` (a string that
  takes `${…}` tokens), `color` (see
  [templating.md](/docs/reference/templating.md#color-values)), `map` and `list`.
- **Validation** is done at load, by both `tui-builder` and `wrangl`. A
  rule listed under a section is a load error with a message naming the
  field, not a silent fallback.

A test (`internal/config/reference_test.go`) fails when a config field
has no row in these pages, so a schema change and its documentation land
together.

`tui-builder init <kind>` prints an example of any component kind or
source type with every field these pages list for it, commented out, so
you can see a kind's options in a config rather than a table. See
[the CLI page](/docs/cli/tui-builder.md#tui-builder-init-kind).
