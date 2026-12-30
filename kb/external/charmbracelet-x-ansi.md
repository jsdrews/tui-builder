---
type: External Project
title: charmbracelet/x/ansi
description: Charm's ANSI-aware string utilities (cutting, stripping and measuring text with escape sequences).
resource: https://github.com/charmbracelet/x/tree/main/ansi
tags:
- external
- go
- ansi
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v0.11.6
---

# charmbracelet/x/ansi

Not owned by this bundle. Upstream: [charmbracelet/x](https://github.com/charmbracelet/x).
tui-builder pins `github.com/charmbracelet/x/ansi v0.11.6`, and strips colour from
captured selections with `xansi.Strip` so escapes from `color_rules` never leak into
URLs ([rule 5](/rules/rule-5-always-strip-ansi-when-capturing-selection.md)).

## Imported by

Packages that import it directly: [internal/build](/packages/internal-build.md), [internal/screen](/packages/internal-screen.md).
