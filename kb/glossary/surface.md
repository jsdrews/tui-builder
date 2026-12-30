---
type: Glossary Term
title: Surface
description: 'How every pane''s edge and body are drawn: lines, a filled card, a band, a shadow or a side bar.'
tags:
- glossary
- tui-builder
- presentation-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-context-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md
  title: tui-builder glossary (CONTEXT.md)
---

# Surface

How every pane's edge and body are drawn: lines, a filled card, a band, a shadow or a side bar. Chosen independently of the [palette](/glossary/palette.md) (`app.surface`) and cycled with `T`.

**Avoid:** border style, skin

tui-builder passes the choice to tuilib's [pkg/surface](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-surface.md); the schema field is `app.surface` ([app block](/config/app-block.md)).

Glossary section: Presentation layer. From [CONTEXT.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md).
