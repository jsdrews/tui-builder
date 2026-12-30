---
type: Schema Reference
title: app.prompts
description: An ordered list of fields collected in a form before the first screen renders, each written to an environment variable.
tags:
- schema
- config
- env
- prompts
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app.prompts

Prompts run before `${env.*}` substitution, which is why substitution can't live inside
`Load` ([rule 3b](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)).
Prompt fields share their vocabulary with [action inputs](/actions/inputs.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app.prompts` @ v0.10.0._[^tui-builder-docs-reference-app-md]

An ordered list of fields collected in a form before the first screen
renders. Each value is written to the environment variable named by
`key`, so the rest of the config reads it as `${env.KEY}`. If that
variable is already set, the field starts with its value. Cancelling the
form exits the program.

A prompt is a `key` plus the same field vocabulary an action input uses
(see [actions.md](/docs/reference/actions.md#inputs)).

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `key` | string | — | required | The environment variable the value is written to. |
| `type` | string | `string` | — | The data type: `string`, `int`, `bool` or `duration`. It also picks the widget: `bool` is a yes/no toggle, anything else a text input, unless `options:` makes it a select. |
| `label` | string | the key | — | The field's caption. |
| `default` | string | — | not with `required` | The starting value. For `bool`, `"true"` / `"false"`; with `options:`, one of the options. |
| `required` | bool | `false` | not with `default` | The form won't submit while the field is empty. On a select, nothing is chosen until the user reaches the field, which chooses the first option; the form won't submit before then. |
| `description` | string | — | — | One-line summary, shown by `wrangl --describe`. |
| `placeholder` | string | — | text inputs | Hint shown inside an empty text input. |
| `options` | list of string | — | not with `mask` | Turns the field into a select over these values. |
| `mask` | bool | `false` | not with `options` | Shows typed characters as bullets. Display only: the value is still the real string everywhere else. |
| `order` | int | `0` | — | Sort position in the form. Ties break alphabetically. |
| `validate` | expr | — | — | An expression over `value`, true when the answer is acceptable; the form won't submit until it is. See [action inputs](/docs/reference/actions.md#inputs). |
| `invalid` | string | `not accepted` | `validate` | The message shown when `validate` is false. |

**Validation:** `key` is required; `type` must be one of the four data
types; `required` and `default` are mutually exclusive; `mask` and
`options` conflict; `validate` must compile, and `invalid` needs it.

```yaml
app:
  prompts:
    - {key: GH_USER, label: GitHub user, required: true}
    - {key: SORT, options: [updated, stars], default: updated}
    - {key: GH_TOKEN, mask: true}
```

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
