---
type: Playbook
title: Add a new pipeline operator
description: Schema on cfg.Source, an operator file in internal/pipeline, a Build case, expressions, fake-source tests and docs; wrangl needs nothing.
tags:
- playbook
- operator
- contributing
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Add a new pipeline operator

See [pipelines and operators](/operators/overview.md) and the
[Source contract](/contracts/source-interface.md).

## Steps

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Adding a new pipeline operator @ v0.10.0._[^tui-builder-agents-md]

The pipeline operator catalog is mature (passthrough, filter,
project, derive, sort, union, compose, join, cache). New operators
plug in by following the same shape:

1. **Schema.** Add the operator's fields directly to `cfg.Source`
   (or reuse existing ones — `From` is shared by every single-input
   operator). Add the new `Type` value to `operatorTypes` in
   `source.go`. Add a `case "newkind":` to `Source.Validate` calling
   a new `validateNewKind` method. Add a branch to
   `Source.Upstreams` so cycle detection + Build resolution walk
   the right edges (single-input: one element via `From`;
   multi-input: union over the relevant fields).
2. **Implementation.** Add an operator file in `internal/pipeline/`
   (e.g. `filter.go`, `compose.go`). The `Pipeline` wrapper
   delegates Fetch / Subscribe to its `upstream ds.Source` with
   optional `transformSnapshot` / `transformEvent` hooks; snapshot-
   only operators (sort, compose, cache, join) set
   `disableStreaming: true` so Subscribe returns ErrNotStreaming.
   Operators that need custom execution semantics (compose, join)
   define a private `<op>Source` implementing `ds.Source` and wrap
   it as the Pipeline's upstream. Each `newXxx` takes `*cfg.Source`
   and reads only the fields its kind populates.
3. **Wire it into Build.** Add a `case "newkind":` to the operator
   switch in `pipeline.Build`; if your operator needs raw
   `*cfg.Source` defs (like join, for per-row cloning), they're
   already threaded in via the `sources` arg.
4. **Expressions.** Use `internal/expr.EvalWithParams` /
   `EvalBoolWithParams` so the operator's bound `parameters:`
   surface as `params.X` alongside item fields. Compile once at
   newXxx; pass the compiled program + params closure into the
   per-item evaluation.
5. **Tests.** Unit tests using the in-package `fakeSource` /
   `fakeStreamer` patterns from `pipeline_test.go`. Don't pull in
   real http/exec/file for operator tests — they're transformations,
   so feed them fake data. Use `cfg.NewEntry(&cfg.Source{Type:
   "newkind", From: "src", ...})` for fixtures.
6. **Docs.** New operator section in `docs/reference/pipelines.md`, plus an
   example pipeline in `examples/filter_demo.yaml` (the canonical
   "operator showroom").
7. **wrangl.** Nothing to do — `wrangl <name>` already works
   uniformly across every operator, because they all satisfy
   `ds.Source`. `--list` shows the operator kind via `s.Type`
   directly.

Look at `internal/pipeline/filter.go` and `internal/pipeline/cache.go`
as templates — they cover the transform-hook and custom-source
patterns respectively.

The architectural promise to keep: operators NEVER reach into the
TUI. They're pure data layer. If an operator depends on a screen
construct, the design is wrong.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
