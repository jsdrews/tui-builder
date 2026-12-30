# verify-cursor-fetch-order

- [verify-cursor-fetch-order](./SKILL.md) - Model-checks (TLA+/TLC) that a tui-builder pane driven by `on_cursor:` or `on_input:` ends up showing the data for the row or input the user is on now, not a row they already left, whatever order the fetches answer in. Use when changing handleCursorChange / startCursorFetch / applyCursorFetch / commitInput in internal/screen, cursorFetchMsg, ParamCache.FetchOrLoad, or how replies reach Update.
