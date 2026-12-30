---
type: External Project
title: Lip Gloss
description: Charm's style, colour and layout-string library for terminal rendering.
resource: https://github.com/charmbracelet/lipgloss
tags:
- external
- go
- tui
- charmbracelet
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
x-okfgen-ownership: external
x-okfgen-version: v1.1.0
---

# Lip Gloss

Not owned by this bundle. Upstream: [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss).
tui-builder pins v1.1.0. tuilib components take `lipgloss.Style` values, which
should come from [theme builders](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/rules/rule-3-always-start-from-a-theme-builder.md)
rather than literals; tui-builder follows that by starting every component from
the theme ([rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md)).

## Imported by

Packages that import it directly: [cmd/tui-builder](/packages/cmd-tui-builder.md), [internal/build](/packages/internal-build.md).
