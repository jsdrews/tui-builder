---
type: Agent Skill Reference
title: Tables from a source
description: A table component bound to a data source shows one row per item, with columns plucked by `value:` paths.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/table-source.md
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
- id: tui-builder-cursor-skills-verify-tui-builder-features-table-source-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/table-source.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/features/table-source.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/features/table-source.md
---

# Tables from a source

A table component bound to a data source shows one row per item, with columns plucked by `value:` paths. The user can filter rows, change the sort column and direction, and see the data update when the source re-fetches, either on its `refresh:` timer or when they press `r`.

## Sub-features

- `table-render`: rows from `examples/fixtures/people.json` appear with the configured columns and `initial_sort`.
- `table-filter`: `/` filters rows by text, `Enter` keeps the filter, `Escape` clears it.
- `table-sort`: `]` / `[` move the sort column, `s` flips the direction, and the header arrow follows.
- `table-refresh-timer`: with `refresh:` set, an edit to the file shows up without any key.
- `table-refresh-manual`: without `refresh:`, `r` re-reads the file.

## How to get to it (user POV)

- `tui-builder examples/file_fixture.yaml`
- From `example-launcher`, pick `file_fixture`.
- Any config whose `tui.components.<x>.type: table` has a `source:`.

## Driving it with vtb

Preconditions:

- Baseline from the index. For the refresh journeys, a scratch copy of the fixture (never edit `examples/fixtures/people.json`):

  ```sh
  S=$($V dir scratch); cp examples/fixtures/people.json $S/people.json
  sed -e "s#./examples/fixtures/people.json#$S/people.json#" -e 's/refresh: 5s/refresh: 1s/' \
      examples/file_fixture.yaml > $S/fixture.yaml; $V keep $S/fixture.yaml
  ```

- **Render.** Run `$V start tbl -- tui-builder examples/file_fixture.yaml; $V wait tbl 'Margaret Hamilton'; $V snap tbl render`. The header reads `Name ▲ │ Role │ Team │ Joined`, the first row is `Ada Lovelace` / `Engineer` / `Platform` / `2024-01-15`, and the bottom border shows `8 / 8`.
- **Filter.** Run `$V keys tbl /; $V type tbl Plat; $V wait tbl '/ Plat'; $V snap tbl filtered`. Exactly three rows remain (Ada Lovelace, Alan Turing, Donald Knuth), and the border shows `3 / 3`.
- **Clear filter.** Run `$V keys tbl Escape; $V wait tbl ' 8 / 8'; $V snap tbl unfiltered`. The filter line is a bare `/`, and all eight rows are back.
- **Sort column.** Run `$V keys tbl ']'; $V wait tbl 'Role ▲'; $V snap tbl sort-role`. The first row is `Donald Knuth │ Architect`.
- **Sort direction.** Run `$V keys tbl s; $V wait tbl 'Role ▼'; $V snap tbl sort-role-desc`. The first row is `Barbara Liskov │ Researcher`.
- **Timer refresh.** Run `$V start tblr -- tui-builder $S/fixture.yaml; $V wait tblr 'Ada Lovelace'; $V snap tblr before-edit`, then `perl -pi -e 's/Ada Lovelace/Ada King/' $S/people.json; $V wait tblr 'Ada King' 5; $V snap tblr after-edit`. The row changes with no keypress.
- **Manual refresh.** Delete the `refresh:` line from `$S/fixture.yaml`, then start a fresh session and wait for the current name. Edit the JSON again and `sleep 2`. Confirm the old name is still shown, which proves nothing polls. Then run `$V keys <s> r`, `wait` for the new name, and `snap`.
- **Quit.** Run `$V keys tbl q; $V exit tbl`, which prints `0`.

Automated in `verify/smoke` as `table`.

## Gotchas

- The fixture path in `file_fixture.yaml` is relative to the cwd, not the config. `vtb start` runs from the repo root, but a scratch config in another directory needs an absolute `path:`.
- `refresh: 5s` in the example is slow to wait on. Use the scratch copy at `1s` for timer proofs.
- Edit fixtures with `perl -pi -e`, not `sed -i`. `sed -i` takes different arguments on macOS and Linux.
- Keys sent while the filter field has focus are typed into it. Press `Enter` or `Escape` before `]`, `s`, `r` or `q`.
- Sort and filter state survive a theme cycle (`t`), because the component rebuild preserves them. If a proof cycles themes, re-snap and check that the state held.
