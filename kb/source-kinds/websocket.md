---
type: Source Kind
title: websocket source
description: Connects to a WebSocket and emits one event per frame; always streamed.
tags:
- source
- leaf
- websocket
- streaming
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-sources-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/sources.md
  title: 'tui-builder: docs/reference/sources.md @ v0.10.0'
---

# websocket source

A [leaf](/glossary/leaf.md) kind and always a
[StreamingSource](/contracts/streaming-source.md). It uses
[coder/websocket](/external/coder-websocket.md), and authenticates the upgrade request
with the same [auth](/source-features/auth.md) block as http.

## Reference

_Excerpt from [docs/reference/sources.md](/docs/reference/sources.md) § `websocket` @ v0.10.0._[^tui-builder-docs-reference-sources-md]

Connects to a WebSocket and emits one event per frame. Always streamed.

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `url` | template | — | required | `ws://` or `wss://` endpoint. |
| `headers` | map of template | — | — | Sent on the upgrade request. |
| `auth` | map | — | not `oauth2` | Applied to the upgrade request. See [`auth`](/docs/reference/sources.md#auth). |
| `initial_messages` | list of template | — | — | Text frames sent, in order, right after connecting, for protocols that need a subscribe message first. |

```yaml
trades:
  type: websocket
  url: wss://ws.bitstamp.net
  initial_messages:
    - '{"event":"bts:subscribe","data":{"channel":"live_trades_btcusd"}}'
```

## Examples

Example configs that use it: [stream_l1](/examples/stream_l1.md), [stream_trades_table](/examples/stream_trades_table.md), [stream_websocket](/examples/stream_websocket.md).

[^tui-builder-docs-reference-sources-md]: tui-builder: docs/reference/sources.md @ v0.10.0
