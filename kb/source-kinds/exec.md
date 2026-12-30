---
type: Source Kind
title: exec source
description: Runs a command and consumes its stdout — any CLI that prints JSON, or with follow true any command that streams lines.
tags:
- source
- leaf
- exec
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# exec source

A [leaf](/glossary/leaf.md) kind. With `follow: true` it streams
([StreamingSource](/contracts/streaming-source.md)); with `window:` it is
[windowed](/contracts/windowed-source.md) through `${window.*}` tokens in
its `command` ([window](/source-features/window.md),
[tokens](/templating/tokens.md)). Exec *actions* are different: they are
run by the TUI through tuilib's [pkg/runner](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-runner.md)
([exec actions](/actions/exec-actions.md)).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `exec` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Runs a command and consumes its stdout. Any CLI that prints JSON becomes
a source (`kubectl get -o json`, `gh api`, scripts); with
`follow: true`, any command that streams lines (`kubectl logs -f`,
`tail -f`).

A command that prints one JSON value per line (NDJSON, as from
`docker ps --format json` or `jq -c`) reads as the list of those values.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `command` | list of template | — | required | The argv. The first element is looked up in `$PATH`. Not run through a shell: use `[sh, -c, "…"]` when you want one. |
| `env` | map of template | — | — | Variables added to (or overriding) the inherited environment. |
| `follow` | bool | `false` | not with `window` | Streams: reads stdout line by line as it arrives. |
| `window` | map | — | json; not with `follow` | Runs one command per window of a larger set, with offset, limit, filter and sort templated into the argv. See [`window`](/docs/reference/sources.md#window). |

```yaml
recent_commits:
  type: exec
  command: [sh, -c, "git log -20 --format='{\"sha\":\"%h\",\"subject\":\"%s\"}' | jq -s ."]
  refresh: 30s
```

## Examples

Example configs that use it: [activity](/examples/activity.md), [anchored](/examples/anchored.md), [eventlog](/examples/eventlog.md), [exec_local](/examples/exec_local.md), [exec_window](/examples/exec_window.md), [inputs](/examples/inputs.md), [kube2](/examples/kube2.md), [marking](/examples/marking.md), [menu](/examples/menu.md), [merge_sources](/examples/merge_sources.md), [on_cursor_fs](/examples/on_cursor_fs.md), [resume](/examples/resume.md), [span_table](/examples/span_table.md), [stream_exec](/examples/stream_exec.md), [tabs](/examples/tabs.md), [textview](/examples/textview.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
