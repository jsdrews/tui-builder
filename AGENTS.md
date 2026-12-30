# Agent guidance for tui-builder

This file is the entry point for AI agents (Claude Code, Cursor, etc.)
working in this repository. It captures the architecture in
~10 minutes of reading and codifies the rules that keep the codebase
lean — tui-builder's core value is that it has very little code, and
most "I need feature X" requests should be answered with YAML, not Go.

Read [`README.md`](README.md) first for the user-facing surface; this
doc assumes you know what the project does. For the full schema
reference, see [`docs/reference/`](docs/reference/README.md). Use the
words in [`CONTEXT.md`](CONTEXT.md), the project's glossary, in code,
docs and plans: several everyday words have one fixed meaning here
(binding, cursor, input, parameter, argument).

## The mental model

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

### Hard rule: the data layer never imports the TUI

The packages above the dotted line —
`internal/datasource`, `internal/pipeline`, `internal/action`,
`internal/output`, `internal/config`, `internal/expr`, `cmd/wrangl` —
MUST NOT import
`internal/screen`, `internal/build`, or any `tuilib` package. This
is enforced in CI by `scripts/check-data-layer-boundary.sh`
(walks `go list -deps` for each data-layer package).

Why: data wrangling is the product, the TUI is one sink. The split
keeps `wrangl` cheap to build and link, keeps the data layer
testable without a TTY, and forces honest separation — if you ever
need a TUI helper from the data layer, the helper belongs in the
data layer, not the screen package. If you genuinely can't avoid
the dependency, surface it explicitly — change the architecture
deliberately, don't quietly grow the import graph.

## The universal contract: `datasource.Source`

Every data source — http, exec, file, websocket, merge — implements:

```go
// internal/datasource/source.go
type Source interface {
    Fetch(ctx context.Context) (any, error)
    Refresh() time.Duration
}

type StreamingSource interface {
    Source
    Subscribe(ctx context.Context) (<-chan Event, error)
}

type WindowedSource interface {
    Source
    FetchWindow(ctx context.Context, q WindowQuery) (WindowPage, error)
}
```

**`Fetch` returns the useful value.** `root:` slicing happens *inside*
each source's `Fetch`, not in the caller. This is load-bearing: it's
how `merge` composes children correctly. Don't move root handling out
of the source.

**Streaming sources** implement `Subscribe` *additionally*. The screen
detects the interface at `OnEnter`, opens the subscription, and pumps
events into the bound logview. Non-streaming sources fall back to the
poll-via-`tea.Tick` path.

**Windowed sources** implement `FetchWindow` *additionally* — a slice of
a remote set, with the filter and sort pushed into the request.
Implemented by `http` (into the query string) and `exec` (into the argv
via `${window.*}` tokens); the two share `WindowConfig`, and validation
rejects the fields that can't apply to the kind in use rather than
ignoring them.

The screen registers a tuilib `pkg/source` coordinator per bound table
(`internal/screen/window.go`) and drives it from the table's viewport and
query messages; the ordinary fetch wave skips these sources entirely,
because `SetRows` would collapse the window into the page it holds.
`Fetch` still works and returns the first page, so `wrangl` gets
something sensible.

`WindowQuery` / `WindowPage` deliberately mirror tuilib's
`pkg/source.Query` and `pkg/table`'s window setter *without importing
them* — the data layer never imports the TUI. `internal/screen` owns the
translation, which is the one place both halves are already in scope.

## Pipelines: named, addressable data over sources

Pipelines live alongside leaf sources in the unified `data.sources:`
map — every entry is a `*cfg.Source` whose `Type` field picks its
kind. Leaf kinds (http, exec, file, websocket, static, merge) fetch
externally; operator kinds (passthrough, filter, project, derive,
sort, union, compose, join, cache) transform an upstream named via
`from:` (or fan out over `sources:` / `parts:` / `lookups:`).

```yaml
data:
  sources:
    countries: { type: http, url: …, refresh: 5m }

    all_countries:           # passthrough — stable addressable name
      type: passthrough
      from: countries

    large_countries:         # filter — operators chain through from:
      type: filter
      from: countries
      where: "population > 100000000"

    with_age:                # derive — adds computed fields
      type: derive
      from: countries
      compute:
        is_huge: "population > 100000000"
```

Components bind to any entry by name via `source:` — leaf or
operator, the schema doesn't distinguish:

