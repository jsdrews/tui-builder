---
type: Schema Reference
title: Screens
description: Named screens with a title, a layout or tabs, and action bindings; each component is placed at most once per screen.
tags:
- schema
- config
- screens
- navigation
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# Screens

Each screen is a tui-builder [internal/screen](/packages/internal-screen.md)
model pushed onto tuilib's [screen stack](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/docs/guide/screens.md). Screens are opened
by [push actions](/actions/push-actions.md) and the [menu](/components/menu.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § Screens @ v0.10.0._[^tui-builder-docs-reference-app-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `title` | template | `app.title` on the first screen | — | Shown in the breadcrumb. On a pushed screen it can use `${selection…}` from the row that opened it. |
| `layout` | node | — | one of `layout` / `tabs` | The root of the screen's layout tree. |
| `actions` | list of binding | — | not with `tabs` | Action bindings: which actions this screen offers, on which keys, fed by which component's selection. See [actions.md](/docs/reference/actions.md#bindings). |
| `tabs` | list | — | one of `layout` / `tabs` | Makes this a tabbed screen. See [tabs](/docs/reference/app.md#tabs). |

**Validation:** each component may be placed at most once per screen (per
tab, on a tabbed screen).

A pushed screen's sources can take values from the row that opened it,
either by `${selection…}` tokens in their URL, argv or body, or through
the push binding's `bind:`, which fills their `parameters:`. See
[actions.md](/docs/reference/actions.md#push-actions).

```yaml
tui:
  initial: users
  screens:
    users:
      title: Users
      layout: {component: users_list}
      actions:
        - {key: enter, action: open_repos, from: users_list, bind: {user: "${selection}"}}
    repos:
      title: "${selection}'s repos"
      layout: {component: repos_table}
```

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
