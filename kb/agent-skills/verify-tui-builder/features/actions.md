---
type: Agent Skill Reference
title: Actions
description: Actions are the write side.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/actions.md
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
- id: tui-builder-cursor-skills-verify-tui-builder-features-actions-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/actions.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/features/actions.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/features/actions.md
---

# Actions

Actions are the write side. A screen binding (`tui.screen.actions:`) fires a top-level `actions:` entry from a key or from the `a` menu. It binds inputs from the focused row, collects any missing inputs in a generated form, optionally asks for confirmation with the inputs previewed, then runs the command. Output streams into the output console (`o`), and a `message:` lands in the statusbar.

## Sub-features

- `act-form`: inputs with no binding and no default appear as a form, and inputs with a default are not asked.
- `act-confirm`: `confirm:` shows a modal whose text has `${inputs.*}` and `${selection}` filled in.
- `act-run`: the argv runs with the resolved inputs, and its stdout appears in the output console.
- `act-message`: the resolved `message:` shows in the statusbar, and the output badge count goes up.
- `act-side-effect`: a command that changes the world really changes it.
- `act-menu`: `a` opens the action menu listing every verb, including the ones with no key.

## How to get to it (user POV)

- `tui-builder examples/action_prompts.yaml`: `enter` on a fruit runs `order`, and `a` opens the menu.
- `examples/marking.yaml` for multi-row (`multi: true`) fan-out.
- `examples/kube.yaml` and `examples/action_http_argocd.yaml` for real targets. Both need external setup.

## Driving it with vtb

Preconditions:

- Baseline from the index.
- For the side-effect journey, a scratch config whose action touches a file in the scratch dir:

  ```sh
  S=$($V dir scratch); cat > $S/act.yaml <<EOF
  actions:
    touchit:
      inputs: {f: {type: string, required: true}}
      run: [touch, "\${inputs.f}"]
      message: "touched \${inputs.f}"
  tui:
    components:
      l: {type: list, items: [$S/TOUCHED]}
    screen:
      layout: {component: l}
      actions:
        - {key: enter, action: touchit, from: l, bind: {f: "\${selection}"}}
  EOF
  $V keep $S/act.yaml
  ```

- **Open the form.** Run `$V start act -- tui-builder examples/action_prompts.yaml; $V wait act 'Cherry'; $V keys act Down Down; $V keys act Enter; $V wait act 'Quantity'; $V snap act form`. A modal titled `order` asks only for `Quantity` (placeholder `1`). Priority and gift have defaults, so they are not asked.
- **Fill and submit.** Run `$V type act 3; $V keys act Enter; $V wait act 'Order 3 Cherry\(s\) as normal priority\?'; $V snap act confirm`. The confirm modal shows the previewed values and `No      Yes`.
- **Confirm.** Run `$V keys act y; $V wait act 'ordered 3 × Cherry'; $V snap act ran`. The statusbar shows `ordered 3 × Cherry` and the badge reads `2 output`.
- **Output console.** Run `$V keys act o; $V wait act 'priority=normal, gift=false'; $V snap act console`. The breadcrumb is `Inputs › Output`, with lines `$ sh -c echo "ordered: 3 × Cherry, …"`, `ordered: 3 × Cherry, priority=normal, gift=false` and `sh completed`.
- **Side effect.** Run `$V start fx -- tui-builder $S/act.yaml; $V wait fx TOUCHED; $V run before -- ls $S; $V keys fx Enter; $V wait fx 'touched /'; $V snap fx touched; $V run after -- ls $S`. `TOUCHED` is absent from the `before` listing and present in the `after` one.
- **Quit.** Run `$V keys act Escape; $V keys act q; $V exit act`, which prints `0`.

Automated in `verify/smoke` as `actions`.

## Gotchas

- In the form, `Enter` on the last field submits (tuilib v0.46.0+). A second `Enter` lands on the confirm modal, which starts on `No`, and cancels it, so the confirm never shows.
- In `action_prompts.yaml`, `n` is a *menu* shortcut. Pressing it on the list does nothing, so open `a` first. Only `enter` fires directly.
- In the confirm modal, the plain-text capture can't show which button has focus. `y` is unambiguous, or use `VTB_ANSI=1 $V screen act` to see the highlight.
- `echo` actions prove dispatch and substitution, not side effects. Use the scratch `touch` config, or a real target, when the change is about what runs.
- `wrangl --describe-action` resolves the argv without running it. It was checked: the `touch` did not create the file. That makes it the right tool for proving substitution, and the wrong one for proving execution.
- Failures go to the output console (`app.ErrorDetail`), not a modal. When an action fails, snap the console as well as the statusbar.