```yaml
tui:
  components:
    countries:
      type: table
      source: all_countries
```

The full operator catalog layers on top of leaves without changing
the binding contract — the component and `wrangl` both keep asking
for a name; the entry does whatever shaping it does internally.

When asked to add a new operator type, the shape is parallel to
adding a new source kind ("Adding a new pipeline operator" below).

## How a YAML field becomes pixels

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

## Rules

These are the conventions that keep the codebase lean. Following them
matters more than the specific implementations.

### 1. YAML is the API. Don't add Go for what YAML can express.

If a user request can be answered with a YAML pattern using existing
schema, document the pattern. Don't add a new schema field.

Example: "I want to drill from a list to a detail view" — that's
existing multi-screen + `on_key`. Don't add a `drilldown:` field.

If the user request *can't* be expressed in YAML, the smallest extension
is the right answer:

- New per-component-kind capability → new field on `cfg.Component`
- New leaf-source or operator field → new field on `cfg.Source`
- New layout primitive → new tag in `cfg.Node`'s tagged union

Each addition costs a schema field, a validator clause, a build-layer
mapping, and a docs entry — keep that overhead in mind when accepting
scope.

### 2. tui-builder code is a thin wrapper. Trust tuilib for behavior.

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

### 3a. The data-layer / TUI-layer boundary is enforced in CI. Don't break it.

`scripts/check-data-layer-boundary.sh` fails the build if anything in
`internal/config`, `internal/datasource`, `internal/pipeline`,
`internal/expr`, `internal/output`, or `cmd/wrangl` transitively
imports `internal/screen`, `internal/build`, or any `tuilib` package.

If you're tempted to import a TUI helper from the data layer:

- The right move is almost always to move the helper into the data
  layer (or into a small shared `internal/*` package the data layer
  can own).
- The wrong move is to disable the boundary check or add an
  exception. Don't.
- If the import genuinely belongs in both halves (truly shared, with
  no TUI ties), that's a sign you've found a new data-layer package
  that should exist. Create it cleanly; don't reach across.

### 3. The `Source` interface is the universal contract. Don't extend it lightly.

Adding a new source type means writing one Go file (~50 LOC) that
satisfies `Source` (and optionally `StreamingSource`). It does NOT
mean changing the screen, the bindings, or any other source. That's
the whole point of having one interface.

If you find yourself wanting to extend the `Source` interface itself —
stop. Most "I need richer source semantics" are actually:

- "I need a new field on the source's config" — add to `cfg.Source`
- "I need to compose sources" — that's `merge` (leaf) or `union` (operator)
- "I need transformations" — that's an operator pipeline (filter /
  project / derive / sort / cache), or wrap with `exec` if the
  transform belongs in a CLI

Two extensions have cleared that bar, both for a genuinely different
lifecycle rather than richer configuration:

- `StreamingSource` — push-based events instead of snapshots.
- `WindowedSource` — the set is bigger than anyone wants to hold, so
  "give me everything" isn't a question the source can answer. The
  request carries which rows, matching what, in what order, and the
  answer changes as the user scrolls and types.

Note what adding `exec` windowing did NOT touch: `internal/screen` and
`internal/build` needed zero changes, because they only ever knew
`ds.WindowedSource`. That's the interface doing its job — a third
windowed kind should cost one file in `internal/datasource` plus its
validator, and nothing else.

Don't add a third without a comparable structural reason.

### 3b. `${env.*}` resolution lives in the data layer, and each entry point calls it.

`Config.SubstituteEnv()` (internal/config/env.go) resolves every
`${env.*}` token in one walk. `cmd/wrangl` calls it right after Load;
`cmd/tui-builder` calls it after `app.prompts:` have been collected and
`os.Setenv`'d, which is why it can't simply live inside `Load` — that
would freeze prompt-backed vars to empty before the prompt ran.

It lives in `internal/config` rather than `internal/build` because
`cmd/wrangl` may not import the TUI layer. When it *did* only live in
`internal/build`, `wrangl` silently emitted configs with literal
`${env.HOST}` in their URLs while `tui-builder` resolved them — the same
config behaving differently depending on which binary opened it, with a
correct-looking load-time warning either way. That is the shape rule 3a
is warning about: a helper both halves need, stranded on the TUI side.

The load-time reference scan (the "unset and not declared" warning) and
the substituter share one walker, `walkTemplates`. Keep it that way. As
two walks they drifted, and the scanner warned about fields the
substituter never touched.

