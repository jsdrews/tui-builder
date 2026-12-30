# Actions

- [Action fields](./action-fields.md) - type, description, inputs, run or request fields, extends, timeout, push, success/message/error_message, multi, exclusive and claim.
- [Action inputs](./inputs.md) - Typed slots an action needs filled, by its binding or in a generated form; boot prompts share the vocabulary.
- [Actions](./overview.md) - The write side — named units of work in the top-level actions map, kept out of data.sources because sources are re-fetched on a timer and on r.
- [Actions extending presets](./extending-presets.md) - An http action can extend the same preset its API's sources do, so reads and writes share one base URL and one auth.
- [Binding confirm](./confirm.md) - A confirm message (or map with a default button) shown before an action runs.
- [Bindings](./bindings.md) - A screen's actions list ties registry actions (or inline ones) to keys and to focused or marked rows.
- [Claims](./claims.md) - An action's claim makes the targeted rows spin as soon as it runs, covering the gap until the next poll reports them busy.
- [exec actions](./exec-actions.md) - The default action kind — runs an argv (no shell unless you write sh -c) and succeeds on exit code 0.
- [http actions](./http-actions.md) - An action that sends a request to url and succeeds on a status below 400.
- [push actions](./push-actions.md) - Opens another screen from tui.screens, carrying the focused row along; navigation, so no inputs, output or exclusivity.
- [Reserved keys in the action menu](./reserved-keys.md) - Keys a binding can't use as a shortcut because the action menu or shell handles them first.
