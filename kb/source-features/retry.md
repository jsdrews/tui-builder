---
type: Source Feature
title: retry
description: Retries a failed http request with backoff; off unless set, and applied per request, including each page and each window fetch.
tags:
- source
- http
- retry
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# retry

Usually turned on for a whole API in a [preset](/source-features/presets.md).

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `retry` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Tries a failed request again. Off unless set; a preset turns it on for
a whole API. Every request is retried on its own: each page of a
`paginate:` walk, each window fetch.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `max` | int | `3` | — | Attempts, the first included. |
| `backoff` | duration | `500ms` | — | The base of the exponential curve: attempt *n* waits a random time up to `backoff × 2ⁿ⁻¹`. |
| `max_backoff` | duration | `30s` | — | Caps the curve. |
| `max_wait` | duration | `60s` | — | The longest wait a server can ask for. A longer one fails at once: `rate limited until 14:32:05 (HTTP 429)`. |
| `on` | list of int | `[408, 429, 500, 502, 503, 504]` | not `401` or a success | Replaces the statuses retried. |

```yaml
retry: {max: 4, backoff: 1s}
```

**What's retried:** network errors and timeouts always; a status in
`on:`; and a `403` that says no requests remain (`X-RateLimit-Remaining:
0`, GitHub's rate limit). A `401` never is. Every method is retried, a
`POST` included, since a source only reads.

**How long it waits:** the server's word beats the curve. `Retry-After`
first (seconds, fractional allowed, or a date); then
`X-RateLimit-Reset`, `X-Rate-Limit-Reset` or `RateLimit-Reset` when the
matching `…-Remaining` header is `0` (a Unix time or seconds from now).
`timeout:` applies to each attempt; the waits don't count against it.

Each retry writes a line to the output console (`retrying 2/3 in 4s —
HTTP 503`; on stderr from `wrangl`), and the last value stays on screen.
A polled source skips its ticks while a retry is pending.

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