### 4. Selection substitution happens at push time, not fetch time.

`${selection.*}` tokens substitute when a screen is pushed — they
become baked-in static strings in the pushed screen's config. The
substitution machinery lives in `internal/build/template.go`. Action
argv is the exception: it substitutes at dispatch time (when the user
hits the action key), so the focused row's *current* selection wins.

When adding new fields that can carry templates, decide consciously
between push-time and dispatch-time. Most new fields want push-time.

### 5. Always strip ANSI when capturing selection.

`color_rules` wrap values with ANSI escapes for display. When that
value flows into `${selection.*}` it must be the logical value, not
the wrapped string. `screen.selectionFrom` calls `xansi.Strip` on
every captured cell / item. Preserve this on any new selection path.

### 6. Modals are state in `Model`, rendered via `ZStack` in `Layout()`.

The pattern for a new modal (in addition to the existing `confirm` /
`alert`):

- Field on `Model`: `xModal *xyz.Model`
- Add a branch in `Layout()` returning
  `ZStack(body, Center(W, H, Sized(m.xModal)))`
- Intercept its result message (e.g. `xyz.DismissedMsg`) at the top
  of `Update`
- Forward all other messages to the modal while it's up
- Add it to `IsCapturingKeys` so the app shell suppresses globals
  while it's open

### 7. Keep examples runnable without external setup where possible.

Examples are the primary documentation. An example that requires the
user to spin up a cluster / get an API token / install something is
costly. Default to examples that work out of the box (file sources,
synthesized exec output, public unauthenticated APIs like
jsonplaceholder or coingecko). Reserve external-setup examples (kube,
authenticated APIs) for things that can't be demoed otherwise.

### 8. Comment WHY, not WHAT.

Code in this repo has a high "comment density that explains the
non-obvious." Maintain that bar. Examples worth keeping:

- Why we strip ANSI before capturing selection (color leaks into URLs)
- Why each source applies its own root in Fetch (merge composition)
- Why `interactive: false` exists for actions (no alt-screen flicker
  for one-shot commands)
- Why merge returns (data, partial-error) on `on_error: skip` (silent
  failures hide unreachable clusters)

Don't write comments that restate the code. Do write comments that
explain why the obvious-looking alternative was wrong.

## Adding a new component type

A worked example: suppose you're adding a `tabs` component (multiple
sub-screens behind one tab strip). Steps in order:

1. **Schema.** Add to `cfg.Component`: kind-specific fields (`Tabs
   []TabEntry` or similar). Update the type whitelist in
   `Component.validate`.
2. **Build helper.** New `buildTabs` in `internal/build/component.go`
   following the pattern in rule 2. Add `KTabs` to the Kind enum,
   `Tabs *tab.Model` to the Component struct, the case in
   `NewComponent`, the case in `Rebuild`.
3. **Layout wrapper.** Add the case in `componentNode` in
   `internal/build/layout.go`.
4. **Screen fanout.** Add cases in `screen.focusableOf`,
   `componentCapturing`, `componentHelp`, `updateComponent`. These are
   the four places that mention every component Kind. (`focusableOf`
   feeds both `setFocused` and the click-to-focus matching, so the
   new kind gets keyboard focus and mouse focus from the one case.)
5. **Data binding (if applicable).** If the new component takes data,
   add a case in `build.ApplyData` and a matching apply function.
6. **Example.** `examples/<kind>.yaml` demonstrating the smallest
   compelling usage. Heavily commented.
7. **Docs.** Add to `docs/reference/components.md` (schema), README
   example table, and `internal/config/config.go` field comments.

Look at the inspector or logview commits as the template — they each
followed this checklist.

## Adding a new pipeline operator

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

## Adding a new data source type

A worked example: suppose you're adding an `sse` (Server-Sent Events)
source. Steps:

1. **Schema.** Add per-type fields to `cfg.Source` (probably `URL`,
   `Headers` — already there for http/websocket). Add the new
   `Type` value to `leafTypes` in `source.go`. Add a `case "sse":`
   to `Source.Validate` calling a new `validateSSE` method. Decide
   if it's `ds.Source` or `ds.StreamingSource`.
2. **Implementation.** New `internal/datasource/sse.go` with a
   `newSSE(s *cfg.Source) (ds.Source, error)` constructor. Implement
   `Source` (always) and `StreamingSource` (probably, for SSE).
   Apply `root:` inside `Fetch` per rule 3.
