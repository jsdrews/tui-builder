---
type: Go Command
title: cmd/example-launcher
description: Command example-launcher opens a TUI that lists every YAML config in examples/ and lets the user pick one to run.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/example-launcher
tags:
- go-command
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cmd-example-launcher-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/example-launcher
  title: github.com/jsdrews/tui-builder/cmd/example-launcher source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/cmd/example-launcher
---

# cmd/example-launcher

Command `github.com/jsdrews/tui-builder/cmd/example-launcher`.

## Package documentation

Command example-launcher opens a TUI that lists every YAML config in examples/
and lets the user pick one to run. The picked config's screen is pushed onto the
same app stack — esc returns to the launcher; q quits at the root.

By default it looks for examples in ./examples then ../examples (so it runs
cleanly from the project root or from cmd/example-launcher). Override with -dir
to point at any directory of *.yaml files.

## Dependencies

It imports [internal/build](/packages/internal-build.md), [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/screen](/packages/internal-screen.md). From [tuilib](/external/tuilib.md) v0.50.0 it imports [pkg/app](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-app.md), [pkg/layout](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-layout.md), [pkg/list](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-list.md), [pkg/palette](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-palette.md), [pkg/screen](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-screen.md), [pkg/theme](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md).

Source: [cmd/example-launcher](https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/example-launcher) at v0.10.0.
