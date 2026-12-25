# Idea: building pipelines from the sources a config has

**An idea, not a plan.** Written down so it isn't lost; nothing here is
decided, and the shape of it is the first open question.

## The idea

> It would be nice to have a tui-builder build pipeline where we take
> defined sources and build pipelines with them.

A config gets its sources from `init`, `gen`, `add exec` and `add http`.
Turning those into pipelines (filter, join, union, and the rest) is still
done by hand in YAML, from the [pipelines reference](../docs/reference/pipelines.md).
The idea is a tool that does for pipelines what `add` does for sources.

## What's already there to build on

- **The operators:** `passthrough`, `filter`, `project`, `derive`, `sort`,
  `union`, `compose`, `join`, `cache`, and `pipe:` stages on a source.
  [`pipeline-operators.md`](pipeline-operators.md) has the ones not yet
  built.
- **`wrangl`** runs any source or pipeline without the TUI, and can
  preview each step's output.
- **`--into`** (`scaffold.SpliceInto`) adds entries to a config without
  rewriting what's there.
- **Sampling:** `add exec` and `add http` already read real rows and
  rank their fields, which is what a builder needs to offer fields to
  filter, project or join on.

## Ways it could go

1. **A command, like `add`:** `tui-builder add pipeline --into app.yaml
   --from issues --filter 'state == "open"' --join users:author=login`.
   Scriptable, but one long line per pipeline.
2. **An interactive builder:** a TUI that lists the config's sources,
   lets you add stages (pick a source, a join key from its sampled
   fields, a filter), shows each stage's rows live through wrangl's
   data layer, and writes the result with `--into`. It would be built in
   tui-builder itself.
3. **A config-level build step:** "build" in the CI sense. Sources get
   fetched and transformed ahead of time into a file the TUI reads
   (`file:` sources), for data too slow or too big to fetch live.

## Open questions

- Which of these (or another) is the useful one?
- Is the output a pipeline in the same config, or a new config?
- Does a builder need operators that don't exist yet
  ([`pipeline-operators.md`](pipeline-operators.md)), or are today's
  enough to start with?
