# Architecture rules

- [Rule 1: YAML is the API. Don't add Go for what YAML can express](./rule-1-yaml-is-the-api-don-t-add.md) - YAML is the API.
- [Rule 2: tui-builder code is a thin wrapper. Trust tuilib for behavior](./rule-2-tui-builder-code-is-a-thin-wrapper.md) - tui-builder code is a thin wrapper.
- [Rule 3: The `Source` interface is the universal contract. Don't extend it lightly](./rule-3-the-source-interface-is-the-universal-contract.md) - The `Source` interface is the universal contract.
- [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](./rule-3a-the-data-layer-tui-layer-boundary-is.md) - The data-layer / TUI-layer boundary is enforced in CI.
- [Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it](./rule-3b-env-resolution-lives-in-the-data-layer.md) - `${env.*}` resolution lives in the data layer, and each entry point calls it.
- [Rule 4: Selection substitution happens at push time, not fetch time](./rule-4-selection-substitution-happens-at-push-time-not.md) - Selection substitution happens at push time, not fetch time.
- [Rule 5: Always strip ANSI when capturing selection](./rule-5-always-strip-ansi-when-capturing-selection.md) - Always strip ANSI when capturing selection.
- [Rule 6: Modals are state in `Model`, rendered via `ZStack` in `Layout()`](./rule-6-modals-are-state-in-model-rendered-via.md) - Modals are state in `Model`, rendered via `ZStack` in `Layout()`.
- [Rule 7: Keep examples runnable without external setup where possible](./rule-7-keep-examples-runnable-without-external-setup-where.md) - Keep examples runnable without external setup where possible.
- [Rule 8: Comment WHY, not WHAT](./rule-8-comment-why-not-what.md) - Comment WHY, not WHAT.
