---
type: Go Package
title: internal/fixture/things
description: 'Package things is an offline stand-in for a FastAPI-style REST API: an OpenAPI 3.1 document (Spec) and an in-memory server that answers it.'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things
tags:
- go-package
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-fixture-things-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things
  title: github.com/jsdrews/tui-builder/internal/fixture/things source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/fixture/things
---

# internal/fixture/things

Package `github.com/jsdrews/tui-builder/internal/fixture/things`.

## Package documentation

Package things is an offline stand-in for a FastAPI-style REST API: an OpenAPI
3.1 document (Spec) and an in-memory server that answers it. The OpenAPI
generator is designed and tested against the pair.

The server does what the spec says, and two things it doesn't, the way real
servers drift from their specs:

  - Undocumented filters: `name__icontains` and `description__icontains` on
    /things, `name__icontains` on /owners.
  - Refused sorts: ThingOrder lists `status` and `-status`; asking for either
    answers 400 {"detail": "..."}.

Every route but the spec itself needs `Authorization: Bearer <Token>`.

## Dependencies

Third-party imports: [`github.com/coder/websocket`](/external/coder-websocket.md), [`gopkg.in/yaml.v3`](/external/yaml-v3.md). Imported by [internal/fixture/things/thingsd](/packages/internal-fixture-things-thingsd.md).

## Exported API

```go
const Token = "fixture-token"
var EventEvery = time.Second
var RefusedOrders = []string{ ... }
var Spec []byte
var Statuses = []string{ ... }
type Labels struct{ ... }
type Owner struct{ ... }
type Server struct{ ... }
    func New() *Server
type Thing struct{ ... }
```

Source: [internal/fixture/things](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/fixture/things) at v0.10.0.
