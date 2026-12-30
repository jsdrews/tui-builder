---
type: Agent Skill
title: verify-tui-builder
description: Drive tui-builder's real binaries (the tui-builder TUI, the wrangl data CLI, example-launcher) the way a user does, in a private tmux server, and capture screen and stdout evidence. Use when proving a change to a component, screen, action, source, pipeline or CLI actually works for a user — not just that `go test` passes.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/SKILL.md
tags:
- docs
- tui-builder
- skills
- verify-tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-cursor-skills-verify-tui-builder-skill-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/SKILL.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/SKILL.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/SKILL.md
---

# Verify tui-builder

tui-builder is a Go TUI that renders a YAML config. The user's surfaces are:

- **`tui-builder <config.yaml>`**: the primary surface, a full-screen TUI (alt screen, mouse on).
- **`wrangl <config.yaml> [name]`**: a non-interactive CLI that prints a source or pipeline as JSON.
- **`example-launcher`**: a TUI list of `examples/*.yaml` that opens the one you pick.
- **`tui-builder init|gen|add exec|version`**: non-interactive subcommands that write configs.

Everything goes through one helper, `verify/vtb` (a repo tool, not part of this skill), which builds private binaries and runs each TUI in its own session on a private tmux socket. Run it from the repo root:

```sh
V=verify/vtb
export VTB_RUN=my-change        # isolates this run: own binaries, socket, evidence
$V help
```

Read [`features/README.md`](/agent-skills/verify-tui-builder/features/README.md) before driving. It is the map of user-facing features and how to prove each.

The offline journeys in that map are also scripted in `verify/smoke`, one function per feature file. Humans run it with `task verify:smoke`, and CI runs it on every PR. Run it first: if it fails, your change broke an existing journey. When you add or change a user-facing behavior, change the function and its recipe in the same change. A recipe that is in the map but not in `verify/smoke` is a manual-only proof, so say so in the recipe.

## Launch

There is no server. "Launch" means building once, then starting one tmux session per drive.

```sh
$V build                         # go build all three into /tmp/verify-tui-builder/$VTB_RUN/bin, version-stamped
$V doctor                        # must print "doctor: OK"
$V start t1 -- tui-builder examples/file_fixture.yaml      # 120x30 by default
$V start t2 160x40 -- tui-builder examples/table_wide.yaml # explicit size
$V wait t1 'Margaret Hamilton'   # ready = the data you expect is on screen
```

- The session's cwd is the repo root, because example configs use repo-relative paths (`./examples/fixtures/people.json`).
- `PATH` starts with the run's `bin/`, so `tui-builder` / `wrangl` inside a session (and inside an exec source) are this build, not one you have installed.
- `XDG_CONFIG_HOME` points at an empty dir, so the user's `~/.config/tuilib/config.yaml` (theme, surface, glyphs, double-click) cannot change what you see. `TUI_BUILDER_THEME`, `TUI_BUILDER_SURFACE` and `TUI_BUILDER_COLORS` are unset. Set them inside the command if the feature under test is one of them: `$V start t -- env TUI_BUILDER_THEME=dracula tui-builder …`.
- Ready means the expected content is visible, not just that the process started. Always `wait` for a string from the data, such as a row value. A title isn't enough, because the frame draws before the fetch lands.
- Teardown of one session: `$V stop t1`. The whole run: see Cleanup.

## Doctor

`$V doctor` is read-only. It checks that `tmux`, `go` and `git` are on PATH. It checks that `tui-builder version` and `wrangl --version` report this run's build stamp (`vtb-<sha>[-dirty]-<time>`), so you are not driving some other binary. It checks that no `.go` / `go.mod` / `go.sum` file is newer than the build, and lists this run's sessions as alive or DEAD. Run it first, and again whenever a screen looks wrong. "Sources changed since build" means `$V build` again, then restart the sessions.

## Drive

```sh
$V keys  t1 /                  # tmux key names: Enter Escape Tab BTab Up Down Left Right Space C-c, or a literal char
$V type  t1 Plat               # literal text (use this for anything typed into a field)
$V wait  t1 'Donald Knuth' 5   # grep -E against the screen; on timeout prints the screen and fails
$V gone  t1 'Grace Hopper'     # wait until text disappears
$V screen t1                   # print the screen (VTB_ANSI=1 keeps colour escapes)
$V snap  t1 filtered           # print + save to evidence/NNN-t1-filtered.txt
$V keys  t1 q; $V exit t1      # quit (root screen only); prints the exit code (0 = clean)
$V run  wlist -- wrangl --list examples/filter_demo.yaml   # non-TTY: saves .cmd/.stdout/.stderr
```

