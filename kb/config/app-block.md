---
type: Schema Reference
title: app block
description: Shell settings — title, palette (theme), surface, colours, glyphs, borders, shell keys, mouse, output console, keys, prompts and env.
tags:
- schema
- config
- app
- tui-builder
generated:
  by: pi/claude-opus-5-5
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-docs-reference-app-md
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/docs/reference/app.md
  title: 'tui-builder: docs/reference/app.md @ v0.10.0'
---

# app block

Sub-blocks: [glyphs](/config/app-glyphs.md), [borders](/config/app-borders.md),
[output](/config/app-output.md), [keys](/config/app-keys.md),
[shell keys](/config/shell-keys.md), [prompts](/config/app-prompts.md),
[env](/config/app-env.md). `theme:` picks a [palette](/glossary/palette.md)
and `surface:` a [surface](/glossary/surface.md); both are passed through to
tuilib's [app shell](https://github.com/jsdrews/tuilib/blob/v0.50.0/kb/packages/pkg-app.md).

## Reference

_Excerpt from [docs/reference/app.md](/docs/reference/app.md) § `app` @ v0.10.0._[^tui-builder-docs-reference-app-md]

| Field | Type | Default | Valid on/with | What it does |
|---|---|---|---|---|
| `title` | string | — | — | The terminal window's title, set when the app starts. The breadcrumb shows each screen's own `title:`, and this on a first screen that has none. |
| `version` | string | — | — | Shown on the right of the statusbar. |
| `theme` | string | first built-in | — | The starting palette. The `TUI_BUILDER_THEME` environment variable overrides it for one run; when neither is set, the `theme:` in your own `$XDG_CONFIG_HOME/tuilib/config.yaml` is used. An unknown name falls through to the next of those, then to the first theme. Names: `dark`, `accent`, `light`, `solarized`, `nord`, `dracula`, `gruvbox`, `catppuccin-mocha`, `catppuccin-latte`, `tokyo-night`, `rose-pine`, `rose-pine-dawn`, `one-dark`, `monokai`, `everforest-dark`, `base16-ocean`, `base16-eighties`, `base16-railscasts`, `base16-tomorrow-night`. |
| `surface` | string | `filled` | — | The starting surface: how every pane's edge and body are drawn, independent of the palette. `filled` (solid cards), `outlined` (line borders, no fill), `banded` (a card under a coloured header band), `elevated` (a card with a drop shadow) or `accented` (a bar down the left edge). The `TUI_BUILDER_SURFACE` environment variable overrides it for one run; when neither is set, the `surface:` in your tuilib config file is used. Filled surfaces need 256 colours (and `filled` / `elevated` block glyphs) and fall back toward `outlined` on a terminal without them. |
| `colors` | string | `auto` | — | The colour depth: `auto` detects it from `TERM` and `COLORTERM`; `truecolor`, `256` or `16` forces it. For a terminal that supports more than it says, which is common inside tmux when `COLORTERM` isn't passed through. Forcing more than the terminal can show draws wrong colours. The `TUI_BUILDER_COLORS` environment variable overrides it for one run. It also decides whether `filled`, `banded` and `elevated` surfaces fall back. |
| `glyphs` | map | — | — | Overrides the single-character marks components draw. See [`app.glyphs`](/docs/reference/app.md#appglyphs). |
| `borders` | map | — | — | Border shapes and how a pane title meets its border. See [`app.borders`](/docs/reference/app.md#appborders). |
| `actions_key` | string | `a` | — | Opens the action menu. `-` turns the menu off, which also turns off right-click targeting and menu shortcuts. No action may bind this key. |
| `theme_key` | string | `t` | — | Cycles through every built-in palette, live. `-` pins the app to `theme:`. No action may bind this key. |
| `surface_key` | string | `T` | — | Cycles through every built-in surface, live, starting from `surface:`. `-` pins the app to `surface:`. No action may bind this key. |
| `output_key` | string | `o` | — | Opens the output console: every statusbar message and everything a subprocess streams, with a badge counting events and a picker for killing running work. `-` disables it. No action may bind this key. |
| `quit_key` | string | `q` | — | Quits from the root screen. `ctrl+c` always quits too. Can be rebound but not turned off. |
| `suspend_key` | string | `ctrl+z` | — | Suspends the app to the shell. `-` turns suspending off. |
| `help_key` | string | `?` | — | Opens the key overlay. Can be rebound but not turned off. |
| `mouse` | string | `click` | — | `click` makes components clickable; `off` leaves the mouse to the terminal, so click-drag selects text without holding shift. |
| `double_click` | duration | your tuilib config's `double_click_ms`, else tuilib's | — | How quickly a second click must follow to count as a double click. |
| `esc_pops` | bool | `true` | — | `esc` goes back one screen. `false` leaves going back to actions. |
| `output` | map | — | — | The output console's scrollback cap and export directory. See [`app.output`](/docs/reference/app.md#appoutput). |
| `actions_title` | string | `Actions` | — | The action menu's title. |
| `action_groups` | list of string | — | — | The order of the action menu's group headings, e.g. `[read, write]`. Groups it doesn't list follow in the order a screen's bindings name them. Each name must be a group some binding falls under (its `group:`, or `read` / `write` by default); a name no binding uses, or one listed twice, is a load error. |
| `form_spacing` | int | `1` | — | Blank lines between fields in action-input forms and boot prompts. |
| `keys` | map | — | — | Remaps navigation keys in every list, table and tree. See [`app.keys`](/docs/reference/app.md#appkeys). |
| `prompts` | list | — | — | A form shown at boot, before any screen renders. See [`app.prompts`](/docs/reference/app.md#appprompts). |
| `env` | list | — | — | Environment variables the config depends on, checked at load. See [`app.env`](/docs/reference/app.md#appenv). |

`glyphs:` and `borders:` apply to every palette, not just the one
`theme:` names: cycling themes changes color, never vocabulary.

[^tui-builder-docs-reference-app-md]: tui-builder: docs/reference/app.md @ v0.10.0
