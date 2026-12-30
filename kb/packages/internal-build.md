---
type: Go Package
title: internal/build
description: Package build constructs live tuilib components and a layout.Node tree from the YAML config.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/build
tags:
- go-package
- tui-builder
- tui-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-build-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/build
  title: github.com/jsdrews/tui-builder/internal/build source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/build
---

# internal/build

Package `github.com/jsdrews/tui-builder/internal/build`.

TUI layer. It maps config components onto tuilib components following [rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md), and owns selection templating ([rule 4](/rules/rule-4-selection-substitution-happens-at-push-time-not.md)).

## Package documentation

Package build constructs live tuilib components and a layout.Node tree from
the YAML config. The output is owned by the screen, which holds the component
pointers for state preservation across theme swaps.

## Dependencies

It imports [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/expr](/packages/internal-expr.md). From [tuilib](/external/tuilib.md) v0.50.0 it imports [pkg/activity](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-activity.md), [pkg/ansi](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-ansi.md), [pkg/eventlog](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-eventlog.md), [pkg/form](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-form.md), [pkg/geom](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-geom.md), [pkg/glyph](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-glyph.md), [pkg/input](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-input.md), [pkg/inspector](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-inspector.md), [pkg/layout](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-layout.md), [pkg/list](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-list.md), [pkg/logview](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-logview.md), [pkg/menu](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-menu.md), [pkg/metrics](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-metrics.md), [pkg/remote](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-remote.md), [pkg/surface](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-surface.md), [pkg/table](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-table.md), [pkg/textview](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-textview.md), [pkg/theme](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-theme.md), [pkg/tree](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-tree.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Architecture Rule: [Rule 3: The `Source` interface is the universal contract. Don't extend it lightly](/rules/rule-3-the-source-interface-is-the-universal-contract.md)
- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)
- Architecture Rule: [Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)
- Architecture Rule: [Rule 4: Selection substitution happens at push time, not fetch time](/rules/rule-4-selection-substitution-happens-at-push-time-not.md)

## Exported API

```go
func ActionGroupOrder() []string
func AnchoredKey(cursor, key string) string
func ApplyData(c *Component, data any, th theme.Theme)
func ApplyDistinct(c *Component, col int, data any)
func ApplyRead(c *Component, rd activity.Read, data any, err error, th theme.Theme) bool
func ApplyStreamLine(c *Component, line string, th theme.Theme)
func BeginRead(c *Component) activity.Read
func ChromeSurface(base surface.Surface, a *cfg.App) surface.Surface
func CursorKey(c *Component) string
func Dispatch(c *Component, keys []string, label string, mode activity.Mode, settle int) (activity.Op, tea.Cmd)
func Done(c *Component, op activity.Op, err error) activity.Outcome
func EventlogItems(c *Component, items []any, th theme.Theme) []eventlog.Item
func FieldValidator(p cfg.Parameter) func(any) error
func FormField(key, label string, p cfg.Parameter, initial string) form.Field
func FormOptions(th theme.Theme) form.Options
func Glyphs(a *cfg.App) glyph.Set
func HasActivity(c *Component) bool
func InputValue(c *Component) string
func ItemInspector(title string, data any, th theme.Theme) inspector.Model
func KeyedTableRows(c *Component, items []any, th theme.Theme) ([]table.KeyedRow, map[string]Selection)
func MarkedCount(c *Component) int
func MaskChar() rune
func MenuItemFor(c *Component, msg tea.Msg) (cfg.MenuItem, bool)
func NewRemoteEventlog(c *Component, th theme.Theme, shape remote.Shape[eventlog.Item])
func NewRemoteTable(c *Component, th theme.Theme, shape remote.Shape[table.KeyedRow])
func SetAppChrome(a *cfg.App)
func SetReadsFailing(c *Component, failing bool)
func SplitAnchoredKey(k string) (cursor, key string)
func Substitute(s string, sel Selection) string
func SubstituteAll(argv []string, sel Selection, inputs map[string]string) []string
func SubstituteCursor(s string, cursor Selection) string
func SubstituteInputValues(s string, values map[string]string) string
func SubstituteScreen(s *cfg.Screen, components map[string]*cfg.Component, ...) (*cfg.Screen, map[string]*cfg.Component, map[string]*cfg.Source, error)
func Surfaces(a *cfg.App, start string) []surface.Surface
func TableRows(c *Component, items []any, th theme.Theme) []table.Row
type Component struct{ ... }
    func NewComponent(c *cfg.Component, th theme.Theme) (*Component, error)
type Kind int
    const KList Kind = iota ...
type Selection struct{ ... }
    func ItemSelection(key string, data any) Selection
    func MarkedSelections(c *Component) []Selection
    func RawSelection(c *Component, sel Selection) Selection
type Tree struct{ ... }
    func Build(root *cfg.Node, defs map[string]*cfg.Component, th theme.Theme) (*Tree, error)
```

Source: [internal/build](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/build) at v0.10.0.
