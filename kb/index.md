---
okf_version: '0.3'
title: tui-builder knowledge bundle
description: Architecture, vocabulary, rules, config schema, packages and examples for tui-builder, which turns a YAML config into a terminal UI, and wrangl, which runs the same config's data layer as a CLI. Use it to answer how-do-I and why questions while writing a config or working on tui-builder itself.
x-tui-builder-version: v0.10.0
x-tuilib-version: v0.50.0
---

# tui-builder knowledge bundle

This bundle describes [tui-builder](./overview.md): a YAML config declares a data
layer (sources that produce JSON) and a terminal UI over it, and `wrangl` runs the
data layer alone. It is generated from the tui-builder repo (AGENTS.md, CONTEXT.md,
`docs/`, Go doc comments, `examples/` and the verification skills) and lives in the
repo, so each tag carries its own edition.

## Using this bundle

**Read the edition that matches the code.** Source links point at the tag in
`x-tui-builder-version` above. On that tag the bundle matches the code exactly; on
`main` it can be ahead of the tag it links to.

**Writing a config:** start at the [config overview](./config/overview.md), then
the section for what you're declaring: [leaf source kinds](./source-kinds/index.md),
[operators](./operators/index.md), [components](./components/index.md),
[actions](./actions/index.md), [templating](./templating/index.md). Then open the
closest [example config](./examples/index.md); each one carries its full YAML.

**Changing the code:** read the [rules](./rules/index.md) and
[anti-patterns](./anti-patterns/index.md) first, then the
[package](./packages/index.md) you will touch, and the matching
[playbook](./playbooks/index.md) if you are adding a component, operator or source
kind. The words have fixed meanings: see the [glossary](./glossary/index.md).

**The TUI layer is built on tuilib**, which ships its own bundle. tuilib concepts
are linked on GitHub at the tuilib version tui-builder requires
([tuilib](./external/tuilib.md)); the same edition is on disk at
`$(go list -m -f '{{.Dir}}' github.com/jsdrews/tuilib)/kb`.

**Find things by grep, not by reading indexes.** Frontmatter is one line per
field:

```sh
grep -rl '^type: Anti-pattern' .
grep -rli '^description:.*windowed' .
grep -rl 'internal/screen' rules anti-patterns
```

**Trust.** No concept is human-`verified`. When a concept and the code disagree,
the code is right; say which concept was wrong. Pages with `status: draft` are
design proposals, not current behaviour.

**Corrections** go to the tui-builder sources named above, never to `kb/`, which is
regenerated from them (`task kb:generate`).

**Extracted** concepts (`generated.by: okfgen/0.2`) are lifted verbatim from the
repo; **authored** ones (`generated.by: pi/claude-opus-5-5`) are short framing prose
with cited excerpts. Projects tui-builder depends on are under `external/` as
reference stubs.

## Sections

- [Actions](./actions/index.md) - The write side, its inputs, bindings, claims and the action menu.
- [Agent guidance](./agent-guidance/index.md) - What coding agents must not do in the repo.
- [Agent skills](./agent-skills/index.md) - The repo's verification skills (.cursor/skills), verbatim.
- [Anti-patterns](./anti-patterns/index.md) - Foot-guns the project has already hit, and their fixes.
- [Components](./components/index.md) - Component kinds and the features shared across them.
- [Config blocks](./config/index.md) - The app, data, tui and actions blocks, screens, tabs and layout.
- [Runtime contracts](./contracts/index.md) - The Go interfaces every source satisfies, and how lifecycle is inferred.
- [Documentation](./docs/index.md) - The docs site pages, the README and the changelog, verbatim.
- [Example configs](./examples/index.md) - Every config in examples/, with the kinds it uses and its full YAML.
- [External projects](./external/index.md) - Reference stubs for projects tui-builder depends on, including tuilib.
- [Glossary](./glossary/index.md) - The project's fixed vocabulary (CONTEXT.md), one term per concept.
- [Known limitations](./limitations/index.md) - Accepted gaps, and what a fix would need.
- [Pipeline operators](./operators/index.md) - passthrough, filter, project, derive, sort, union, compose, join, cache, and pipe chains.
- [Go packages](./packages/index.md) - Every package and command, with its doc comment, imports and API.
- [Playbooks](./playbooks/index.md) - Step-by-step recipes for extending tui-builder and for debugging.
- [Architecture rules](./rules/index.md) - The conventions in AGENTS.md § Rules that keep the codebase lean.
- [Source features](./source-features/index.md) - Fields shared by leaves, presets, parameters, paging, windows, auth, retry, caching.
- [Leaf source kinds](./source-kinds/index.md) - http, exec, file, websocket, static and merge.
- [Templating, paths and expressions](./templating/index.md) - Tokens, dot-paths, expressions, colour values and durations.
- [Testing and verification](./testing/index.md) - Unit, end-to-end, real-binary and formal checks.

## Concepts

- [tui-builder](./overview.md) - A YAML config describes a data layer (sources producing JSON) and a terminal UI over it; wrangl runs the data layer alone.
