---
type: Documentation Page
title: Cursor-driven fetch ordering (TLA+)
description: 'Property, in one sentence: once every cursor-driven fetch has answered, a pane whose newest fetch succeeded shows the data for the driver''s current cursor and the current committed inputs.'
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/verify/cursor-fetch-order/README.md
tags:
- docs
- tui-builder
- cursor-fetch-order
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-verify-cursor-fetch-order-readme-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/verify/cursor-fetch-order/README.md
  title: 'tui-builder: verify/cursor-fetch-order/README.md @ v0.10.0'
x-okfgen-repo-path: verify/cursor-fetch-order/README.md
---

# Cursor-driven fetch ordering (TLA+)

**Property, in one sentence:** once every cursor-driven fetch has answered, a pane whose newest fetch succeeded shows the data for the driver's *current* cursor and the *current* committed inputs.

**Harm if it breaks:** the detail pane silently describes a row the user is not on. Picture a pod or host inspector showing one machine's status beside another machine's name, with nothing on screen saying so. Someone who then fires an action is acting on information about the wrong row.

**Status at the sync commit: broken. This is finding F1, tracked in [#141](https://github.com/jsdrews/tui-builder/issues/141), and it is open.** `applyCursorFetch` applies whichever reply arrives last. `cursorFetchMsg` doesn't say which cursor position a reply was fetched for, so a slow reply for a row the user already left overwrites the reply for the row they are on. The reply that lands late is usually a slow first visit, overtaken by a fast or cached one. Nothing on screen marks the pane as wrong, and it stays wrong until the user moves again.

## Run it

```sh
task verify:formal                          # both configs, ~3s (CI runs this)
verify/cursor-fetch-order/check current     # just the code-as-is model
```

It needs Java (any recent JDK) and tla2tools **1.7.4**. The script finds them through `mise` (`java@temurin-25`, `http:tla2tools@1.7.4`), then `$JAVA` / `$TLA2TOOLS_JAR`, and otherwise downloads the pinned jar into `~/.cache/tla2tools/1.7.4/`. It refuses any jar whose sha256 isn't the pinned one. Logs go to `/tmp/verify-cursor-fetch-order/<config>.out` (override with `CHECK_OUT`).

Expected output at the sync commit:

```
drift: none (covered files are as of the sync commit)
current  VIOLATED PaneShowsLatestWhenSettled   as-expected  states=…
guarded  PASS                                  as-expected  states=223464
check: every config gave its expected result
```

Exit 0 means *every config gave its expected result*. F1 is an expected result. Read the lines, not just the exit code.

| config | file | what it models | expected |
|---|---|---|---|
| `current` | `CursorFetch.cfg` (`Guarded = FALSE`) | the code at the sync commit | `VIOLATED PaneShowsLatestWhenSettled` (F1) |
| `guarded` | `CursorFetchGuarded.cfg` (`Guarded = TRUE`) | a **candidate fix, not code**: each reply carries its dispatch number, and `applyCursorFetch` drops one older than the last applied | `PASS` |

Scope and bounds: 3 rows (`alpha`, `beta`, `gamma`), 2 input values, up to 3 user actions (cursor moves plus input commits) after the initial fetch. Every fetch may succeed or fail, and every fetch may finish in any order. `guarded` explores all 223,464 reachable states. A pass covers that bound. The bug needs only one move, so the bound is generous for the bug class.

## Reading a result

Read every TLC result with the pstack **`/statechart`** skill (find it wherever pstack is installed). On a violation it gives the shortest path to the bad state, in plain words. On a pass it draws how the system moves between states. Point it at `CursorFetch.tla` with the config you ran.

The F1 counterexample in code terms (`current`, 6 states):

1. The screen opens with the cursor on `gamma`. The driver's first focus emit runs `startCursorFetch`, and fetch #1 (for `gamma`) starts.
2. The user presses `j`, and the cursor moves to `alpha`. `handleCursorChange` → `startCursorFetch` starts fetch #2 (for `alpha`).
3. #2 finishes first (for example a `ParamCache` hit, or a faster host) and returns `cursorFetchMsg`.
4. #1 finishes.
5. Update delivers #2. `applyCursorFetch` → `ApplyData`, and the pane shows `alpha`. That's correct.
6. Update delivers #1, and `applyCursorFetch` applies it unconditionally. The pane shows `gamma` while the cursor is on `alpha`. Every fetch has answered, so nothing will correct it.

It was reproduced in the real binary, outside the model, with `verify/vtb`. The setup is a list `[alpha, beta]`, an `inspector` bound with `on_cursor` to an exec source that sleeps 3s for `alpha` and answers `beta` at once, and one `Down`. The pane shows `showing: beta`, then flips to `showing: alpha` with `▸ beta` still selected. The config is in "Re-proving F1 in the binary" below.

How to tell a real bug from a modeling error:

- **Real:** every step of the trace maps to a code path in the Coverage table, and each step's atomicity matches the code. Update steps are atomic, while the fetch goroutines interleave. If you can't make the binary repeat it with a slow and a fast exec source, suspect the model.
- **Modeling error:** the trace needs something the code can't do. Examples are a reply delivered to Update twice, params read when the goroutine runs rather than at dispatch, or a pane changed by something other than `applyCursorFetch`. Fix the model, and say what you fixed.
- `ERROR (not a property result…)` is a parse or tool error. Read the log.

## When a change touches this code

1. Run `check`. If `drift:` lists files, open each one and compare it with the code map in the comment at the top of `CursorFetch.tla`.
2. **If you fixed F1** (replies now carry an ordering token, or `applyCursorFetch` checks the reply against the current params):
   - Make `Deliver` in the model describe the *new* code, not the candidate. If the fix is the one `Guarded` describes, delete the `Guarded = FALSE` branch and fold the guard into `Deliver` unconditionally.
   - Update `cfg_of` / `expect_of` in `check` so that `current` expects `PASS`.
   - Prove the check can still fail: revert just the guard in a scratch copy of the model, see `VIOLATED` again, then restore it.
   - Re-prove it in the binary (below): the pane must stay on `beta`.
   - Update the Status line at the top of this file.
3. **If you changed the path in another way** (for example cursor fetches now go through `startFetch`/`fetchMsg` and `BeginRead`/`ApplyRead`, debouncing, cancelling stale fetches through a context, or a new trigger such as `on_select`), add or change actions in the model to match. Every action must keep pointing at real code. A new trigger is a new action that calls `Dispatch`.
4. Never weaken `PaneShowsLatestWhenSettled` or shrink the bounds to make `current` pass.
5. When the model describes the code at the new commit again, move the sync commit below forward and update the Coverage table. Only then.

## Coverage

Sync commit: `f7996073fe2261a000c75419a089328fd6721ff6` (the last commit at which the model was confirmed to describe this code).

| file | functions / types | model element |
|---|---|---|
| `internal/screen/screen.go` | `handleCursorChange`, `startCursorFetch`, `cursorFetchMsg`, `applyCursorFetch`, `case cursorFetchMsg:` in `update`, OnEnter's driver-less binding loop, `initCursor` (one `cursorBinding` per target) | `MoveCursor`, `Dispatch`, `Complete`, `Deliver`, `Init` |
| `internal/screen/inputs.go` | `commitInput`, `readsInput` | `CommitInput` |
| `internal/screen/scope.go` | `own`, `Update` (`scopedMsg` routes replies to the screen that sent them) | assumption: one screen, so replies can't cross screens |
| `internal/datasource/paramcache.go` | `ParamCache.FetchOrLoad` (hit, single-flight, load) | `Complete` (any finish order, ok or err) |

What this does **not** cover:

- Data freshness. Data is identified by its params, and ParamCache TTL and staleness are out of scope.
- `null` replies, where `applyCursorFetch` with `data == nil, err == nil` does nothing.
- Polled `fetchMsg` fetches, which have their own `BeginRead` guard for activity components.
- Windowed sources, streams, and anything after `ApplyData` inside tuilib.
- Several targets bound to one driver. Each `cursorBinding` is independent, so the model covers one target.

## Re-proving F1 in the binary

With the `verify/vtb` harness (`V=verify/vtb`, `VTB_RUN=race`, then `$V build`):

```sh
S=$($V dir scratch); cat > $S/race.yaml <<'EOF'
data:
  sources:
    detail:
      type: exec
      parameters:
        name: {type: string, default: ""}
      command: [sh, -c, 'if [ "$0" = alpha ]; then sleep 3; fi; printf "{\"showing\":\"%s\"}" "$0"', "${params.name}"]
      format: json
tui:
  components:
    hosts: {type: list, title: hosts, items: [alpha, beta]}
    pane:
      type: inspector
      title: detail
      auto: true
      source: detail
      on_cursor: {source: hosts, bind: {name: "${cursor}"}}
  screen:
    title: Race
    layout:
      hstack:
        - {flex: 1, component: hosts}
        - {flex: 1, component: pane}
EOF
$V start r -- tui-builder $S/race.yaml; $V wait r alpha; $V keys r Down
$V wait r 'showing *: *beta' 5; sleep 4; $V snap r after-4s     # F1: pane says alpha, cursor on ▸ beta
$V cleanup
```

At the sync commit, the snap shows `showing: alpha` next to `▸ beta`. A scratch version of the `Guarded` fix was applied to `screen.go` and then reverted. It carried a per-target counter in `cursorFetchMsg` and dropped `id <= lastApplied`. With it, the same run kept `showing: beta`. So the candidate fix is known to work in the binary, not only in the model.
