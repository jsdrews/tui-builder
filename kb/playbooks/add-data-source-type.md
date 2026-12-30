---
type: Playbook
title: Add a new data source type
description: One new file in internal/datasource plus a validator and a dispatch case — no screen, binding or build changes.
tags:
- playbook
- source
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

# Add a new data source type

See [leaf source kinds](/source-kinds/index.md) and
[rule 3](/rules/rule-3-the-source-interface-is-the-universal-contract.md).

## Steps

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Adding a new data source type @ v0.10.0._[^tui-builder-agents-md]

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

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
