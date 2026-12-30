---
type: Schema Reference
title: Action inputs
description: Typed slots an action needs filled, by its binding or in a generated form; boot prompts share the vocabulary.
tags:
- schema
- action
- input
- form
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
---

# Action inputs

Vocabulary: [input](/glossary/input.md). Missing inputs are collected with tuilib's
[pkg/form](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-form.md). Referenced as `${inputs.NAME}`
([tokens](/templating/tokens.md)).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Inputs @ v0.10.0._[^tui-builder-docs-reference-actions-md]

An input is a typed slot an action needs filled. The same field
vocabulary describes [boot prompts](/docs/reference/app.md#appprompts). Any input the
binding doesn't fill is collected in a form generated from these fields,
so every input is fillable one way or another.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `type` | string | `string` | — | The data type: `string`, `int`, `bool` or `duration`. It also picks the form widget: `bool` is a yes/no toggle, anything else a text input, unless `options:` makes it a select. |
| `required` | bool | `false` | not with `default` | Must have a value before the action runs. On a select, nothing is chosen until the user reaches the field, which chooses the first option; the form won't submit before then. |
| `default` | string | — | not with `required` | The value when nothing else supplies one, and the form field's starting value. For `bool`, `"true"` / `"false"`; with `options:`, one of the options. |
| `description` | string | — | — | Shown by `wrangl --list-actions`. |
| `segment` | bool | `false` | http | The value is one URL path segment: in the `url:` path it's fully escaped, `/` included. An OpenAPI `in: path` parameter. |
| `label` | string | the input name | — | The form field's caption. |
| `placeholder` | string | — | text inputs | Hint inside an empty text input. |
| `options` | list of string | — | not with `mask` | Turns the field into a select over these values. |
| `mask` | bool | `false` | not with `options` | Shows typed characters as bullets. Display only: the real value is used everywhere else. |
| `order` | int | `0` | — | Field order in the form; ties break alphabetically. |
| `validate` | expr | — | — | An [expression](/docs/reference/templating.md#expressions) over `value` (the answer: a string, or a bool for a yes/no field), true when it's acceptable. The form won't submit until it is: `value matches '^[a-z0-9-]+$'`, `int(value) <= 10`. An empty optional answer isn't checked. |
| `invalid` | string | `not accepted` | `validate` | The message shown on the field when `validate` is false. |

```yaml
inputs:
  name:
    validate: "value matches '^[a-z0-9-]+$'"
    invalid: lowercase letters, digits and dashes only
  replicas: {type: int, validate: "int(value) <= 10", invalid: at most 10}
  region: {options: [eu, us], required: true}
```

**Validation:** `type` is one of the four; `required` and `default` are
mutually exclusive; `mask` and `options` conflict; `validate` must
compile, and `invalid` needs it. `validate` / `invalid` are errors on a
source's `parameters:`, which no form collects.

[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
