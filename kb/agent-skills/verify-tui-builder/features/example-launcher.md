---
type: Agent Skill Reference
title: Example launcher
description: '`example-launcher` is a TUI list of every `examples/*.yaml`.'
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/example-launcher.md
tags:
- docs
- tui-builder
- skills
- verify-tui-builder
- features
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cursor-skills-verify-tui-builder-features-example-launcher-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/example-launcher.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/features/example-launcher.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/features/example-launcher.md
---

# Example launcher

`example-launcher` is a TUI list of every `examples/*.yaml`. Picking one pushes that config as a screen on the launcher's own stack, so `esc` comes back to the list. It is how most users first meet tui-builder.

## Sub-features

- `launch-list`: every example shows by file stem (`action_http_argocd` … `tree_source`), and the border count matches `ls examples/*.yaml | wc -l`.
- `launch-filter`: `/` narrows the list.
- `launch-open`: `enter` opens the example, and the breadcrumb becomes `Examples › <screen title>`.
- `launch-return`: `esc` from the example's root returns to the list with the filter kept.

## How to get to it (user POV)

- `example-launcher`, or `task examples`.

## Driving it with vtb

Preconditions:

- Baseline from the index. The launcher reads `examples/` relative to the cwd, and `vtb start` uses the repo root.

- **List.** Run `$V start L -- example-launcher; $V wait L 'action_prompts'; $V snap L list`. The bottom border reads `<N> / <N>`, where N is `ls examples/*.yaml | wc -l` (55 when this was written).
- **Filter.** Run `$V keys L /; $V type L file_fix; $V keys L Enter; $V wait L '▸ file_fixture'; $V snap L filtered`.
- **Open.** Run `$V keys L Enter; $V wait L 'Margaret Hamilton'; $V snap L opened`. Line 1 is `Examples › People`.
- **Return.** Run `$V keys L Escape; $V wait L '^ Examples *$'; $V snap L returned`. The filter line still reads `/ file_fix`.
- **Quit.** Run `$V keys L q; $V exit L`, which prints `0`.

Automated in `verify/smoke` as `launcher`.

## Gotchas

- The first `Enter` after typing in the filter commits the filter, and only the second one opens the item.
- Examples that need network, a token or a cluster open from the launcher but show a load or fetch error. Use offline examples for launcher proofs.
- The launcher lists only `examples/`. To launch a scratch config, use `tui-builder <file>` directly. Don't add files to `examples/`, because that changes the count the launcher shows and leaves the user's tree dirty.
