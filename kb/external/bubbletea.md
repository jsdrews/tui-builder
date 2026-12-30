---
type: External Project
title: Bubble Tea
description: Charm's Go framework for terminal applications based on The Elm Architecture; tuilib's foundation.
resource: https://github.com/charmbracelet/bubbletea
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v1.3.10
---

# Bubble Tea

Not owned by this bundle. Upstream: [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea)
([API reference](https://pkg.go.dev/github.com/charmbracelet/bubbletea@v1.3.10)).
tui-builder pins v1.3.10. A Bubble Tea program is a model with `Init`,
`Update(msg)` and `View`; work that takes time runs in a `tea.Cmd` whose result
arrives later as a message.

**How tui-builder uses it.** Through [tuilib](/external/tuilib.md), whose app shell is
the `tea.Model` handed to `tea.NewProgram`; the TUI-layer packages also handle
`tea.Msg` values directly. The data layer must not depend on it, so `wrangl` builds
without Bubble Tea ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)).

## Imported by

Packages that import it directly: [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/build](/packages/internal-build.md), [internal/screen](/packages/internal-screen.md).
