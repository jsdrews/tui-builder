---
type: Architecture Rule
title: 'Rule 1: YAML is the API. Don''t add Go for what YAML can express'
description: YAML is the API.
tags:
- rule
- architecture
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Rule 1: YAML is the API. Don't add Go for what YAML can express

If a user request can be answered with a YAML pattern using existing
schema, document the pattern. Don't add a new schema field.

Example: "I want to drill from a list to a detail view" — that's
existing multi-screen + `on_key`. Don't add a `drilldown:` field.

If the user request *can't* be expressed in YAML, the smallest extension
is the right answer:

- New per-component-kind capability → new field on `cfg.Component`
- New leaf-source or operator field → new field on `cfg.Source`
- New layout primitive → new tag in `cfg.Node`'s tagged union

Each addition costs a schema field, a validator clause, a build-layer
mapping, and a docs entry — keep that overhead in mind when accepting
scope.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
