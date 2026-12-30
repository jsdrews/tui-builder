# Components

- [activity (row spinners)](./activity.md) - Shows a spinner on the rows being worked on according to the data, re-evaluated on every fetch; the server is the source of truth.
- [Color rules](./color-rules.md) - Ordered matcher/colour pairs; the first match colours the text, and the selected-row background passes through.
- [colors (per-component overrides)](./colors.md) - Overrides individual theme colours on one component; theme:<token> values follow the palette as themes cycle.
- [Common component fields](./common-fields.md) - type, title, source, colors, color_rules, filter and search settings, initial state, marking, activity, on_cursor and on_input.
- [Components](./overview.md) - Panes on a screen, keyed by name under tui.components; each is static, holding YAML content, or bound to a source by name.
- [eventlog component](./eventlog.md) - A timeline of events or lines read in pages from a source too large to hold, each item drawn as the lines of its text.
- [input component](./input.md) - A one-line text field whose committed value other components read as ${input.NAME}.
- [inspector component](./inspector.md) - Label/value pairs for one record, with nested groups that expand.
- [list component](./list.md) - One string per row.
- [logview component](./logview.md) - Lines appended over time, with search and an optional filter mode — the natural target for streaming sources.
- [menu component](./menu.md) - A grouped list of screens to open, for configs with more sections than tabs can hold.
- [Metrics (badge, ratio, bar, spark)](./metrics.md) - metric on a table column or inspector field draws a small inline summary instead of text.
- [on_cursor](./on-cursor.md) - Refetches a component's source whenever another component's cursor moves, binding the driver's focused row into the source's parameters.
- [on_input](./on-input.md) - Refetches a component's source when an input on the same screen commits, binding the input values into the source's parameters.
- [Table columns](./table-columns.md) - title, value, width, flex, alignment, sorting, hidden and distinct columns, color rules, bold and metric.
- [table component](./table.md) - Rows and columns, with sorting, filtering and horizontal scroll.
- [textview component](./textview.md) - One block of text, replaced on each fetch, for help panes, command output and documents.
- [tree component](./tree.md) - A hierarchy with expand and collapse; static trees declare root, source-bound trees build nodes from the data.
