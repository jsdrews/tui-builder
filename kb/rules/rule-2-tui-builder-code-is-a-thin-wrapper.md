---
type: Architecture Rule
title: 'Rule 2: tui-builder code is a thin wrapper. Trust tuilib for behavior'
description: tui-builder code is a thin wrapper.
tags:
- rule
- architecture
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Rule 2: tui-builder code is a thin wrapper. Trust tuilib for behavior

If something can be done by setting a field on tuilib's `Options`,
that's the implementation. Don't reimplement filtering, sorting,
scrolling, theming, focus, layout, or anything else tuilib already
does.

The pattern, every time:

```go
func buildXyz(c *cfg.Component, th theme.Theme) xyz.Model {
    opts := th.Xyz()                  // start from theme builder
    opts.Title = c.Title              // map config to options
    opts.SomeField = c.SomeField
    if c.Colors != nil {              // apply per-component overrides
        // …pure pass-through to opts fields…
    }
    m := xyz.New(opts)
    if c.InitialSomething != "" {     // post-construction state
        m.SetSomething(c.InitialSomething)
    }
    return m
}
```

Mirror this shape for any new component or new field. State-preserving
rebuild on `SetTheme` lives in `Component.Rebuild`; mirror the same
field flow there using tuilib's accessor methods to preserve cursor /
value / sort / filter state across the rebuild.

From [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Rules.
