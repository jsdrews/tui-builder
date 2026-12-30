---
type: Example Config
title: action_prompts.yaml
description: the action menu, and actions that ask first.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/action_prompts.yaml
tags:
- example
- list
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-action-prompts-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/action_prompts.yaml
  title: 'tui-builder: examples/action_prompts.yaml @ v0.10.0'
---

# action_prompts.yaml

the action menu, and actions that ask first.

It declares components of kind [`list`](/components/list.md); actions of kind [`exec`](/actions/exec-actions.md).

Run it with `tui-builder examples/action_prompts.yaml`, or inspect its data layer with `wrangl examples/action_prompts.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
action_prompts.yaml — the action menu, and actions that ask first.

Press `a` for the menu. That is where verbs live now: it lists every
action this screen has, with its shortcut in the right column and a
reason next to anything unavailable. `enter` is the only key that
still fires an action directly, because it is activation rather than a
shortcut — which is why a verb needs no key at all unless you want
one. See `taste` below: no key, menu only.

There is no `prompts:` schema. An action declares typed `inputs:`, and
anything the binding doesn't fill via `bind:` is collected in a form
generated from those same declarations. One vocabulary, one namespace
(${inputs.*}), and the form can't drift out of step with the argv
because it is derived from it.

The widget follows the data type:
  (default)          single-line text input
  options: [...]     select, whatever the type
  type: bool         yes/no toggle
  mask: true         bullets instead of characters

Flow when an action fires:
  1. bind: templates resolve against the focused row
  2. any input still unset (and without a default) opens a form
  3. (if confirm:) a modal, which can preview ${inputs.*}
  4. dispatch — output streams into the output console (press `o`)

Every action here runs `echo`, so nothing external is needed.
```

## Config

```yaml
# action_prompts.yaml — the action menu, and actions that ask first.
#
# Press `a` for the menu. That is where verbs live now: it lists every
# action this screen has, with its shortcut in the right column and a
# reason next to anything unavailable. `enter` is the only key that
# still fires an action directly, because it is activation rather than a
# shortcut — which is why a verb needs no key at all unless you want
# one. See `taste` below: no key, menu only.
#
# There is no `prompts:` schema. An action declares typed `inputs:`, and
# anything the binding doesn't fill via `bind:` is collected in a form
# generated from those same declarations. One vocabulary, one namespace
# (${inputs.*}), and the form can't drift out of step with the argv
# because it is derived from it.
#
# The widget follows the data type:
#   (default)          single-line text input
#   options: [...]     select, whatever the type
#   type: bool         yes/no toggle
#   mask: true         bullets instead of characters
#
# Flow when an action fires:
#   1. bind: templates resolve against the focused row
#   2. any input still unset (and without a default) opens a form
#   3. (if confirm:) a modal, which can preview ${inputs.*}
#   4. dispatch — output streams into the output console (press `o`)
#
# Every action here runs `echo`, so nothing external is needed.
app:
  surface: filled
  title: Action inputs demo
  theme: nord

# The actions themselves — reusable, inspectable without a TTY:
#   wrangl --list-actions examples/action_prompts.yaml
#   wrangl --describe-action examples/action_prompts.yaml order --param fruit=Apple
actions:
  request:
    description: Ask for a quantity, then echo it
    inputs:
      # Bound from the selected row, so it never reaches the form.
      fruit:  {type: string, required: true}
      # Not bound by the binding below → this is what gets prompted for.
      amount: {label: "How many?", placeholder: "1", order: 1}
    run: [echo, "${inputs.amount} ${inputs.fruit}(s) requested"]

  order:
    description: Multi-field order form
    inputs:
      fruit:    {type: string, required: true}
      amount:   {label: Quantity, placeholder: "1", order: 1}
      # Options make it a select regardless of type; `default:` names the
      # starting choice by value rather than by index.
      priority: {label: Priority, options: [low, normal, high], default: normal, order: 2}
      # A bool renders the yes/no toggle.
      gift:     {label: "Gift wrap?", type: bool, default: "false", order: 3}
    run:
      - sh
      - -c
      - 'echo "ordered: ${inputs.amount} × ${inputs.fruit}, priority=${inputs.priority}, gift=${inputs.gift}"'
    message: "ordered ${inputs.amount} × ${inputs.fruit}"

  taste:
    description: A verb with no key, to prove one isn't needed
    inputs:
      fruit: {type: string, required: true}
    run: [echo, "tasting ${inputs.fruit}"]
    message: "tasted ${inputs.fruit}"

tui:
  components:
    fruits:
      type: list
      title: Pick a fruit, then press a key for an action
      filterable: true
      items:
        - Apple
        - Banana
        - Cherry
        - Date
  screen:
    title: Inputs
    layout:
      component: fruits
    actions:
      # `enter` — the one key that still fires directly. Everything else
      # is reached through the menu.
      - key: enter
        action: order
        group: write
        label: order
        from: fruits
        # The confirm message previews values the form just collected.
        confirm: "Order ${inputs.amount} ${selection}(s) as ${inputs.priority} priority?"
        bind: {fruit: "${selection}"}

      # `n` is a MENU shortcut, not a direct key: it dispatches while the
      # menu is open. Pressing `n` on the list does nothing.
      - key: n
        action: request
        group: write
        label: request
        from: fruits
        bind: {fruit: "${selection}"}

      # No key at all — reachable only from the menu. This is the payoff:
      # the alphabet stops being the ceiling on how many verbs a screen
      # can have, so a verb no longer has to earn a letter to exist.
      - action: taste
        group: read
        label: taste
        from: fruits
        bind: {fruit: "${selection}"}
```
