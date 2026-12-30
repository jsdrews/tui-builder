---
type: Go Command
title: cmd/wrangl
description: Command wrangl is the data-layer-only entry point for tui-builder.
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/wrangl
tags:
- go-command
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cmd-wrangl-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/wrangl
  title: github.com/jsdrews/tui-builder/cmd/wrangl source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/cmd/wrangl
---

# cmd/wrangl

Command `github.com/jsdrews/tui-builder/cmd/wrangl`.

Part of the data layer: it runs sources and pipelines without a TUI. Its flags are in [wrangl](/docs/cli/wrangl.md).

## Package documentation

Command wrangl is the data-layer-only entry point for tui-builder.

Usage:

    wrangl <config.yaml> [pipeline-or-source-name] [flags]

pflag (via cobra) accepts flags in any position — `wrangl examples/foo.yaml
--list` and `wrangl --list examples/foo.yaml` both work.

Examples:

    wrangl --list examples/http_countries.yaml
    wrangl examples/http_countries.yaml all_countries
    wrangl --limit 5 examples/stream_l1.yaml l1
    wrangl --pretty examples/http_countries.yaml all_countries

With a name, wrangl runs that pipeline (or source) and emits its result to
stdout: JSON for a one-shot polled source, NDJSON (one JSON value per line)
for a stream. Designed to pipe into jq, duckdb, miller, or any line-oriented
downstream.

With no name, wrangl prints the same listing as --list: every defined source and
pipeline, its kind, and its lifecycle. Useful when you've inherited a config and
want to know what's available.

wrangl deliberately does NOT import internal/screen, internal/build,
or any tuilib package. The data layer is architecturally independent of the
TUI — running wrangl never compiles, links, or drags in any terminal-UI code.
A CI check enforces this boundary.

## Dependencies

It imports [internal/action](/packages/internal-action.md), [internal/config](/packages/internal-config.md), [internal/datasource](/packages/internal-datasource.md), [internal/output](/packages/internal-output.md), [internal/pipeline](/packages/internal-pipeline.md), [internal/version](/packages/internal-version.md). Third-party imports: [`github.com/spf13/cobra`](/external/cobra.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)
- Architecture Rule: [Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)

Source: [cmd/wrangl](https://github.com/jsdrews/tui-builder/tree/v0.10.0/cmd/wrangl) at v0.10.0.
