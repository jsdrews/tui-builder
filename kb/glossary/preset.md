---
type: Glossary Term
title: Preset
description: A named, partial leaf under `data.presets` that sources `extends:` to share settings, including declared parameters.
tags:
- glossary
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-context-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md
  title: tui-builder glossary (CONTEXT.md)
---

# Preset

A named, partial [leaf](/glossary/leaf.md) under `data.presets` that [sources](/glossary/source.md) `extends:` to share settings, including declared [parameters](/glossary/parameter.md). It is not a source and produces nothing. Only a preset can be extended, and a preset is never a [pipeline](/glossary/pipeline.md).

**Avoid:** connection, api, client, template, base

Schema: [presets](/source-features/presets.md).

Glossary section: Data layer. From [CONTEXT.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md).
