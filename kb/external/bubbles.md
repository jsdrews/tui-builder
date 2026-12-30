---
type: External Project
title: Bubbles
description: Charm's library of ready-made Bubble Tea components (text input, viewport, spinner, key bindings, table, …).
resource: https://github.com/charmbracelet/bubbles
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v1.0.0
---

# Bubbles

Not owned by this bundle. Upstream: [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles).
tui-builder pins v1.0.0. It uses `bubbles/key` for key bindings, plus a few
pieces (`textinput`, `spinner`, `cursor`) inside the TUI layer. tuilib wraps most
Bubbles components and tells apps not to use some of them directly
([don't use bubbles/table](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/anti-patterns/don-t-use-bubbles-table-directly.md),
[don't instantiate textinput.New](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/anti-patterns/don-t-instantiate-textinput-new-directly.md)).

## Imported by

Packages that import it directly: [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/build](/packages/internal-build.md), [internal/screen](/packages/internal-screen.md).
