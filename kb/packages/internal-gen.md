---
type: Go Package
title: internal/gen
description: 'Package gen turns an OpenAPI 3.0 / 3.1 document into a tui-builder config: `tui-builder gen <spec>`.'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/gen
tags:
- go-package
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-gen-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/gen
  title: github.com/jsdrews/tui-builder/internal/gen source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/gen
---

# internal/gen

Package `github.com/jsdrews/tui-builder/internal/gen`.

## Package documentation

Package gen turns an OpenAPI 3.0 / 3.1 document into a tui-builder config:
`tui-builder gen <spec>`.

## Dependencies

It imports [internal/columns](/packages/internal-columns.md), [internal/config](/packages/internal-config.md). Third-party imports: [`github.com/getkin/kin-openapi/openapi3`](/external/kin-openapi.md), [`github.com/spf13/pflag`](/external/cobra.md), [`gopkg.in/yaml.v3`](/external/yaml-v3.md). Imported by [cmd/tui-builder](/packages/cmd-tui-builder.md).

## Exported API

```go
const DefaultTimeout = 30 * time.Second
var ErrNothing = errors.New("nothing to generate")
type DocOptions struct{ ... }
type Input struct{ ... }
type Options struct{ ... }
type Result struct{ ... }
    func Generate(ctx context.Context, opts Options) (Result, error)
type Select struct{ ... }
```

Source: [internal/gen](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/gen) at v0.10.0.
