# The http source as a client: transport, sessions, and curl out

Three gaps found while building [`add http`](add-http.md), all of them
in testing an API or MCP server by hand:

1. **Sessions.** A request that depends on an earlier one: log in, then
   reuse the cookie; fetch a CSRF token, then post; MCP `initialize`,
   then `tools/call` with its `Mcp-Session-Id`.
2. **Transport.** Self-signed certificates, client certificates
   (mTLS), a private CA, a proxy per source, and unix sockets (the Docker
   daemon, local agents).
3. **curl out.** `add http` turns curl into a source, but nothing turns
   a source back into curl, so you can't see or replay exactly what a
   source sends.

**Decided, not scheduled:** the answers are in [§5](#5-decisions). It
isn't needed yet; build it when one of the three gaps gets in the way. Terms follow [`CONTEXT.md`](../CONTEXT.md).

## 0. What can be reused

Nothing needs a new dependency.

| Gap | Reused | Why not something bigger |
|---|---|---|
| Transport | Go's `net/http` and `crypto/tls`: `Transport.TLSClientConfig`, `Transport.Proxy` / `http.ProxyURL`, and `Transport.DialContext` over `net.Dialer{}.DialContext("unix", …)` | These are exactly the knobs curl's flags set. A wrapper library would add nothing |
| Session cookies | `net/http/cookiejar`, made with `cookiejar.New(nil)` | The standard jar follows RFC 6265. Without a public-suffix list it lets a host set a cookie for its parent domain, which is harmless for one session against one API, and avoids adding `golang.org/x/net` |
| Session steps | **Our OAuth2 client-credentials code** (`internal/datasource/auth.go`): fetch once, cache by key with an expiry, fetch again on a 401, and redact the value. That is a session with one step. **Our locators** (`header:X`, dot-paths) say where a captured value is | [Hurl](https://hurl.dev) (Rust) and `.http` files (the JetBrains and VS Code REST clients) chain requests with captures. Neither can be embedded in Go, but Hurl's capture model (header, JSON path, cookie) is the one borrowed here |
| curl out | The request the source actually builds (`httpSource.newRequest`: headers, auth and body applied), and `scaffold.ShellJoin` for quoting | [`moul/http2curl`](https://github.com/moul/http2curl) turns an `*http.Request` into curl, but it can't write `$VAR` in place of secrets or match the flag spellings `ParseCurl` reads. Round-tripping needs both, and it's about 80 lines |

## 1. Transport: `tls:`, `proxy:`, `unix_socket:`

New fields on http sources and presets (and on `websocket` where they
apply), merged like other blocks:

```yaml
presets:
  internal:
    type: http
    url: https://api.internal.example
    tls:
      ca: ~/.config/internal/ca.pem       # trust this CA, as well as the system's
      cert: ${env.CLIENT_CERT}            # mTLS: the client certificate and key (PEM files)
      key: ${env.CLIENT_KEY}
      server_name: api.internal.example   # SNI / verification name, for an IP url
      insecure: false                     # true: skip verification (curl -k)
    proxy: http://proxy.example:3128      # or "none" to ignore HTTPS_PROXY
  docker:
    type: http
    url: http://docker/v1.45              # the host is ignored over a socket
    unix_socket: /var/run/docker.sock
```

- **One client per transport.** Sources whose `tls` / `proxy` /
  `unix_socket` are the same share a `*http.Client`, cached by those
  values. A source without them keeps `http.DefaultClient`, so nothing
  changes for existing configs.
- **The OAuth2 token request and websocket upgrades use the source's
  client too.** Today the token fetch always goes through
  `http.DefaultClient`, which would fail against a private CA.
- **`insecure: true`** logs a notice once per source in the output
  console, and is shown in `wrangl --describe`.
- **Paths** in `ca`, `cert` and `key` resolve like `file:` paths:
  relative to the config, with `~` expanded.
- **Load errors:** an unreadable or invalid PEM, `cert` without `key`,
  `unix_socket` on a websocket, or a `proxy` that isn't a URL or `none`.
- **`add http`** then translates `-k` / `--insecure` (with a warning),
  `--cacert`, `-E` / `--cert` (`cert:key`) and `--key`, `-x` / `--proxy`,
  `--noproxy '*'` (as `proxy: none`), and `--unix-socket`. They come out
  of the refused list.

## 2. curl out: `wrangl --curl`

```sh
wrangl --curl app.yaml issues --param repo=cli/cli
# curl -X GET 'https://api.github.com/repos/cli/cli/issues?per_page=50' \
#   -H 'Accept: application/json' -H "Authorization: Bearer $GH_TOKEN"
```

- **It prints the request the source would send**, built by the source
  itself (templates, parameters, query layering, body, auth), without
  sending it. For a window it's the first page; `--offset N` and
  `--search TERM` show another. For a walk it's the first page.
- **Credentials print as the env var they came from**: `$GH_TOKEN`,
  `-u "$API_USER:$API_PASS"`. `AuthSpec` already keeps each secret's
  template as written, which gives the variable's name. A secret with no
  variable behind it (a literal in the config) prints as `…`.
  `--show-secrets` prints the values, for pasting into a tool that can't
  read the environment.
- **The flags are the ones `ParseCurl` reads**, so `wrangl --curl` and
  `add http -- curl …` round-trip. A test checks that for every
  `add http` golden: config → curl → config gives the same source.
- **An OAuth2 source** prints the token request as a first command,
  with `$TOKEN` captured from it, then the request using `$TOKEN`. A
  session (§3) prints each step the same way.
- **Actions:** `--describe-action` gains `--curl` too, printing the
  request an http action would send with the `--param` values given.
- **In the TUI** (follow-up): the output console's entry for a request
  gets `c` to copy it as curl.

## 3. Sessions: `session:`

A session is a short list of requests run before a source's first
request. Values are captured from their responses and sent on the source's
requests as `${session.NAME}`. It's held for the process, shared by every
source on the same preset, and run again when the server says it has
expired.

```yaml
presets:
  mcp:
    type: http
    url: ${env.MCP_URL}
    headers:
      Accept: application/json, text/event-stream
      Mcp-Session-Id: ${session.id}
    session:
      steps:
        - json: {jsonrpc: "2.0", id: 0, method: initialize,
                 params: {protocolVersion: "2025-06-18", capabilities: {},
                          clientInfo: {name: tui-builder, version: "1"}}}
          capture: {id: "header:Mcp-Session-Id"}
        - json: {jsonrpc: "2.0", method: notifications/initialized}
          headers: {Mcp-Session-Id: ${session.id}}
      renew_on: [404]               # MCP: an expired session answers 404
  app:
    type: http
    url: https://app.example.com
    session:
      cookies: true                 # a cookie jar for the session's requests and the sources'
      steps:
        - {url: /login, form: {user: ${env.APP_USER}, pass: ${env.APP_PASS}}}
        - url: /settings
          capture: {csrf: 'regex:name="csrf" value="([^"]+)"'}   # see §5, question 2
      renew_on: [401, 403]
      ttl: 30m
    headers: {X-CSRF-Token: ${session.csrf}}
```

- **A step** is a request: `url` (relative to the preset's, as a
  source's is), `method`, `headers`, `query`, and one of `json:`,
  `form:` or `body:`, all templated as on a source, with
  `${session.NAME}` from earlier steps. Auth, transport and retry come
  from the preset.
- **`capture:`** maps names to locators: a dot-path into the JSON body,
  `header:NAME`, or (new) `cookie:NAME`. A capture that finds nothing
  fails the session with the step and the locator named.
- **`cookies: true`** gives the session a `cookiejar.Jar`, used by its
  steps and by every request of the sources on that preset.
- **When it runs:** before the first request of any source that uses
  it. Concurrent sources wait for one run, as the OAuth2 token does
  today. It's cached by the block's content and the values its steps
  were templated with (§5, question 1).
- **Renewal:** a response with a status in `renew_on` (default
  `[401]`), or a session older than `ttl:`, drops the session and
  re-runs it once, then retries the request once. A second failure is
  the error.
- **Secrets:** captured values are redacted like tokens: never in the
  output console, errors, or `wrangl --describe`. `wrangl --curl`
  prints the steps (§2).
- **`${session.X}`** is valid only in a source, or a preset, that has a
  `session:` itself or extends one that does. Anywhere else it's a load
  error.
- **Actions** on a source with a session use it, so a write after a
  login works.
- **`add http`**: a curl line with `-c` / `--cookie-jar` (the shape of
  a login script) is still refused, since one request can't show a
  session. `--session-from` (a second curl command whose response
  supplies captures) is left out of this plan.

This also gives MCP servers that need `initialize` a way in without a
separate source type: the preset above is the whole of it.

## 4. PRs

1. **Transport** (§1): `tls`, `proxy` and `unix_socket` in `config`,
   validation and merging, the client cache in `datasource`, the token
   request on the same client, websocket `tls` / `proxy`. Tests use an
   `httptest.NewTLSServer`, an mTLS server, a proxy that records what
   passes through it, and a unix-socket server.
2. **`add http` transport flags**: `-k`, `--cacert`, `--cert`, `--key`,
   `-x`, `--noproxy`, `--unix-socket`, and docs.
3. **`wrangl --curl`** (§2): building the request without sending it
   (factored out of `doWith`), printing secrets as env vars,
   `--show-secrets`, windows and walks, and the round-trip test against
   the `add http` goldens.
4. **`--describe-action --curl`**, and OAuth2's token step in `--curl`.
5. **Sessions** (§3): `session:` in `config`, `${session.X}` checking,
   the session cache and renewal in `datasource` (generalising the
   OAuth2 token cache), `cookie:` locators, the jar. Tests: a login and
   cookie server, a CSRF server, and the mock's MCP endpoint made to
   require `initialize` (a mode in `mock/build.py`).
6. **`--curl` for sessions**, the TUI's copy-as-curl (`c` in the output
   console), and docs: `sources.md` (transport, sessions), the CLI
   reference, and `tui-builder-http-testing.md`.

1, 3 and 5 don't depend on each other; 2 needs 1, 4 needs 3, and 6
needs 3 and 5.

## 5. Decisions

Each proposal below was accepted as written.

1. **Where sessions live.** On presets only (shared, the common case),
   or on sources too? *Decided:* both. A source's own `session:`
   replaces its preset's, as any block does. Sessions are cached by the
   block's content and the values it's templated with, not by the
   preset's name, so two sources with the same `session:` of their own
   share one run.
2. **Capturing from HTML.** A CSRF token is usually in a page, not JSON.
   Options: no HTML in this plan (`header:` and `cookie:` cover most
   CSRF setups, which send the token as a cookie), a `regex:` locator
   (`regex:name="csrf" value="([^"]+)"`), or CSS selectors (a new
   dependency). *Decided:* `regex:`, with its first group as the value.
3. **`insecure: true` in a shared config.** Allow it plainly, require
   `${env.X}`, so it's a choice per machine, or refuse it outside
   `localhost`? *Decided:* allow it, with the notice. It's a testing
   tool, and curl allows `-k`.
4. **`--show-secrets`.** Keep it, or always print `$VAR` and `…`?
   *Decided:* keep it, off by default and named plainly.
5. **The MCP protocol version** in the example `initialize`. It's the
   user's to write, not tui-builder's, so there's no default and no
   MCP-specific code.
