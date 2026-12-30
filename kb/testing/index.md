# Testing and verification

- [Formal model of cursor-driven fetch ordering](./formal-model.md) - task verify:formal model-checks with TLA+/TLC that an on_cursor or on_input pane ends up showing data for the row the user is on now, whatever order fetches answer in.
- [Real-binary smoke verification](./smoke-verification.md) - task verify:smoke builds the three binaries and drives them in tmux the way a user does, one function per user-facing feature.
- [Testing strategy](./testing-strategy.md) - Pick the lowest-fidelity test that catches the regression — unit tests for sources and build helpers, the app-shell e2e drain loop, tmux smoke journeys, and the TLA+ model.
