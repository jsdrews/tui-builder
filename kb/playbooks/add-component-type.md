---
type: Playbook
title: Add a new component type
description: Schema, build helper, layout wrapper, the four screen fan-out points, data binding, example and docs — in that order.
tags:
- playbook
- component
- contributing
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-agents-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md
  title: 'tui-builder: AGENTS.md @ v0.10.0'
---

# Add a new component type

Touches [internal/config](/packages/internal-config.md),
[internal/build](/packages/internal-build.md) and
[internal/screen](/packages/internal-screen.md). Follow
[rule 2](/rules/rule-2-tui-builder-code-is-a-thin-wrapper.md) for the build
helper and [rule 1](/rules/rule-1-yaml-is-the-api-don-t-add.md) before
starting at all. `TestReferenceDocumentsEveryField` fails unless the new fields are
documented ([agent guidance](/agent-guidance/don-t-write-documentation-files-unless-asked.md)).

## Steps

_Excerpt from [AGENTS.md](https://github.com/jsdrews/tui-builder/blob/v0.10.0/AGENTS.md) § Adding a new component type @ v0.10.0._[^tui-builder-agents-md]

A worked example: suppose you're adding a `tabs` component (multiple
sub-screens behind one tab strip). Steps in order:

1. **Schema.** Add to `cfg.Component`: kind-specific fields (`Tabs
   []TabEntry` or similar). Update the type whitelist in
   `Component.validate`.
2. **Build helper.** New `buildTabs` in `internal/build/component.go`
   following the pattern in rule 2. Add `KTabs` to the Kind enum,
   `Tabs *tab.Model` to the Component struct, the case in
   `NewComponent`, the case in `Rebuild`.
3. **Layout wrapper.** Add the case in `componentNode` in
   `internal/build/layout.go`.
4. **Screen fanout.** Add cases in `screen.focusableOf`,
   `componentCapturing`, `componentHelp`, `updateComponent`. These are
   the four places that mention every component Kind. (`focusableOf`
   feeds both `setFocused` and the click-to-focus matching, so the
   new kind gets keyboard focus and mouse focus from the one case.)
5. **Data binding (if applicable).** If the new component takes data,
   add a case in `build.ApplyData` and a matching apply function.
6. **Example.** `examples/<kind>.yaml` demonstrating the smallest
   compelling usage. Heavily commented.
7. **Docs.** Add to `docs/reference/components.md` (schema), README
   example table, and `internal/config/config.go` field comments.

Look at the inspector or logview commits as the template — they each
followed this checklist.

[^tui-builder-agents-md]: tui-builder: AGENTS.md @ v0.10.0
