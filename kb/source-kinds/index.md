# Leaf source kinds

- [exec source](./exec.md) - Runs a command and consumes its stdout — any CLI that prints JSON, or with follow true any command that streams lines.
- [Fields shared by leaf sources](./shared-fields.md) - type, parameters, root, format, refresh, poll_hidden, timeout, cache, pipe, extends, unset and resume.
- [file source](./file.md) - Reads a file from disk.
- [http source](./http.md) - Requests a URL and parses the response — REST and JSON APIs, GraphQL, kube proxies, and streamed endpoints with follow true.
- [merge source](./merge.md) - Fetches several sources and concatenates their results into one list, optionally tagging each row with where it came from.
- [static source](./static.md) - Inline data in the YAML with no I/O, for fixtures, lookup tables, offline demos and building a pipeline before pointing it at a real source.
- [websocket source](./websocket.md) - Connects to a WebSocket and emits one event per frame; always streamed.