3. **Dispatch.** Add the case in `ds.BuildLeaf` in `source.go`.
4. **Example.** `examples/stream_sse.yaml` or wherever it fits.
5. **Docs.** README + `docs/reference/sources.md` source-kind section.

That's it — no screen / binding / build changes. The `Source`
interface is doing its job when adding a source touches just one new
file plus a one-line case.

## Testing

Patterns in `internal/datasource/source_test.go` and
`internal/screen/`:

- **Unit tests for sources** use direct `Build()` + `Fetch()` calls,
  no app shell. Use `httptest.Server` for http; `sh -c 'echo …'` for
  exec; in-memory or `t.TempDir()` for file. See `TestMergeFanout`,
  `TestMergeWithRootedChildren`.
- **End-to-end through the app shell** — spin up stub servers, build
  a `cfg.Config`, construct the screen, wrap in `app.New`, send
  `tea.WindowSizeMsg`, then drain the cmd queue with a bounded
  iteration counter, then assert on `m.View()`. See
  `multi_e2e_test.go`. The cmd-queue drain pattern handles
  `tea.BatchMsg` by unpacking it inline — copy that loop verbatim.
- **TTY-dependent runs** — anything that calls `tea.NewProgram(...).Run()`
  will fail in headless environments with "could not open a new TTY".
  Smoke-test by parsing-and-immediately-erroring; assert on the early
  output via `head -1`. See the per-example smoke loop in commit
  history.

- **Real-binary journeys** — `task verify:smoke` (`verify/smoke`) builds
  the three binaries and drives them in tmux the way a user does: keys in,
  screen text out, side effects checked on disk. CI runs it as the `smoke`
  job. One function per user-facing feature. The why and the gotchas for
  each live in `.cursor/skills/verify-tui-builder/features/`. Use
  `verify/vtb` directly for a one-off proof the script doesn't cover.
- **Formal model** — `task verify:formal` model-checks cursor-driven
  fetch ordering with TLA+ (`verify/cursor-fetch-order/`). CI runs it as
  the `formal` job. It passes when each config gives its *expected*
  result, and today that includes a known violation (#141). A change to
  the code it covers updates the model and its sync commit in the same
  change. Its README says how.

When adding a feature, always pick the lowest-fidelity test that
catches regressions: unit-test the source / build helper / template
substitution before reaching for an end-to-end harness.

## Anti-patterns we've already encountered

These are real foot-guns we've hit. Don't repeat them.

- **Wrapping ANSI-escaped values into URLs.** Fixed via `xansi.Strip`
  at selection capture. Any new selection-flow code path must do the
  same.
- **Calling `SetLoading(true)` on every poll refresh.** Causes
  flicker. The first fetch is allowed; subsequent fetches swap data
  in place without touching loading state. The `entry.loaded` flag in
  `screen.Model` gates this.
- **Silent partial failures in `merge`.** Fixed by returning
  `(data, error)` simultaneously on `on_error: skip` so the user sees
  both halves. Any new composer-style source should follow this
  pattern.
- **Tying source root slicing to the caller.** Previously screen.go
  did `Get(msg.data, entry.root)` after fetch — broke merge because
  children's roots never applied. Fixed by moving root into `Fetch`.
  Don't move it back out.
- **Hand-rolling subprocess capture.** `dispatch()` used to run
  non-interactive actions via `cmd.Run()` into two `bytes.Buffer`s. That
  predates tuilib v0.19.0, which added `runner.Capture` — and the
  hand-rolled version had a latent hang: with a non-`*os.File` writer,
  `os/exec` spawns a copy goroutine that `Wait()` blocks on, so any
  descendant outliving the process wedges the action forever. Use
  `runner.CaptureWith`. It uses real `os.Pipe`s, bounds memory, preserves
  per-line stdout/stderr order, sets a process group, and gives the
  console's kill picker a handle.
- **Eating every `${...}` during substitution.** An exec argv routinely
  contains shell syntax that only looks like a token —
  `sh -c "… | ${PAGER:-less} -R"` is a POSIX default-value expansion the
  shell must receive intact. `internal/action` substitutes only
  `${inputs.*}`, `${env.*}`, `${body.*}` and leaves everything else
  verbatim. Eating `${PAGER:-less}` yields `| -R`, which fails nowhere
  near the cause.
- **Blocking modals for things the user should be able to re-read.** The
  statusbar's centre slot wipes on the next keypress, which is why error
  modals existed. tuilib v0.19.0's `pkg/output` is the real fix: a ring
  buffer, a screen, and a persistent unread badge that does NOT wipe.
  Route failures to `app.ErrorDetail`, not a modal.
- **Stdout tee to the terminal for action errors.** Old behavior wrote
  subprocess stderr to both the alt-screen AND a buffer. Caused
  garbled output behind the alert modal. Fixed by capturing stderr
  only to the buffer; alert shows it cleanly.
- **Backgrounding subprocesses via task on macOS.** `nohup` + `disown`
  + closed stdin isn't enough; task's shell cleanup reaps the child.
  Solution: foreground tasks per terminal. Don't try to revive the
  background pattern without a different mechanism (e.g., `setsid`
  via util-linux, or a tiny daemonize helper binary).

## Known limitations

- **Streams leak on screen pop.** When a screen with a streaming
  source is popped, the source's goroutine keeps running. v1 accepts
  this; sessions are short and OS reaps subprocesses on exit. A
  cleaner fix would require a "screen popped" hook in tuilib's stack
  (not present today).
- **List streaming.** Logview and table now support streaming. Lists
  don't yet — would need the same JSON-frame-to-row projection used
  by table streaming (just one column instead of N). Add when a
  use-case demands it.
- **Tree streaming + tree data binding.** Tree is currently
  static-only. Adding dynamic tree data is possible but the
  natural shape isn't obvious (do you re-key by path? Replace
  subtree wholesale?). Wait for a use case.
