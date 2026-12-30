---
type: Changelog
title: Changelog
description: 'Every change a config author or CLI user can see is recorded here, newest first: the YAML schema, how a config draws and behaves, and the `tui-builder` and `wrangl` command lines.'
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/CHANGELOG.md
tags:
- docs
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-changelog-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/CHANGELOG.md
  title: 'tui-builder: CHANGELOG.md @ v0.10.0'
x-okfgen-repo-path: CHANGELOG.md
---

# Changelog

Every change a config author or CLI user can see is recorded here, newest
first: the YAML schema, how a config draws and behaves, and the
`tui-builder` and `wrangl` command lines.

## Upgrading

To move from one version to another, read every section above the version
you are on, up to the one you are going to, oldest first. Apply each
**Breaking** entry's migration; each gives the config before and after.
**Added**, **Changed** and **Fixed** entries need no action.

## Writing entries

Add entries under `## Unreleased` in the same change that makes them. Never
write a version heading by hand: the release picks the version.

| Section | For |
|---|---|
| `### Breaking` | anything that makes a user change a config or a command: a removed or renamed field, a new default they have to opt out of |
| `### Deprecated` | an old field or flag kept working beside its replacement |
| `### Added` | new fields, source kinds, operators, components or flags |
| `### Changed` | a behavior change that needs no config change |
| `### Fixed` | a bug fix |

Each Breaking change gets a `####` heading of its own and a `**Migration:**`
block with the config before and after.

## Unreleased

### Breaking

#### The default surface is `filled`, not `outlined`

A config that sets no `app.surface:` (and has none from
`TUI_BUILDER_SURFACE` or the tuilib config file) now draws solid cards
instead of line borders, matching tuilib's default. On a terminal that
can't draw it, it falls back toward `outlined` as before. `T` now cycles
filled, outlined, banded, elevated, accented.

**Migration:** to keep line borders, name the surface:

```yaml
# before
app:
  title: My app
# after
app:
  title: My app
  surface: outlined
```

### Changed

- Action-input forms and boot prompts (`app.prompts:`) are drawn as one
  card: each field a label over its value, the submit and Cancel buttons,
  and a line of key hints. The card fits its fields, so nothing is cut off
  however many inputs an action asks for.
- Enter on a form's last field submits it. It used to move to the submit
  button, and a second Enter submitted. A second Enter now reaches the
  action's confirm, which starts on No, and cancels it.
- `required: true` on a select input or prompt: nothing is chosen until
  the user reaches the field, which then chooses the first option. It used
  to start with nothing highlighted until an arrow key picked one.
- `app.form_spacing` defaults to 1 blank line between fields, not 0.
- Claims with `until: status` and `settle:` above 0: with the component's
  `activity.revision:` set, a request whose status ends where it began
  ends one poll later than before. A poll issued before the action can no
  longer end its claim early and stop the spinner while the request is
  still open.

### Fixed

- The confirm modal on `filled`, `banded`, `elevated` and `accented`
  surfaces: a message long enough to wrap pushed the Yes / No buttons out
  of view. It is now sized to the surface's own edges.
