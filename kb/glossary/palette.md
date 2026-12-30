---
type: Glossary Term
title: Palette
description: The colours a screen is drawn in, picked by name (`app.theme`) and cycled with `t`.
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

# Palette

The colours a screen is drawn in, picked by name (`app.theme`) and cycled with `t`.

**Avoid:** using "theme" for the palette alone (tuilib's theme is a palette, a surface and glyphs together)

tui-builder passes the choice to tuilib's [pkg/palette](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-palette.md); the schema field is `app.theme` ([app block](/config/app-block.md)).

Glossary section: Presentation layer. From [CONTEXT.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md).
