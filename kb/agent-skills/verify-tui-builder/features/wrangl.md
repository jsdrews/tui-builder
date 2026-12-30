---
type: Agent Skill Reference
title: wrangl data CLI
description: '`wrangl` runs only the data layer of a config.'
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/wrangl.md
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
- id: tui-builder-cursor-skills-verify-tui-builder-features-wrangl-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/.cursor/skills/verify-tui-builder/features/wrangl.md
  title: 'tui-builder: .cursor/skills/verify-tui-builder/features/wrangl.md @ v0.10.0'
x-okfgen-repo-path: .cursor/skills/verify-tui-builder/features/wrangl.md
---

# wrangl data CLI

`wrangl` runs only the data layer of a config. With no name it lists every source and pipeline. With a name it prints that target's value as JSON (NDJSON for streams). It can also list actions and dry-run one with bound inputs. It is the same data the TUI binds to, so it is the cheapest proof for a source or pipeline change.

## Sub-features

- `wrangl-list`: `--list` prints `NAME / KIND / LIFECYCLE / UPSTREAM`, with `needs params` on parameterised entries.
- `wrangl-emit`: `wrangl <cfg> <name>` prints the value after `root:` and every operator are applied.
- `wrangl-pretty`: `--pretty` indents one-shot JSON.
- `wrangl-stream`: `--limit N` / `--for D` cap a streaming source's NDJSON.
- `wrangl-params`: `--param k=v` binds source or operator parameters.
- `wrangl-actions`: `--list-actions` and `--describe-action <name> --param …` show the resolved argv or request without running it.
- `wrangl-stdin`: `-` reads the config from stdin.

## How to get to it (user POV)

- `wrangl <config.yaml> [name] [flags]`, or `task wrangl -- <args>`.

## Driving it with vtb

Preconditions:

- Baseline from the index. `filter_demo.yaml` and `params_demo.yaml` need the network (jsonplaceholder). `file_fixture.yaml` and `stream_exec.yaml` do not.

- **Emit a file source.** Run `$V run emit -- wrangl examples/file_fixture.yaml fixture`. It exits `0`, and stdout is a JSON array of 8 objects with `name`, `role`, `team`, `joined`, starting with `Ada Lovelace`. It is the array under `people`, not the wrapper object, which proves `root:` is applied inside the source.
- **Inventory.** Run `$V run list -- wrangl --list examples/filter_demo.yaml`. It exits `0`. There is a row `biz_users  pipeline / filter  one-shot  users`, and `user_posts` shows `one-shot · needs params`. This step parses the config but fetches nothing, so it works offline.
- **Stream cap.** Run `$V run stream -- wrangl --limit 3 examples/stream_exec.yaml ticker`, which is offline and takes about 3s. It exits `0`, and stdout has exactly 3 lines: `"HH:MM:SS tick 1"` through `tick 3`.
- **Action dry run.** Run `$V run actions -- wrangl --list-actions examples/action_prompts.yaml` (lists `order`, `request`, `taste`), then `$V run dry -- wrangl --describe-action examples/action_prompts.yaml order --param fruit=Apple --param amount=2`. The `DRY RUN` section shows `sh -c echo "ordered: 2 × Apple, priority=normal, gift=false"`.
- **Stdin.** Run `$V run stdin -- sh -c 'wrangl - fixture < examples/file_fixture.yaml'`. Stdout matches the **Emit** step. Relative `path:` values resolve against the cwd, so run it from the repo root.

Automated in `verify/smoke` as `wrangl`.

## Gotchas

- **Observed at f799607, tracked in [#142](https://github.com/jsdrews/tui-builder/issues/142):** leaving out a `required: true` param does *not* error. `wrangl examples/params_demo.yaml posts_by_user` exits `0`, prints `[]` and writes nothing to stderr, because the URL is fetched with an empty `${params.user_id}`. Don't take an empty result as proof that a parameterised journey works. Always pass `--param`, and check the values in the rows.
- `--list` output is column-aligned text, not JSON. Assert on whole rows.
- Network-backed targets (`filter_demo`, `params_demo`, `http_*`) fail offline with an http error on stderr. Report them as not verified, not as passing.
- `wrangl` is linked without any TUI package (enforced by `scripts/check-data-layer-boundary.sh`). A behavior that differs between `wrangl` and the TUI for the same config is a bug worth reporting, as with the old `${env.*}` divergence.
