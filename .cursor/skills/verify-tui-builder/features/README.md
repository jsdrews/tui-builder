# tui-builder verification map

This directory is the maintained source for verifying tui-builder's user-facing behavior. Read this index before driving, then use the matching feature file as the recipe. Every command below assumes `V=verify/vtb`, a unique `VTB_RUN`, and the repo root as cwd.

## Baseline preconditions

- `$V build` has run for this `VTB_RUN`, and `$V doctor` prints `doctor: OK`.
- Every TUI runs in a session this run started (`$V start <name> -- …`). Never drive the user's own terminal or another run's socket.
- `examples/` and `examples/fixtures/` are unmodified (`git status examples` is clean). Mutating journeys copy fixtures into `$($V dir scratch)` first.

## Driving conventions

- Start each recipe in a fresh session. Name sessions after the feature (`tbl`, `nav`, `act`).
- After every action, `wait` for the text that proves it landed, never a bare `sleep`. The TUI redraws asynchronously.
- Type field text with `$V type`. Use `$V keys` only for named keys and single-key commands. A literal `q` sent while a filter or form field has focus is typed, not a quit.
- Non-interactive commands (`wrangl`, `tui-builder init`) go through `$V run <label> -- …`.

## Proof and skip reporting

- TUI proof: a `snap` before the action, a `snap` after it, and the exit code from `$V exit` once quit.
- CLI proof: the saved `.cmd` / `.stdout` / `.stderr` from `$V run`, with the asserted values quoted in the report.
- Side effects (files written, commands run) are checked outside the TUI, not inferred from the statusbar.
- Report every snap or run file by its path under `evidence/`, together with the feature ID it proves.
- Network-dependent journeys that can't reach the network are reported as **not verified**, with the command and error. Don't report another entry point in their place.

## Feature entry contract

Each feature file has an H1, a one-paragraph description, then exactly these H2s in order: `Sub-features`, `How to get to it (user POV)`, `Driving it with vtb` (starts with `Preconditions:`), `Gotchas`.

## Features

Each feature below is also a function in `verify/smoke` (named in its file), which `task verify:smoke` and CI run. Keep each recipe and its function in step.


- [Tables from a source](./table-source.md): a file source bound to a table, with render, filter, sort, and auto/manual refresh.
- [Multi-screen drilldown](./multi-screen.md): push screens with `enter`, `${selection}` substitution, breadcrumb, and `esc` pop.
- [Actions](./actions.md): input forms, confirm, dispatch, the output console, and real side effects.
- [wrangl data CLI](./wrangl.md): inventory, emitting sources and pipelines as JSON, params, and action dry runs.
- [Example launcher](./example-launcher.md): browse `examples/`, open one, and return.
