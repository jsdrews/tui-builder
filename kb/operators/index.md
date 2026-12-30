# Pipeline operators

- [cache operator](./cache.md) - Holds one snapshot of an upstream entry for a TTL, so several consumers within the window cause one fetch; errors aren't cached.
- [compose operator](./compose.md) - Bundles several entries into one object, one key per entry, fetched in parallel.
- [derive operator](./derive.md) - Copies each item and adds the computed fields; every original field survives.
- [Fields shared by operators](./shared-fields.md) - type, from, parameters and pipe.
- [filter operator](./filter.md) - Keeps items for which the where expression is true; on a stream, drops events that don't match.
- [join operator](./join.md) - For each driver row, runs lookup sources with parameters computed from the row and attaches the results, in parallel and cached by parameter values.
- [Operator parameters](./operator-parameters.md) - Operators declare their own typed parameters, visible in their expressions as params.NAME and not forwarded upstream.
- [passthrough operator](./passthrough.md) - Delegates unchanged; a stable public name in front of an entry you expect to swap, and the carrier for a pipe chain.
- [pipe chains](./pipe.md) - An inline chain of single-input stages on an entry, which ExpandSourcesPipe desugars into hidden named pipelines.
- [Pipelines and operators](./overview.md) - Operator entries live in the same data.sources map as leaves and transform one or more upstream entries; components and wrangl address them by name exactly like leaves.
- [project operator](./project.md) - Rebuilds each item with only the keys in keep, where each value is an expression, so one entry can rename, flatten and compute.
- [sort operator](./sort.md) - Reorders a list by a key expression, stable on ties, with typed comparison rules.
- [union operator](./union.md) - Concatenates several entries' lists into one, tagging each row with where it came from; children can be operators as well as leaves.
