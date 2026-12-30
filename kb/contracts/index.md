# Runtime contracts

- [Cadence and readiness](./lifecycle.md) - Two properties of every source, inferred from the config and never written — how it emits over time, and whether it can run without arguments.
- [datasource.AnchoredSource](./anchored-source.md) - A Source walked from an edge item to the items older or newer than a cursor, with no offsets and no total.
- [datasource.Source](./source-interface.md) - The one interface every leaf source and pipeline operator satisfies — Fetch returns the useful value with root applied, Refresh reports the polling interval.
- [datasource.StreamingSource](./streaming-source.md) - A Source that also pushes events through Subscribe, used by websocket sources and by exec or http with follow true.
- [datasource.WindowedSource](./windowed-source.md) - A Source read one slice at a time, with the filter and sort pushed into the request, for sets too big to hold.
