---
type: Project
title: tui-builder
description: A YAML config describes a data layer (sources producing JSON) and a terminal UI over it; wrangl runs the data layer alone.
resource: https://github.com/jsdrews/tui-builder
tags:
- tui-builder
- overview
- architecture
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# tui-builder

tui-builder is a Go project with three binaries: `tui-builder`, which renders a
YAML config as a terminal UI ([cmd/tui-builder](/packages/cmd-tui-builder.md)),
`wrangl`, which runs only the config's data layer and prints JSON
([cmd/wrangl](/packages/cmd-wrangl.md)), and `example-launcher`
([cmd/example-launcher](/packages/cmd-example-launcher.md)). Its core
value is that it has very little code: most feature requests should be answered
with YAML ([rule 1](/rules/rule-1-yaml-is-the-api-don-t-add.md)).

The config has four blocks ([config overview](/config/overview.md)):
`data:` holds [sources](/glossary/source.md) (leaf
[kinds](/source-kinds/index.md) and
[operators](/operators/index.md)) and presets; `tui:` holds
[components](/components/index.md), screens and layout; `actions:`
holds the [write side](/actions/index.md); `app:` holds the shell settings.
Every source satisfies one Go interface, the
[Source contract](/contracts/source-interface.md), and the data layer
must never import the TUI ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)).

The TUI side is a thin wrapper over [tuilib](/external/tuilib.md)
([rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md)), which has its own
bundle.
The words in this bundle follow the [glossary](/glossary/index.md).
For the user-facing tour, read the [README](/docs/repo-readme.md) and
the [quickstart](/docs/quickstart.md).

## The mental model

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § The mental model @ v0.10.0._[^tui-builder-agents-md]

tui-builder has two halves, split by what they do with the same config:

```
                          ┌──────────────────────────────────── data layer ────────────────────────────────────┐
   YAML config  ──►  internal/config  ──►  internal/datasource  ──►  internal/pipeline  ──┬──►  internal/output  ──►  stdout (cmd/wrangl)
                    (structs + valid.)    (Source impls)            (operator catalog)    │       (JSON / NDJSON / raw)
                                                                          │               │
                                                              internal/expr             ▼
                                                          (expression language)         │
                                                                                        │
                                                                                        ▼
                                                                              ┌───── TUI layer ──────────────────────────────┐
                                                                              internal/build  ──►  internal/screen  ──►  tuilib pkg/app
                                                                              (cfg → live comps)    (screen.Screen)
```

**Data layer** (the heart of the product):

- **`internal/config`** owns the schema. The headline type is
  `cfg.Source` — one bag-of-fields struct with a `Type` string
  discriminator. Both leaf kinds (http / exec / file / websocket /
  static / merge) and operator kinds (passthrough / filter / project
  / derive / sort / union / compose / join / cache) populate the
  same struct; each kind reads only the fields it cares about.
  `DataBlock.Sources map[string]*Source` is the unified data map.
  yaml.v3 drives Unmarshal directly into `Source`; `Source.Validate`
  switches on `Type` to delegate to per-kind validators
  (`validateHTTP`, `validateFilter`, etc.).
  `Config.Validate` walks the source graph for cycle detection +
  join-lookup constraints.
- **`internal/datasource`** owns the `ds.Source` runtime interface
  and the concrete leaf builders (http, exec, file, websocket,
  static, merge). Each `newXxx(s *cfg.Source) (ds.Source, error)`
  reads only the fields its kind uses. Self-contained; no awareness
  of components, screens, or rendering.
- **`internal/pipeline`** is the named, addressable composition layer
  over sources. Operator catalog (all shipped): passthrough (`from:`),
  `filter`, `project`, `derive`, `sort`, `union`, `compose`, `join`,
  `cache`. Every operator satisfies the same `ds.Source` interface,
  so neither the TUI binding nor `wrangl` special-cases them.
  Operators also have their own typed `parameters:` blocks (visible
  in operator expressions as `params.X`); wrangl `--param` routes to
  operator params when declared, otherwise falls through to the
  underlying leaf's params.
- **`internal/expr`** is the embedded expression language adapter —
  wraps `expr-lang/expr` behind a `Compile` / `Eval` / `EvalBool`
  (+ `EvalWithParams` / `EvalBoolWithParams`) surface. Operators use
  it for `where:`, `keep:`, `compute:`, `by:`, and join `on:`. A
  small set of built-ins (`now`, `parseTime`, `lower`, `upper`)
  layers on top of the library's natives.
- **`internal/action`** is the **write** side, and the newest package.
  Turns a `cfg.Action` + input values into something concrete
  (`Resolve` → argv or HTTP request) and normalises the outcome into one
  `Result` (exit status vs HTTP status, `success:` / `message:` /
  `error_message:`). It deliberately does NOT run exec actions: the TUI
  runs those through tuilib's `runner.CaptureWith` so output streams into
  the console, and that lives on the far side of the boundary. Actions
  are a peer of `data.sources:`, never an entry in it — sources get
  re-polled on a timer and on `r`, and "re-fetch" must never come to mean
  "delete the pod again."
- **`internal/output`** is the JSON / NDJSON stdout sink used by
  `wrangl`. One-shot sources emit one JSON value; streams emit
  NDJSON. `--raw` mode skips JSON encoding for plain-text values.

**TUI layer** (one of two consumers of the data layer):

- **`internal/build`** maps `cfg.Component` → live tuilib components
  (`pkg/list.Model`, `pkg/table.Model`, …) by populating the right
  `Options` struct and calling `New(opts)`. Also owns layout-tree
  construction, data binding (`ApplyData`), template substitution
  (`${selection.*}` / `${env.*}`), and color-rule evaluation.
- **`internal/screen`** is one config-driven `screen.Screen` impl.
  Holds focus state, the pipeline registry, modal state (confirm /
  alert), action dispatch, and the streaming-event pump. Multi-screen
  is implemented as the same `Model` type pushed/popped from tuilib's
  `screen.Stack`.

The TUI CLI (`cmd/tui-builder`) and the data CLI (`cmd/wrangl`) are
both ~100 lines each: load YAML, build sources + pipelines, hand off
to the screen or the output package respectively. The launcher
(`cmd/example-launcher`) is a list-of-yamls + a `screen.Push` per
selection.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
