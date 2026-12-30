# Source features

- [Anchored windows](./anchored-windows.md) - Windows read by walking from an edge item to the items before or after it, for APIs that can't jump to row N — set window.cursor.
- [auth](./auth.md) - Authenticates every request of an http source (and a websocket's upgrade request) with exactly one scheme — bearer, basic, api_key or oauth2.
- [cache (leaf field)](./leaf-cache.md) - Memoises a leaf's fetches keyed on its bound parameter values, so sweeping a cursor over rows already visited doesn't refetch them.
- [find](./find.md) - Lets / search with n and N ask the source where the next match is, instead of searching only the items loaded.
- [GraphQL requests](./graphql.md) - graphql sends {query, variables} as a JSON POST and treats errors reported on a 200 as errors.
- [growing](./growing.md) - Marks a window as gaining items at its end while a condition on another source holds, polling its newest end every follow_every.
- [Locators](./locators.md) - Where a response-level value (error_path, paginate.next_path, window.total_path) is read from — a body dot-path, a header, or a Link header entry.
- [paginate](./paginate.md) - Walks every page of an http endpoint before returning and concatenates the items, for sets up to a few thousand rows.
- [Presets](./presets.md) - A named, partial leaf under data.presets that sources extend to share settings such as base URL, headers, auth and parameters.
- [resume](./resume.md) - Reconnects a dropped stream from the last line's timestamp, without missing or repeating lines.
- [retry](./retry.md) - Retries a failed http request with backoff; off unless set, and applied per request, including each page and each window fetch.
- [Source parameters](./parameters.md) - Typed inputs a source declares and references as ${params.NAME}; callers pass arguments from push bindings, on_cursor, join lookups or wrangl --param.
- [window](./window.md) - Fetches only the rows a table is showing and fetches again as the user scrolls, filters or sorts, so the server answers filter and sort over the whole set.
- [Window filter rules (filter_ops)](./filter-rules.md) - Declares once how an API filters every field (Django-style name__icontains, year__gte), instead of listing each filter.
