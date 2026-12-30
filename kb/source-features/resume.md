---
type: Source Feature
title: resume
description: Reconnects a dropped stream from the last line's timestamp, without missing or repeating lines.
tags:
- source
- streaming
- resume
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# resume

Built on tuilib's [pkg/resume](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-resume.md), whose package
documentation explains the second-granularity problem with Kubernetes pod logs.

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `resume` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

A stream that drops, or a follow that stops with its container, can be
reconnected with `r`. On its own that starts over from the live tail, so
lines are missed or shown twice. With `resume:`, tui-builder reads each
line's timestamp, and a reconnect asks the source for the lines since the
last one shown, through `${resume.since}` in the request, and skips the
ones it already has. A stream with `resume:` also reconnects by itself
when it ends: after a second, then backing off to 30s while it keeps
ending with nothing new.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `timestamp` | regex | — | required | A regular expression whose first capture group is each line's timestamp, in RFC 3339 (fractional seconds allowed). Lines it doesn't match are shown but not tracked. |
| `granularity` | duration | `1s` | — | The resolution the source's "since" parameter honours. The Kubernetes API truncates to a second; lines within the resumed second are matched up by count. |

`${resume.since}` is the time to ask from, RFC 3339 in UTC, and is empty
on the first connect. It can appear in `command:`, `env:`, `url:`,
`headers:`, `body:` and `initial_messages:`. Each reconnect marks the log
`— reconnected after 12s —`: lines sent while the stream was down are
fetched, but nothing can say whether the source kept them all.

```yaml
pod_logs:
  type: exec
  follow: true
  parameters: {pod: {required: true}}
  command:
    - sh
    - -c
    - 'since="${resume.since}"; kubectl logs -f --timestamps ${since:+--since-time=$since} "${params.pod}"'
  resume:
    timestamp: '^(\S+) '
```

tui-builder fills in `${resume.since}` before the shell runs; the shell's
`${since:+…}` then leaves `--since-time` off the first connect, when it's
empty.

**Validation:** `resume` only on a stream; `timestamp` compiles and has a
capture group; `granularity` is a positive duration; a source that reads
`${resume.since}` must declare `resume:`.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
