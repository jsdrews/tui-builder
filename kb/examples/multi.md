---
type: Example Config
title: multi.yaml
description: three-level drilldown demonstrating multi-screen navigation.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/multi.yaml
tags:
- example
- inspector
- list
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-multi-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/multi.yaml
  title: 'tui-builder: examples/multi.yaml @ v0.10.0'
---

# multi.yaml

three-level drilldown demonstrating multi-screen navigation.

It declares components of kind [`inspector`](/components/inspector.md), [`list`](/components/list.md).

Run it with `tui-builder examples/multi.yaml`, or inspect its data layer with `wrangl examples/multi.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
multi.yaml — three-level drilldown demonstrating multi-screen navigation.

  regions  ──enter──▶  cities (in selected region)  ──enter──▶  detail
                                                                  ▲
                                                         ${selection}
                                                         substituted at push time

Breadcrumb fills as you push:    My-App › Regions › Europe › London
esc pops back; q at the root quits.

A push action wires a keystroke on <from> to open <push>.
The source component's selection is captured and substituted into the
target screen's config as ${selection} (and ${selection.COLNAME} or
${selection.N} for table sources).
```

## Config

```yaml
# multi.yaml — three-level drilldown demonstrating multi-screen navigation.
#
#   regions  ──enter──▶  cities (in selected region)  ──enter──▶  detail
#                                                                   ▲
#                                                          ${selection}
#                                                          substituted at push time
#
# Breadcrumb fills as you push:    My-App › Regions › Europe › London
# esc pops back; q at the root quits.
#
# A push action wires a keystroke on <from> to open <push>.
# The source component's selection is captured and substituted into the
# target screen's config as ${selection} (and ${selection.COLNAME} or
# ${selection.N} for table sources).
app:
  surface: filled
  title: World Atlas
  theme: nord

tui:
  components:
    regions:
      type: list
      title: Regions
      filterable: true
      items:
        - Europe
        - Asia
        - Americas
        - Africa

    # Same component re-used across "cities" screens (one per region) —
    # each push substitutes the parent selection into Title + Items.
    region_cities:
      type: list
      title: Cities in ${selection}
      filterable: true
      items:
        - London
        - Paris
        - Berlin
        - Madrid
        - Reykjavík
        - Istanbul

    city_detail:
      type: inspector
      title: ${selection}
      initial_depth: 2
      fields:
        - {label: name,        value: "${selection}"}
        - label: location
          children:
            - {label: country,   value: TBD}
            - {label: continent, value: TBD}
        - label: stats
          children:
            - {label: founded, value: TBD}
            - {label: notes,   value: "Detail page for ${selection} — populate from a data source later."}
  screens:
    regions:
      title: Regions
      layout: {component: regions}
      actions:
        - {key: enter, name: open_cities, push: cities, from: regions}

    cities:
      title: ${selection}
      layout: {component: region_cities}
      actions:
        - {key: enter, name: open_detail, push: detail, from: region_cities}

    detail:
      title: ${selection}
      layout: {component: city_detail}
  initial: regions
```