- **Inspector list/table streaming.** Same as above.

When extending into these areas, design the protocol first; write the
example second; implement third. Don't ship a half-shape.

## Don't

- **Don't run `git add`, `git commit`, or `git push`** without explicit
  user instruction. The user owns the staging set, commit boundaries,
  and push timing. Read-only git inspection (`git status`, `git diff`,
  `git log`) is fine anytime.
- **Don't refactor surrounding code while implementing a feature.**
  Bug fix → fix the bug. New feature → add the feature. Cleanup is
  its own task with its own approval.
- **Don't add error handling for situations that can't happen.**
  Internal calls are trusted; validation happens at config-load time.
  Don't sprinkle defensive checks on internal call sites — they
  obscure the real edges of the system.
- **Don't write documentation files unless asked.** Update existing
  docs when you change behavior; don't introduce new ones
  speculatively. `README.md`, `docs/reference/`, and this file are
  the canonical docs — keep them current, don't proliferate. Every
  config field needs a row in `docs/reference/`;
  `TestReferenceDocumentsEveryField` fails otherwise. The docs site
  (`zensical.toml`, `docs/`) is built with `task docs:build`; update the
  `docs/guide/` page too when a concept changes, and add new examples
  to `docs/examples.md`.

## The knowledge bundle (`kb/`)

`kb/` is an [OKF](https://github.com/open-knowledge-format/open-knowledge-format)
bundle generated from this file, `CONTEXT.md`, `docs/`, `examples/`, the
verification skills and the Go doc comments, plus the authored framing in
`scripts/kb/concepts.yaml`. Never edit `kb/` by hand: fix the source and
run `task kb:generate`. CI (`task kb:ci`) fails when `kb/` is stale, when a
link breaks, or when a link into tuilib's bundle names a concept the
`go.mod` version of tuilib doesn't have. So a tuilib bump can mean a
`concepts.yaml` fix.

Source links are pinned to the tag in `x-tui-builder-version`. Before
pushing a release tag, run `task kb:generate -- --ref <tag>` and commit the
result, so the tagged tree's bundle links to itself. Prose in
`concepts.yaml` must be checkable against what it cites.

## When in doubt

- Read the closest example. Examples are heavily commented and meant
  as adapt-this material.
- Read [`docs/reference/`](docs/reference/README.md) for the full schema.
- Read the file-level package doc comments in `internal/datasource/`,
  `internal/build/`, `internal/screen/` — each opens with a paragraph
  on what the package owns and why.
- Look at tuilib's knowledge bundle for the upstream's rules and
  anti-patterns. It ships in the module, matching the version we build
  against: `$(go list -m -f '{{.Dir}}' github.com/jsdrews/tuilib)/kb/index.md`.
  tui-builder inherits them implicitly via the build helpers, but
  understanding the source-level conventions helps when our wrappers
  need to grow.
