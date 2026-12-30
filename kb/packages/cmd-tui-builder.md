---
type: Go Command
title: cmd/tui-builder
description: Command tui-builder renders a TUI declared in a YAML config file.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/tui-builder
tags:
- go-command
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cmd-tui-builder-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/tui-builder
  title: github.com/jsdrews/tui-builder/cmd/tui-builder source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/cmd/tui-builder
---

# cmd/tui-builder

Command `github.com/jsdrews/tui-builder/cmd/tui-builder`.

The TUI binary. Its subcommands and startup sequence are in [tui-builder CLI](/docs/cli/tui-builder.md).

## Package documentation

Command tui-builder renders a TUI declared in a YAML config file.

    tui-builder <config.yaml>

It also has subcommands (see cli.go); a subcommand's name wins over a config
file of the same name.

The config schema is described in internal/config. See examples/ for sample
configurations, or run `example-launcher` for a TUI that lists every example and
lets you pick one.

## Dependencies

It imports [internal/build](/packages/internal-build.md), [internal/columns](/packages/internal-columns.md), [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/gen](/packages/internal-gen.md), [internal/scaffold](/packages/internal-scaffold.md), [internal/screen](/packages/internal-screen.md), [internal/version](/packages/internal-version.md). From [tuilib](/external/tuilib.md) v0.50.0 it imports [pkg/action](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-action.md), [pkg/app](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-app.md), [pkg/config](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-config.md), [pkg/form](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-form.md), [pkg/geom](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-geom.md), [pkg/mouse](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-mouse.md), [pkg/output](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-output.md), [pkg/palette](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-palette.md), [pkg/screen](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-screen.md), [pkg/surface](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-surface.md), [pkg/theme](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-theme.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/textinput`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/muesli/termenv`](/external/termenv.md), [`github.com/spf13/cobra`](/external/cobra.md).

## Guidance

- Architecture Rule: [Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)

Source: [cmd/tui-builder](https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/tui-builder) at v0.10.0.
