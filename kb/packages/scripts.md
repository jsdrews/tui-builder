---
type: Go Command
title: scripts
description: migrateyaml rewrites tuiquery example YAMLs from the legacy data.sources + data.pipelines split into the unified polymorphic shape (one data.sources map, every entry carries a `type:`).
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/scripts
tags:
- go-command
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-scripts-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/scripts
  title: github.com/jsdrews/tui-builder/scripts source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/scripts
---

# scripts

Command `github.com/jsdrews/tui-builder/scripts`.

## Package documentation

migrate_yaml rewrites tuiquery example YAMLs from the legacy data.sources +
data.pipelines split into the unified polymorphic shape (one data.sources map,
every entry carries a `type:`).

Run:

    go run scripts/migrate_yaml.go examples/*.yaml

Per-file transforms:

  - For each entry in `data.pipelines:`:
  - Identify the operator (from / filter / project / derive / sort / union /
    compose / join / cache). `from:` alone → passthrough.
  - Lift the operator's sub-fields up onto the entry.
  - Add `type: <op>` at the head of the entry.
  - Move the entry into `data.sources:`.
  - For inline `pipe:` stages on any entry:
  - Convert `{filter: {where: X}}` → `{type: filter, where: X}` (same lift +
    type-prepend).
  - For components: rename `pipeline: X` → `source: X`.
  - Delete the `data.pipelines:` block entirely.

The yaml.v3 Node API preserves comments through edit + round-trip, so the
rewritten files keep their headers and inline annotations.

## Dependencies

Third-party imports: [`gopkg.in/yaml.v3`](/external/yaml-v3.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

Source: [scripts](https://github.com/jsdrews/tui-builder/tree/v0.10.0/scripts) at v0.10.0.
