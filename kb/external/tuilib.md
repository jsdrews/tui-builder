---
type: External Project
title: tuilib
description: The Go terminal-UI component library tui-builder's TUI layer is built from; it ships its own knowledge bundle.
resource: https://github.com/jsdrews/tuilib
tags:
- external
- go
- tui
- tuilib
- dependency
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tuilib-bundle
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/index.md
  title: tuilib knowledge bundle @ v0.50.0
x-okfgen-ownership: external
x-okfgen-version: v0.50.0
---

# tuilib

Not owned by this bundle. tuilib has its own bundle, shipped in its Go module;
this stub is the way in.[^tuilib-bundle] tui-builder's `go.mod` requires
`github.com/jsdrews/tuilib v0.50.0`, and every tuilib link in this bundle points
at that version's edition. The same edition is on disk at
`$(go list -m -f '{{.Dir}}' github.com/jsdrews/tuilib)/kb`.

Start at tuilib's [overview](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/overview.md), then its
[rules](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/index.md), [anti-patterns](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/anti-patterns/index.md)
and [packages](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/index.md). Its [changelog](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/docs/changelog.md)
records every consumer-visible change, which is what to read before bumping the
version here.

**How tui-builder uses it.** Only the TUI layer imports tuilib (the packages are
listed under "Imported by" below); the data layer must not, and CI enforces that
([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)).
[internal/build](/packages/internal-build.md) maps config components onto tuilib
components by filling their `Options` and calling `New`
([rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md)), and
[internal/screen](/packages/internal-screen.md) is one config-driven
[screen.Screen](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-screen.md). tui-builder inherits tuilib's
rules through those wrappers; when a wrapper needs to grow, read the tuilib rule
for the component first.

[^tuilib-bundle]: tuilib knowledge bundle @ v0.50.0

## Imported by

Packages that import it directly: [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/build](/packages/internal-build.md), [internal/screen](/packages/internal-screen.md).
