---
type: Agent Skill Reference
title: Multi-screen drilldown
description: A config with `tui.screens:` declares several screens.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/multi-screen.md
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
- id: tui-builder-cursor-skills-verify-tui-builder-features-multi-screen-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/multi-screen.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/features/multi-screen.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/features/multi-screen.md
---

# Multi-screen drilldown

A config with `tui.screens:` declares several screens. A push action (`key: enter, push: <screen>, from: <component>`) opens the next screen with the focused item substituted into its config as `${selection}`. Each push extends the breadcrumb, and `esc` pops back to the previous screen with its cursor intact.

## Sub-features

- `nav-push`: `enter` on a list item opens the target screen.
- `nav-selection`: `${selection}` in the pushed screen's title, items and fields becomes the chosen item's text, with any ANSI stripped.
- `nav-breadcrumb`: line 1 shows the path, like `Regions › Asia › Paris`.
- `nav-pop`: `esc` returns to the parent screen with the cursor where it was.
- `nav-quit`: `q` quits from the root screen with exit code 0. On a pushed screen `q` and `ctrl+c` do nothing, by design: tuilib's quit key works only at stack depth 1.

## How to get to it (user POV)

- `tui-builder examples/multi.yaml` (regions → cities → detail).
- `examples/push_actions.yaml` and `examples/kube_multi.yaml` use the same mechanism. `kube_multi` needs a cluster.

## Driving it with vtb

Preconditions:

- Baseline from the index.

- **Root.** Run `$V start nav -- tui-builder examples/multi.yaml; $V wait nav 'Americas'; $V snap nav root`. Line 1 is `Regions`, and the list shows Europe, Asia, Americas, Africa with the cursor on Europe.
- **Push level 2.** Run `$V keys nav Down; $V keys nav Enter; $V wait nav 'Cities in Asia'; $V snap nav cities`. Line 1 is `Regions › Asia`.
- **Push level 3.** Run `$V keys nav Down; $V keys nav Enter; $V wait nav 'notes  : Detail page for Paris'; $V snap nav detail`. Line 1 is `Regions › Asia › Paris`. The inspector shows `name    : Paris`, with the `location` and `stats` groups expanded (`initial_depth: 2`).
- **Pop.** Run `$V keys nav Escape; $V wait nav '^ Regions › Asia *$'; $V snap nav popped`. The cities list is back with `▸ Paris` still selected.
- **Quit is root-only.** Run `$V keys nav q; sleep 1; $V screen nav | head -1`, which still shows `Regions › Asia`. Then run `$V keys nav Escape; $V wait nav '^ Regions *$'; $V keys nav q; $V exit nav`, which prints `0`.

Automated in `verify/smoke` as `nav`.

## Gotchas

- The `cities` list's items are the same six cities whatever region you pick. Only the title and breadcrumb carry the selection, so assert on those, not on the items.
- `esc` pops only when `app.esc_pops_screens` is left at its default. A config that turns it off needs another way back. Check `?`.
- `${selection}` is substituted when the screen is pushed. Changing the parent's cursor afterwards does not change an open child. That is by design, not a bug.
- A `filterable` list's filter field takes `esc` first. If a filter is open, the first `esc` clears it, and the second one pops.
