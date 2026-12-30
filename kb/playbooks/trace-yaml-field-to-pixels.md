---
type: Playbook
title: Trace a YAML field to the screen
description: The ten steps from config.Load to tuilib rendering, and how to debug a value that isn't appearing.
tags:
- playbook
- debugging
- architecture
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Trace a YAML field to the screen

When something isn't appearing, walk this chain from both ends. Usually it's a
[dot-path](/templating/dot-paths.md) mismatch, a binding mismatch, or a token
that didn't resolve. `wrangl <config> <source>` shows exactly what the data layer
produces, without the TUI ([wrangl](/docs/cli/wrangl.md)).

## The trace

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § How a YAML field becomes pixels @ v0.10.0._[^tui-builder-agents-md]

Trace the trip for `value: name.common` on a table column bound to an
HTTP source:

1. **Parse.** `config.Load(path)` reads the file. yaml.v3 unmarshals
   into the `Config` struct. Every entry under `data.sources:`
   decodes into a `*cfg.Source` with its `Type` field set.
2. **Desugar.** `ExpandSourcesPipe` rewrites any `pipe:` chain into
   standalone entries linked by `from:`.
3. **Validate.** `Config.Validate()` calls `Source.Validate(path)`
   on each entry (switches on `Type` to per-kind helpers), then
   walks the graph for cycle detection + join-lookup constraints +
   component bindings.
4. **Build.** `pipeline.Build(prebuilt, sources, params)` walks the
   graph topologically. Leaves dispatch to `ds.BuildLeaf` which
   switches on `Type` and calls `newHTTP` / `newExec` / etc. with
   the source. Operators dispatch to `newFilter` / `newSort` / etc.
   with their upstream pre-resolved.
5. **Build components.** `build.Build(layout, components, theme)`
   walks the layout tree, constructs each component leaf via the
   matching `buildList` / `buildTable` / etc. function.
6. **Bind.** `screen.Model.build_()` wires components-by-source-name
   into a registry (`m.sources[name]`).
7. **Screen enter.** The tuilib `OnEnter` hook fires `startFetch(name)`
   per source (cursor-driven sources skip — they wait for their driver's
   first RowFocusedMsg).
8. **Fetch.** `http.Fetch` GETs the URL, parses JSON, applies the
   source's own `root:` slicing, returns the resulting value.
9. **Apply.** `build.ApplyData(component, data, theme)` dispatches by
   `Component.Kind`. For tables: walk `items := ds.Iter(data)`, then
   for each row + column, call `applyColorRules(ds.FirstString(item,
   col.Value), col.ColorRules, theme)` and hand the assembled `[]Row`
   to `table.SetRows`.
10. **Render.** tuilib's `pkg/table` does the actual rendering on
    next View().

When something is "not appearing," walk this chain from both ends.
Usually it's a path mismatch (step 8 plucks `""`), a binding mismatch
(component's `source:` doesn't match a defined data source), or a
templating mismatch (the substituted URL didn't resolve).

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
