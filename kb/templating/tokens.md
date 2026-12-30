---
type: Template Language
title: Tokens
description: ${namespace.key} placeholders (env, params, selection, cursor, inputs, body, window, input) resolved at set moments.
tags:
- templating
- tokens
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-templating-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/templating.md
  title: 'tui-builder: docs/reference/templating.md @ v0.10.0'
---

# Tokens

Vocabulary: [token](/glossary/token.md). When each namespace resolves is a
deliberate design choice: `${env.*}` once over the whole config
([rule 3b](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)),
`${selection.*}` at push time ([rule 4](/rules/rule-4-selection-substitution-happens-at-push-time-not.md)).

## Reference

_Excerpt from [docs/reference/templating.md](/docs/reference/templating.md) § Tokens @ v0.10.0._[^tui-builder-docs-reference-templating-md]

| Token | Resolves to | Where |
|---|---|---|
| `${env.NAME}` | The environment variable `NAME`; empty when unset | Everywhere a template is accepted |
| `${params.NAME}` | A bound source parameter | A source's `url`, `method`, `body`, `headers`, `path`, `command`, `env`, `initial_messages` |
| `${resume.since}` | Where a [resumable stream](/docs/reference/sources.md#resume) reconnects from: RFC 3339 UTC, empty on the first connect | A `resume:` stream's `url`, `body`, `headers`, `command`, `env`, `initial_messages` |
| `${selection}` | The focused row of a binding's `from:` component: a list's item, a table's first cell, a tree node's label, an eventlog item's key (`${selection.PATH}` reads that item's fields) | Binding `bind:` and `confirm:`; a pushed screen's title, component content and source fields |
| `${selection.N}` | A table row's Nth cell, 1-based | As above |
| `${selection.Title}` | The cell in the column titled `Title` (case-insensitive, exact) | As above |
| `${cursor}` … | The live focused row of an `on_cursor` driver (see [below](/docs/reference/templating.md#cursor)) | `on_cursor.bind` |
| `${input.NAME}` | The committed value of the [input](/docs/reference/components.md#input) named NAME on this screen | `on_input.bind`, `on_cursor.bind`; a binding's `bind:`, `confirm` and `notice`; an action's `run`, `url`, `method`, `headers`, `body` (resolved when the action runs) |
| `${inputs.NAME}` | An action input, after `bind:` and the form | An action's `run`, `url`, `method`, `headers`, `body`, `message`, `error_message`; a binding's `confirm` |
| `${code}`, `${output}` | Exit or HTTP status; stdout or response body | `message`, `error_message` |
| `${body.PATH}` | A field of the action's JSON response, by dot-path | `message`, `error_message` |
| `${window.*}` | The window being requested (offset, limit, filter, sort; on Anchored sources cursor, dir and limit) | A windowed exec source's `command`; an Anchored http source's `body`, `older` and `newer`; see [sources.md](/docs/reference/sources.md#window) |

### When tokens resolve

- **`${env.*}`** is substituted once over the whole config: by
  `tui-builder` after `app.prompts` runs (so a boot prompt can supply a
  variable), and by `wrangl` right after load. A resolved value is data:
  if it contains `${env.OTHER}`, that text is left alone.
  `wrangl --describe` deliberately shows the unsubstituted template, so
  secrets aren't printed.
- **`${params.*}`** is substituted when a caller binds the source. A
  token naming an undeclared parameter is left literal, so the typo is
  visible in the request.
- **`${selection…}`** is substituted when a binding fires or a screen is
  pushed, freezing the row at that moment. A column title that doesn't
  match is left literal.
- **`${cursor…}`** is substituted on every cursor move. Unresolved
  lookups become empty, so a missing column can't produce a request
  storm against a broken URL.
- **`${inputs.*}`** is substituted when the action runs. A known input
  with no value becomes empty. Unknown `${…}` text in an exec `run:` is
  left as written, so shell syntax like `${PAGER:-less}` survives.

Fields that name data rather than display text are never templated:
dot-paths (`root`, `value`, `path`, `item`, `label`) and expressions
(`where`, `keep`, `compute`, `by`, `on`, `success`, `busy_when`, `while`).

A good habit: let sources reference only `${params.*}` and `${env.*}`,
and map selections onto parameters in `bind:`. The source then works the
same from a screen, from `on_cursor`, and from
`wrangl --param`.

### Cursor

`${cursor…}` tokens read the driver named by `on_cursor.source`:

| Token | Table | List | Tree |
|---|---|---|---|
| `${cursor}` | first cell | the item | the node's label |
| `${cursor.N}` | Nth cell | `${cursor.1}` is the item | Nth path element (root is `.1`) |
| `${cursor.Title}` | cell by column title (case-insensitive, exact) | `${cursor.item}` | — |
| `${cursor.label}` | — | same as `${cursor}` | same as `${cursor}` |
| `${cursor.depth}` | number of cells | number of cells | number of path elements |
| `${cursor.path}` | cells joined with `/` | the item | path from the root, joined with `/` (e.g. a real file path) |

[^tui-builder-docs-reference-templating-md]: tui-builder: docs/reference/templating.md @ v0.10.0
