---
type: Go Interface
title: datasource.StreamingSource
description: A Source that also pushes events through Subscribe, used by websocket sources and by exec or http with follow true.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/internal/datasource/source.go
tags:
- contract
- data-layer
- streaming
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
---

# datasource.StreamingSource

`Subscribe(ctx) (<-chan Event, error)`, alongside [Source](/contracts/source-interface.md).
The screen checks for the interface at `OnEnter` and pumps events into the bound
component. Non-streaming sources are polled instead. A source's
[cadence](/glossary/cadence.md) is `streamed` when it is a
[websocket](/source-kinds/websocket.md), or an
[exec](/source-kinds/exec.md) or [http](/source-kinds/http.md)
with `follow: true` ([lifecycle](/contracts/lifecycle.md)). Snapshot-only
operators (sort, compose, cache, join) refuse to stream
([adding an operator](/playbooks/add-pipeline-operator.md)). Known gaps:
streams leak on screen pop, and lists, trees and inspectors don't stream
([limitations](/limitations/index.md)).
