---
type: Go Package
title: internal/screen
description: Package screen wraps a built layout tree as a tuilib screen.Screen.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/screen
tags:
- go-package
- tui-builder
- tui-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-screen-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/screen
  title: github.com/jsdrews/tui-builder/internal/screen source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/screen
---

# internal/screen

Package `github.com/jsdrews/tui-builder/internal/screen`.

TUI layer. One config-driven implementation of tuilib's [screen.Screen](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-screen.md); it holds focus, the source registry, modals ([rule 6](/rules/rule-6-modals-are-state-in-model-rendered-via.md)) and the windowed-source coordinators.

## Package documentation

Package screen wraps a built layout tree as a tuilib screen.Screen.
One component holds keyboard focus at a time: tab / shift+tab cycle through the
components in walk order. Only the focused component receives KeyMsgs; non-key
messages fan out so spinner ticks reach every pane. IsCapturingKeys reflects
only the focused component, so the surrounding app shell's q/ctrl+c suppression
is scoped to "the thing the user is interacting with" rather than "anything in
the layout."

## Dependencies

It imports [internal/action](/packages/internal-action.md), [internal/build](/packages/internal-build.md), [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/expr](/packages/internal-expr.md), [internal/pipeline](/packages/internal-pipeline.md). From [tuilib](/external/tuilib.md) v0.50.0 it imports [pkg/action](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-action.md), [pkg/activity](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-activity.md), [pkg/app](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-app.md), [pkg/confirm](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-confirm.md), [pkg/eventlog](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-eventlog.md), [pkg/focus](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-focus.md), [pkg/form](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-form.md), [pkg/geom](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-geom.md), [pkg/help](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-help.md), [pkg/inspector](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-inspector.md), [pkg/layout](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-layout.md), [pkg/list](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-list.md), [pkg/menu](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-menu.md), [pkg/mouse](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-mouse.md), [pkg/poll](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-poll.md), [pkg/query](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-query.md), [pkg/remote](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-remote.md), [pkg/resume](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-resume.md), [pkg/runner](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-runner.md), [pkg/screen](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-screen.md), [pkg/source](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-source.md), [pkg/tab](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-tab.md), [pkg/table](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-table.md), [pkg/theme](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-theme.md), [pkg/tree](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-tree.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md).

## Guidance

- Architecture Rule: [Rule 3: The `Source` interface is the universal contract. Don't extend it lightly](/rules/rule-3-the-source-interface-is-the-universal-contract.md)
- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)

## Exported API

```go
func Build(s *cfg.Screen, components map[string]*cfg.Component, ...) (tscreen.Screen, error)
func BuildMulti(screenName string, multi *Multi, sel build.Selection, params map[string]string, ...) (tscreen.Screen, error)
type Model struct{ ... }
    func New(s *cfg.Screen, components map[string]*cfg.Component, ...) (*Model, error)
    func NewMulti(screenName string, multi *Multi, sel build.Selection, params map[string]string, ...) (*Model, error)
type Multi struct{ ... }
type Tabbed struct{ ... }
```

Source: [internal/screen](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/screen) at v0.10.0.
