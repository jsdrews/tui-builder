---
type: External Project
title: termenv
description: Terminal capability and colour-profile detection for Go.
resource: https://github.com/muesli/termenv
tags:
- external
- go
- terminal
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v0.16.0
---

# termenv

Not owned by this bundle. Upstream: [muesli/termenv](https://github.com/muesli/termenv).
tui-builder pins v0.16.0. [cmd/tui-builder](/packages/cmd-tui-builder.md) uses its
`Profile` type to force a colour depth from `TUI_BUILDER_COLORS` or `app.colors`,
and otherwise leaves detection to Lip Gloss.

## Imported by

Packages that import it directly: [cmd/tui-builder](/packages/cmd-tui-builder.md).
