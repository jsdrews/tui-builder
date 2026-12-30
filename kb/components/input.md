---
type: Component Kind
title: input component
description: A one-line text field whose committed value other components read as ${input.NAME}.
tags:
- component
- input
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# input component

Vocabulary: [input field](/glossary/input-field.md), not to be confused with an
action [input](/glossary/input.md). Read by [on_input](/components/on-input.md).
Renders with tuilib's [pkg/input](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-input.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § `input` @ v0.10.0._[^tui-builder-docs-reference-components-md]

A one-line text field. It doesn't display a source; other components
read its committed value as `${input.NAME}` (NAME is the component's
name) in `on_input` / `on_cursor` binds and in actions.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `initial` | template | — | — | The value before anything is committed. It's bound for the first fetch. |
| `placeholder` | template | — | — | Shown while the field is empty. |
| `char_limit` | int | `0` (none) | — | The longest value accepted. |
| `mask` | bool | `false` | — | Shows typed characters as bullets (`app.glyphs.mask`). |

Tab onto the field to edit it; while it's being edited every key is
typing, so `q` and `esc` don't reach the app. **enter** commits the value,
and every component that reads it refetches. **esc** puts back the
committed value and leaves the field; enter starts editing again. Tabbing
away puts back anything typed but not committed.

An input is three rows tall: in a `vstack` it takes `fixed: 3` on its
own, and any other height is an error. In an `hstack`, `flex` / `fixed`
set its width as usual.

```yaml
search: {type: input, title: Search, placeholder: name…, initial: "${env.Q}"}
pods_table:
  type: table
  source: pods            # declares parameter q
  on_input:
    bind: {q: "${input.search}"}
```

**Validation:** an input doesn't take `source:`; `char_limit` can't be
negative; its fields are errors on other kinds.

## Examples

Example configs that use it: [anchored](/examples/anchored.md), [inputs](/examples/inputs.md).

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
