---
type: Glossary Term
title: Window
description: A source read a slice at a time, because its whole set is too big to hold.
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

# Window

A [source](/glossary/source.md) read a slice at a time, because its whole set is too big to hold. A window is either [seekable](/glossary/seekable.md) or [anchored](/glossary/anchored.md).

**Avoid:** page (for the source), paginated source (that's one that walks every page up front)

The runtime contract is [WindowedSource](/contracts/windowed-source.md); the schema is the [`window` field](/source-features/window.md).

Glossary section: Data layer. From [CONTEXT.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md).
