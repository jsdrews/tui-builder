# Playbooks

- [Add a new component type](./add-component-type.md) - Schema, build helper, layout wrapper, the four screen fan-out points, data binding, example and docs — in that order.
- [Add a new data source type](./add-data-source-type.md) - One new file in internal/datasource plus a validator and a dispatch case — no screen, binding or build changes.
- [Add a new pipeline operator](./add-pipeline-operator.md) - Schema on cfg.Source, an operator file in internal/pipeline, a Build case, expressions, fake-source tests and docs; wrangl needs nothing.
- [Trace a YAML field to the screen](./trace-yaml-field-to-pixels.md) - The ten steps from config.Load to tuilib rendering, and how to debug a value that isn't appearing.
