---
type: Concept
title: Components
description: Panes on a screen, keyed by name under tui.components; each is static, holding YAML content, or bound to a source by name.
tags:
- component
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-components-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/components.md
  title: 'tui-builder: docs/reference/components.md @ v0.10.0'
---

# Components

Vocabulary: [component](/glossary/component.md),
[input field](/glossary/input-field.md),
[focused row](/glossary/focused-row.md). Each kind is a thin mapping onto a
tuilib component ([rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md)),
built in [internal/build](/packages/internal-build.md). To add a kind, follow
[adding a component type](/playbooks/add-component-type.md). The narrative
guide is [components](/docs/guide/components.md).

## Reference

_Excerpt from [docs/reference/components.md](/docs/reference/components.md) § Components @ v0.10.0._[^tui-builder-docs-reference-components-md]

Components live in `tui.components:`, keyed by name, and are placed on
screens by layout nodes (see [app.md](/docs/reference/app.md#layout-nodes)). A component
is either **static**, holding content declared in the YAML, or
**source-bound**, populated from a `data.sources` entry named by
`source:` after every fetch.

| Kind | Shows | Static content | Source-bound mapping |
|---|---|---|---|
| [`list`](/docs/reference/components.md#list) | one string per row | `items:` | `item:` |
| [`table`](/docs/reference/components.md#table) | rows and columns | `rows:` | each column's `value:` |
| [`logview`](/docs/reference/components.md#logview) | appended lines, searchable | `lines:` | none (lines as-is) |
| [`textview`](/docs/reference/components.md#textview) | one block of text | `content:` | none (text as-is) |
| [`tree`](/docs/reference/components.md#tree) | a hierarchy, expandable | `root:` | `label:` + `children:` or `group_by:` |
| [`inspector`](/docs/reference/components.md#inspector) | label/value pairs, nested | `fields:` | each field's `path:`, or `auto:` |
| [`eventlog`](/docs/reference/components.md#eventlog) | a timeline of paged events or lines | — | `key:` + `text:` (windowed sources only) |
| [`menu`](/docs/reference/components.md#menu) | screens to open, grouped, filterable | `items:` | — (static only) |

[^tui-builder-docs-reference-components-md]: tui-builder: docs/reference/components.md @ v0.10.0
