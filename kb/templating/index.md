# Templating, paths and expressions

- [Colour values](./color-values.md) - How colours are written in the schema, including theme:<token> values that follow the palette.
- [Dot-paths](./dot-paths.md) - Paths that walk into parsed data (metadata.name, items.0.status); a missing key gives an empty result rather than an error.
- [Durations](./durations.md) - Go duration strings (250ms, 5s, 1m30s) used by refresh, timeout, ttl, sort_debounce and window.follow_every.
- [Expressions](./expressions.md) - expr-lang expressions used by operators, an action's success, activity.busy_when and window.growing.while.
- [Templating, paths and expressions](./overview.md) - The four small languages in the schema — tokens, dot-paths, expressions and colour values (plus durations).
- [Tokens](./tokens.md) - ${namespace.key} placeholders (env, params, selection, cursor, inputs, body, window, input) resolved at set moments.
