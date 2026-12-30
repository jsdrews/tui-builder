---
type: External Project
title: cobra and pflag
description: spf13's Go CLI framework (cobra) and POSIX-style flag parser (pflag).
resource: https://github.com/spf13/cobra
tags:
- external
- go
- cli
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v1.10.2
---

# cobra and pflag

Not owned by this bundle. Upstreams: [spf13/cobra](https://github.com/spf13/cobra),
[spf13/pflag](https://github.com/spf13/pflag). tui-builder pins cobra v1.10.2.
[cmd/tui-builder](/packages/cmd-tui-builder.md) and [cmd/wrangl](/packages/cmd-wrangl.md)
are cobra commands; pflag, via cobra, is why `wrangl` accepts flags in any position.

## Imported by

Packages that import it directly: [cmd/tui-builder](/packages/cmd-tui-builder.md), [cmd/wrangl](/packages/cmd-wrangl.md), [internal/gen](/packages/internal-gen.md).
