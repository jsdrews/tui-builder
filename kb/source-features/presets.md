---
type: Source Feature
title: Presets
description: A named, partial leaf under data.presets that sources extend to share settings such as base URL, headers, auth and parameters.
tags:
- source
- preset
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# Presets

Vocabulary: [preset](/glossary/preset.md). http [actions](/actions/extending-presets.md)
can extend the same preset, so reads and writes share one base URL and auth.

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § Presets @ v0.10.0._[^tui-builder-docs-reference-sources-md]

A preset is a named, partial leaf under `data.presets:`. A source names
one with `extends:` and inherits its fields, so ten sources against one
API don't each repeat its base URL, headers and timeout. A preset
produces nothing: a component can't bind to it and `wrangl` can't run
it.

http [actions](/docs/reference/actions.md#extending-presets) can extend a preset too,
taking its url, headers, query, auth and timeout.

```yaml
data:
  presets:
    github:
      type: http
      url: https://api.github.com
      headers: {Accept: application/vnd.github+json}
      timeout: 15s
  sources:
    issues:
      extends: github
      url: /repos/${params.repo}/issues     # → https://api.github.com/repos/…
      parameters:
        repo: {type: string, required: true}
```

How a source's fields combine with its preset's:

| Field kind | Fields | Rule |
|---|---|---|
| Single values | `method`, `timeout`, `format`, `root`, `refresh`, `body`, `follow`, … | The source's replaces the preset's. |
| String maps | `headers`, `env` | Merged key by key. The source wins on a shared key, and `""` drops an inherited key. |
| Lists | `command`, `initial_messages` | The source's replaces the whole list. |
| Blocks | `paginate`, `window`, `resume`, `cache` | The source's replaces the whole block; they never merge. |
| `url` | | An absolute url (with a scheme, or starting with a token like `${env.BASE}`) replaces the preset's. Any other is appended to the preset's path with one `/` between: `/v1` + `/users` is `/v1/users`. Query strings in both merge, the source's winning on a shared key. |
| `parameters` | | The union of both. A source that redeclares a name replaces the preset's whole declaration, and `${params.NAME}` anywhere, the preset's url included, is filled by the source's caller. |
| `type` | | Inherited. If both set it, they must match. |

`unset: [field, …]` drops inherited fields. Setting a field to `null`,
`false` or `0` reads the same as leaving it out, so it can't override a
preset's value: unset it instead. A preset may itself `extends:` one other preset,
so org-wide settings can sit under per-API ones.

**Validation:** a preset is any leaf field except `pipe:`, and its keys
are checked strictly: an unknown one is an error that suggests the
nearest field (`unknown field "timout" (did you mean timeout?)`). Its
`type`, if set, is a leaf kind. `extends:` names a preset that exists,
and chains have no cycles. A preset and a source can't share a name.
Everything else is checked on the merged source, so a preset can leave
out what a source must have.

`wrangl --list` shows presets in their own section, and `wrangl
--describe` on a source shows its preset chain and marks each inherited
field `(from <preset>)`. `wrangl --describe <preset>` shows the preset
and the sources that extend it.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
