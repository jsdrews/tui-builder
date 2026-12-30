---
type: Action Kind
title: push actions
description: Opens another screen from tui.screens, carrying the focused row along; navigation, so no inputs, output or exclusivity.
tags:
- action
- navigation
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/actions.md
  title: 'tui-builder: docs/reference/actions.md @ v0.10.0'
- id: tui-builder-docs-guide-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/guide/actions.md
  title: 'tui-builder: docs/guide/actions.md @ v0.10.0'
---

# push actions

`${selection.*}` tokens in the pushed screen are substituted at push time
([rule 4](/rules/rule-4-selection-substitution-happens-at-push-time-not.md)),
with ANSI stripped ([rule 5](/rules/rule-5-always-strip-ansi-when-capturing-selection.md)).

## Reference

_Excerpt from [docs/reference/actions.md](/docs/reference/actions.md) § Push actions @ v0.10.0._[^tui-builder-docs-reference-actions-md]

A push opens another screen from `tui.screens`, carrying the focused row
along. It's navigation, so it has no inputs, output or exclusivity.

On the destination screen, the focused row of the binding's `from:`
component is available as `${selection…}` in the screen title and in its
sources' templated fields. The binding's `bind:` fills the destination's
sources' `parameters:`; a required parameter with no argument is reported
when the push happens.

```yaml
actions:
  open_pod:
    push: pod
tui:
  screens:
    pods:
      layout: {component: pods_table}
      actions:
        - key: enter
          action: open_pod
          from: pods_table
          bind: {namespace: "${selection.Namespace}", name: "${selection.Name}"}
    pod:
      title: "${selection.Name}"
      layout: {component: pod_detail}   # source declares namespace, name
```

## Drill down with push

_Excerpt from [docs/guide/actions.md](/docs/guide/actions.md) § Drill down with push @ v0.10.0._[^tui-builder-docs-guide-actions-md]

A push action opens another screen. The focused row of `from:` is
available there as `${selection…}`, and `bind:` fills the destination's
source parameters:

```yaml
actions:
  open_pod: {push: pod}
tui:
  screens:
    pods:
      layout: {component: pods_table}
      actions:
        - key: enter
          action: open_pod
          from: pods_table
          bind: {namespace: "${selection.Namespace}", name: "${selection.Name}"}
    pod:
      title: ${selection.Name}
      layout: {component: pod_detail}
```

[^tui-builder-docs-guide-actions-md]: tui-builder: docs/guide/actions.md @ v0.10.0
[^tui-builder-docs-reference-actions-md]: tui-builder: docs/reference/actions.md @ v0.10.0
