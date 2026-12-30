---
type: Example Config
title: file_fixture.yaml
description: read a JSON file off disk. Useful for fixtures,
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/file_fixture.yaml
tags:
- example
- file
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-file-fixture-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/file_fixture.yaml
  title: 'tui-builder: examples/file_fixture.yaml @ v0.10.0'
---

# file_fixture.yaml

read a JSON file off disk. Useful for fixtures,

It declares data sources of kind [`file`](/source-kinds/file.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/file_fixture.yaml`, or inspect its data layer with `wrangl examples/file_fixture.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
file_fixture.yaml — read a JSON file off disk. Useful for fixtures,
offline demos, and any "I generated this nightly" workflow.

`refresh: 5s` re-reads the file on every tick so you can edit the
fixture in another window and watch the table update. With `refresh:`
unset, the file is read once on screen entry; press `r` to re-read.
```

## Config

```yaml
# file_fixture.yaml — read a JSON file off disk. Useful for fixtures,
# offline demos, and any "I generated this nightly" workflow.
#
# `refresh: 5s` re-reads the file on every tick so you can edit the
# fixture in another window and watch the table update. With `refresh:`
# unset, the file is read once on screen entry; press `r` to re-read.
app:
  surface: filled
  title: Fixture file
  theme: nord

data:
  sources:
    fixture:
      type: file
      path: ./examples/fixtures/people.json
      root: people
      refresh: 5s

tui:
  components:
    people_table:
      type: table
      title: People
      filterable: true
      source: fixture
      initial_sort: {column: Name, desc: false}
      columns:
        - {title: Name,    width: 18, sortable: true, value: name}
        - {title: Role,    width: 16, sortable: true, value: role}
        - {title: Team,    width: 14, sortable: true, value: team}
        - {title: Joined,  width: 12, sortable: true, value: joined}
  screen:
    title: People
    layout:
      component: people_table
```
