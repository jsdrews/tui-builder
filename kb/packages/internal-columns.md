---
type: Go Package
title: internal/columns
description: Package columns ranks and styles the columns tui-builder writes for you.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/columns
tags:
- go-package
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-columns-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/columns
  title: github.com/jsdrews/tui-builder/internal/columns source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/columns
---

# internal/columns

Package `github.com/jsdrews/tui-builder/internal/columns`.

## Package documentation

Package columns ranks and styles the columns tui-builder writes for you.
The evidence differs by caller (a JSON sample for `add exec`, a schema for the
OpenAPI generator), so callers classify each column; this package holds the
vocabularies, the ranking and the style.

## Dependencies

Imported by [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/gen](/packages/internal-gen.md), [internal/scaffold](/packages/internal-scaffold.md).

## Exported API

```go
const DefaultMax = 8
func IdentityNames() []string
func IsBookkeepingName(name string) bool
func IsCheckName(name string) bool
func IsCoordinateName(name string) bool
func IsFailureCount(name string) bool
func IsIDName(name string) bool
func IsLinkName(name string) bool
func IsLongName(name string) bool
func IsStatusName(name string) bool
func IsTimeName(name string) bool
func SortByRank(cols []Column)
type Column struct{ ... }
    func Pick(cols []Column, max int) (kept, rest []Column)
type Rank int
    const Identity Rank = iota ...
type Rule struct{ ... }
    func StatusRules(values []string) []Rule
type Style struct{ ... }
    func Styles(kept []Column) []Style
```

Source: [internal/columns](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/columns) at v0.10.0.