The stable handles here are text and keys, never coordinates:

- **Global keys** (tuilib app shell): `?` help overlay (lists every live key; scroll it with `G`/`j`), `q` / `ctrl+c` quit, but only on the root screen (on a pushed screen both do nothing, so `esc` back to the root first), `esc` pop a screen, `o` output console, `a` action menu, `t` cycle theme, `T` cycle surface, `ctrl+z` suspend. A config can rebind these (`app.quit_key` and others), so check `?` if a key does nothing.
- **Lists / tables**: `j`/`k` or `Down`/`Up`, `g`/`G` top/bottom, `/` opens the filter (type, then `Enter` keeps it, `Escape` clears it), `[` / `]` move the sort column, `s` flips the sort direction, `r` re-fetches the bound source.
- **Screen text that proves state**: the breadcrumb on line 1 (`Regions › Asia › Paris`), the count in the bottom-left border (`3 / 3`) and cursor position bottom-right (`1 / 3`), the sort arrow in the header (`Name ▲`, `Role ▼`), the filter line (`/ Plat`), the statusbar message on the last line (`ordered 3 × Cherry`) and the output badge (`2 output`).
- **Forms and confirms**: in an action input form, type into the field, then `Enter` moves on and submits on `Run`. A confirm modal shows `No      Yes`, and `y` accepts it. Which button has focus is visible only with `VTB_ANSI=1`.

Scratch configs: when no example exercises what you changed, write one under `$($V dir scratch)`. Copy any fixture it reads there too, and never edit `examples/` to make a proof work. Use absolute paths inside it. Save it with `$V keep <file>` so the evidence shows what was driven.

## Evidence

Evidence goes to `/tmp/verify-tui-builder/$VTB_RUN/evidence/` (override the root with `VTB_HOME`). Files are numbered in the order taken. A proof contains:

- A `snap` **before** the action and one **after** it, so the change is visible as a change. A final screen alone doesn't count.
- For anything with side effects, a check outside the TUI. If an action wrote a file, `ls`/`cat` it into evidence with `$V run`. If an exec source ran a command, check what it produced. A statusbar "ok" is the app's claim, not proof.
- For a pushed screen, the breadcrumb line. For data, the actual row values, not just a row count.
- The exit code from `$V exit` for any run that ends by quitting. A panic shows up as a stack trace in the pane and a non-zero code.

Proof standards:

- Drive the real user path: keys into the real binary with a real config.
- Unit tests, `screen` package e2e helpers, and calling Go functions are not proof of user behavior.
- Mock nothing the config doesn't already isolate. A `file` or `static` source in place of an `http` one is fine when the change is about the TUI. It is not fine when the change is about the http source.
- `wrangl --describe-action` really is a dry run: it was observed to print the argv of a `touch` action without creating the file. To prove an action *runs*, fire it from the TUI.

## Cleanup

```sh
$V cleanup      # kills ONLY this run's tmux server (socket vtb-$VTB_RUN), removes bin/ xdg/ sessions/ scratch/
```

The `evidence/` directory is kept and listed. Never `pkill tui-builder` or `tmux kill-server` without `-L`: the user may have their own tui-builder or tmux sessions open. Run cleanup after failed attempts too. A stranded session keeps its process alive (the pane sleeps after exit so it can be read). Delete evidence (`rm -rf /tmp/verify-tui-builder/$VTB_RUN`) only when the user no longer needs it.

## Isolation and limits

- Separate `VTB_RUN` values never share binaries, socket or evidence, so parallel agents are safe. The same `VTB_RUN` from two agents is not, so pick a unique one.
- Many examples need the outside world, and that is not a failure of the change: every `http_*` / `graphql_*` / `stream_websocket` / `stream_l1` example needs the network, `*github*` needs a token, `kube*` needs a cluster, and `action_http_argocd` needs ArgoCD. Offline examples (no URL or cluster CLI in their sources): `file_fixture`, `exec_local` (runs `git log` here), `multi`, `action_prompts`, `marking`, `list`, `table`, `table_columns`, `span_table`, `tree`, `tabs`, `layout`, `inspector`, `textview`, `logview`, `stream_exec`, `menu`, `inputs`, `themes`, `colors`, `chrome`, `demo`, `metrics`, `merge_sources`, `on_cursor_fs`. If a journey needs the network and it is down, report it as not verified with the reason. Don't swap in a different journey.
- `app.prompts:` configs (`prompts_boot.yaml`) show a form before the main TUI starts, so wait for the prompt label first.
