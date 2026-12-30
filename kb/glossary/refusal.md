---
type: Glossary Term
title: Refusal
description: A window query the source rejected as unsupported (an http 400 or 422), so asking again won't help.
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

# Refusal

A [window](/glossary/window.md) query the [source](/glossary/source.md) rejected as unsupported (an http 400 or 422), so asking again won't help. A refused sort makes its column unavailable for the life of the table.

**Avoid:** using Refusal for a failure, which might work if tried again (timeouts, 5xx, auth)

Glossary section: Data layer. From [CONTEXT.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/CONTEXT.md).
