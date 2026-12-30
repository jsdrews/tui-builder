---
type: Go Command
title: internal/fixture/things/thingsd
description: 'Command thingsd serves the things fixture, for running a generated config against it by hand: go run ./internal/fixture/things/thingsd -addr localhost:8765 The spec is at /openapi.yaml and /openapi.json, and a websocket of status changes at /events; every route but the spec wants `Authorization: Be…'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things/thingsd
tags:
- go-command
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-fixture-things-thingsd-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things/thingsd
  title: github.com/jsdrews/tui-builder/internal/fixture/things/thingsd source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/fixture/things/thingsd
---

# internal/fixture/things/thingsd

Command `github.com/jsdrews/tui-builder/internal/fixture/things/thingsd`.

## Package documentation

Command thingsd serves the things fixture, for running a generated config
against it by hand:

    go run ./internal/fixture/things/thingsd -addr localhost:8765

The spec is at /openapi.yaml and /openapi.json, and a websocket of status
changes at /events; every route but the spec wants `Authorization: Bearer
fixture-token`.

## Dependencies

It imports [internal/fixture/things](/packages/internal-fixture-things.md).

Source: [internal/fixture/things/thingsd](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things/thingsd) at v0.10.0.
