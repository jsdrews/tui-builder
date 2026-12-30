---
type: Example Config
title: marking.yaml
description: multi-select via `markable:`.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/marking.yaml
tags:
- example
- exec
- list
- table
- tree
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-marking-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/marking.yaml
  title: 'tui-builder: examples/marking.yaml @ v0.10.0'
---

# marking.yaml

multi-select via `markable:`.

It declares data sources of kind [`exec`](/source-kinds/exec.md); components of kind [`list`](/components/list.md), [`table`](/components/table.md), [`tree`](/components/tree.md); actions of kind [`exec`](/actions/exec-actions.md).

Run it with `tui-builder examples/marking.yaml`, or inspect its data layer with `wrangl examples/marking.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
marking.yaml — multi-select via `markable:`.

A markable component grows a mark gutter and binds:

  x    toggle the mark under the cursor
  X    extend from the last mark to the cursor (range)
  A    mark all
  D    mark none

Marks are held by KEY, never by index. That is the whole design: a
source that repolls can return the same rows in a different order, and
an index-held mark would slide onto whichever row now occupies that
slot. Try it — mark a pod below, then wait for the 3s refresh. The
fixture reverses its order every read, and your mark stays put.

Where the key comes from depends on the kind:

  list    the item's display string (duplicates collapse onto one
          mark, which is the right answer for a list of names)
  tree    the node's path — the same identity tuilib already uses for
          expansion state, so marking there needs no configuration
  table   `mark_key:`, read from the ORIGINAL source item rather than
          the rendered cells. So the identity can be a field the table
          never displays, which is usually the right one.

`mark_key:` is REQUIRED on a source-bound markable table, and is
deliberately not defaulted to the first column. Both obvious defaults
fail silently and data-dependently:

  non-unique  a Name column that repeats across namespaces collapses
              two rows onto one key, so marking one marks both
  volatile    an AGE / STATUS / RESTARTS column changes on the next
              poll, so the marks evaporate or land elsewhere

One load error the author fixes once beats a selection that goes wrong
at 2am. Note the table below keys on `uid`, a column it never shows.

A surprise worth knowing: marks survive filtering. A key does not care
whether its row is on screen, so you can mark a row, filter it away,
and still be holding it.
Marks are what `multi: true` acts on. Press `a` with rows marked and
the menu titles itself "3 items"; a verb without `multi: true` shows
up disabled with a reason rather than silently picking one of them.
A multi verb fans out into one run per row — separately tracked,
separately cancellable, each logged under its own name in `o`.
```

## Config

```yaml
# marking.yaml — multi-select via `markable:`.
#
# A markable component grows a mark gutter and binds:
#
#   x    toggle the mark under the cursor
#   X    extend from the last mark to the cursor (range)
#   A    mark all
#   D    mark none
#
# Marks are held by KEY, never by index. That is the whole design: a
# source that repolls can return the same rows in a different order, and
# an index-held mark would slide onto whichever row now occupies that
# slot. Try it — mark a pod below, then wait for the 3s refresh. The
# fixture reverses its order every read, and your mark stays put.
#
# Where the key comes from depends on the kind:
#
#   list    the item's display string (duplicates collapse onto one
#           mark, which is the right answer for a list of names)
#   tree    the node's path — the same identity tuilib already uses for
#           expansion state, so marking there needs no configuration
#   table   `mark_key:`, read from the ORIGINAL source item rather than
#           the rendered cells. So the identity can be a field the table
#           never displays, which is usually the right one.
#
# `mark_key:` is REQUIRED on a source-bound markable table, and is
# deliberately not defaulted to the first column. Both obvious defaults
# fail silently and data-dependently:
#
#   non-unique  a Name column that repeats across namespaces collapses
#               two rows onto one key, so marking one marks both
#   volatile    an AGE / STATUS / RESTARTS column changes on the next
#               poll, so the marks evaporate or land elsewhere
#
# One load error the author fixes once beats a selection that goes wrong
# at 2am. Note the table below keys on `uid`, a column it never shows.
#
# A surprise worth knowing: marks survive filtering. A key does not care
# whether its row is on screen, so you can mark a row, filter it away,
# and still be holding it.
# Marks are what `multi: true` acts on. Press `a` with rows marked and
# the menu titles itself "3 items"; a verb without `multi: true` shows
# up disabled with a reason rather than silently picking one of them.
# A multi verb fans out into one run per row — separately tracked,
# separately cancellable, each logged under its own name in `o`.
app:
  surface: filled
  title: Marking
  theme: nord

actions:
  touch:
    description: Echo one pod's name — fans out over marked rows
    multi: true
    inputs:
      name: {type: string, required: true}
    run: [echo, "touched ${inputs.name}"]

  count:
    description: Not multi — disabled while more than one row is marked
    inputs:
      name: {type: string, required: true}
    run: [echo, "only ${inputs.name}"]

data:
  sources:
    pods:
      type: exec
      # Emits the same three pods every time, but reverses their order
      # on each call — the reordering-poll case, made deterministic.
      command:
        - sh
        - -c
        - |
          if [ -f /tmp/tui-builder-mark-flip ]; then
            rm -f /tmp/tui-builder-mark-flip
            printf '%s' '[{"uid":"u3","name":"db","status":"Running"},{"uid":"u2","name":"api","status":"CrashLoopBackOff"},{"uid":"u1","name":"web","status":"Running"}]'
          else
            touch /tmp/tui-builder-mark-flip
            printf '%s' '[{"uid":"u1","name":"web","status":"Running"},{"uid":"u2","name":"api","status":"CrashLoopBackOff"},{"uid":"u3","name":"db","status":"Running"}]'
          fi
      refresh: 3s

tui:
  components:
    pods:
      type: table
      title: Pods — mark with x, then watch the 3s refresh reorder them
      filterable: true
      markable: true
      source: pods
      # The identity. Never rendered — there is no uid column below.
      mark_key: uid
      columns:
        - {title: Name,   width: 20, sortable: true, value: name}
        - {title: Status, width: 24, sortable: true, value: status}

    fruits:
      type: list
      title: List — keys on the item string
      filterable: true
      markable: true
      items: [Apple, Apricot, Banana, Blueberry, Cherry, Date, Fig, Grape]

    project:
      type: tree
      title: Tree — keys on the node path
      searchable: true
      markable: true
      initial_depth: 2
      root:
        label: tui-builder
        children:
          - label: internal
            children:
              - {label: build}
              - {label: config}
          - label: examples
            children:
              - {label: marking.yaml}
              - {label: chrome.yaml}

  screen:
    actions:
      - action: touch
        group: write
        label:  touch
        from:   pods
        # One confirm gates the whole fan-out, not one per row. The
        # count is appended automatically — the author's template
        # resolved against a single row, so alone it would name one pod
        # while touching three.
        confirm: "Touch ${selection.Name}?"
        bind:   {name: "${selection.Name}"}
      - action: count
        group: read
        label:  count
        from:   pods
        bind:   {name: "${selection.Name}"}
    title: Multi-select
    layout:
      hstack:
        - flex: 2
          component: pods
        - flex: 1
          vstack:
            - {flex: 1, component: fruits}
            - {flex: 1, component: project}
```
