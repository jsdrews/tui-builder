# Config blocks

- [app block](./app-block.md) - Shell settings — title, palette (theme), surface, colours, glyphs, borders, shell keys, mouse, output console, keys, prompts and env.
- [app.borders](./app-borders.md) - Line shapes for the outlined surface (active, inactive, overlay) and slot brackets on every surface.
- [app.env](./app-env.md) - Declares the environment variables a config reads, so a missing one fails at load; values can come from a file or a command.
- [app.glyphs](./app-glyphs.md) - Overrides tuilib's default single-character marks (cursor, mark, expand arrows, scrollbar, sort indicators, …) everywhere.
- [app.keys](./app-keys.md) - Remaps navigation keys in every list, table and tree by binding name; there are no per-component keymaps.
- [app.output](./app-output.md) - Settings for the output console — record limit and export directory.
- [app.prompts](./app-prompts.md) - An ordered list of fields collected in a form before the first screen renders, each written to an environment variable.
- [Config top level](./overview.md) - A config has four top-level blocks — data (read by both binaries), tui (read only by tui-builder), actions (the write side) and app.
- [Layout nodes](./layout-nodes.md) - A node is exactly one of vstack, hstack, zstack or component; stack items carry flex or fixed sizing.
- [Screens](./screens.md) - Named screens with a title, a layout or tabs, and action bindings; each component is placed at most once per screen.
- [Shell keys](./shell-keys.md) - The app-wide keys (quit, help, theme, surface, output, actions, suspend), mouse and double-click settings, and their validation rules.
- [Tabs](./tabs.md) - A screen can hold tabs instead of one layout; each tab is a small screen with a label, layout and actions.
- [tui block](./tui-block.md) - components, plus exactly one of screen or screens (with initial).
