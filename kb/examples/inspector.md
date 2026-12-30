---
type: Example Config
title: inspector.yaml
description: two-column label/value record viewer with nested groups.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/inspector.yaml
tags:
- example
- inspector
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-inspector-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/inspector.yaml
  title: 'tui-builder: examples/inspector.yaml @ v0.10.0'
---

# inspector.yaml

two-column label/value record viewer with nested groups.

It declares components of kind [`inspector`](/components/inspector.md).

Run it with `tui-builder examples/inspector.yaml`, or inspect its data layer with `wrangl examples/inspector.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
inspector.yaml — two-column label/value record viewer with nested groups.

Use for "show me the fields of this thing" — pod specs, REST responses,
any structured record. Children render under their parent with indent +
▸/▾ expand glyphs; sibling labels auto-align so columns read clean.

Keys when focused:
  ↓/j ↑/k          row cursor
  g / G            top / bottom
  ctrl+u / ctrl+d  half page
  space            toggle the cursor row's expand state
  E / C            expand-all / collapse-all
  /                search (esc clears)
  n / N            next / previous match
  \                filter mode — hides non-matching subtrees, keeps ancestors
  ← / →            horizontal scroll long values
```

## Config

```yaml
# inspector.yaml — two-column label/value record viewer with nested groups.
#
# Use for "show me the fields of this thing" — pod specs, REST responses,
# any structured record. Children render under their parent with indent +
# ▸/▾ expand glyphs; sibling labels auto-align so columns read clean.
#
# Keys when focused:
#   ↓/j ↑/k          row cursor
#   g / G            top / bottom
#   ctrl+u / ctrl+d  half page
#   space            toggle the cursor row's expand state
#   E / C            expand-all / collapse-all
#   /                search (esc clears)
#   n / N            next / previous match
#   \                filter mode — hides non-matching subtrees, keeps ancestors
#   ← / →            horizontal scroll long values
app:
  surface: filled
  title: Inspector Demo
  theme: nord

tui:
  components:
    pod:
      type: inspector
      title: pod/nginx-7c64f5d
      filterable: true
      initial_depth: 2
      fields:
        - {label: name,       value: nginx-7c64f5d-abc12}
        - {label: namespace,  value: production}
        - {label: status,     value: Running}
        - {label: node,       value: gke-prod-pool-3-9f2c}
        - label: metadata
          children:
            - {label: uid,             value: 7f2a3c1d-9b4e-4f0a-b9b6-2e7c5a3f4b1c}
            - {label: creationTime,    value: "2026-05-30T08:14:22Z"}
            - label: labels
              children:
                - {label: app,         value: nginx}
                - {label: tier,        value: frontend}
                - {label: environment, value: production}
            - label: annotations
              children:
                - {label: deploy.commit, value: 4f8c2a1}
                - {label: deploy.by,     value: ci-bot@example.com}
        - label: spec
          children:
            - {label: restartPolicy, value: Always}
            - {label: serviceAccount, value: default}
            - label: containers
              children:
                - label: nginx
                  children:
                    - {label: image, value: "nginx:1.25-alpine"}
                    - {label: imagePullPolicy, value: IfNotPresent}
                    - label: resources
                      children:
                        - label: limits
                          children:
                            - {label: cpu,    value: "500m"}
                            - {label: memory, value: "256Mi"}
                        - label: requests
                          children:
                            - {label: cpu,    value: "100m"}
                            - {label: memory, value: "128Mi"}
                    - label: ports
                      children:
                        - {label: "[0].containerPort", value: "80"}
                        - {label: "[0].protocol",      value: TCP}
                - label: log-sidecar
                  children:
                    - {label: image, value: "fluentbit:2.2"}
                    - {label: imagePullPolicy, value: IfNotPresent}
        - label: status.conditions
          children:
            - label: "[0]"
              children:
                - {label: type,   value: Ready}
                - {label: status, value: "True"}
                - {label: lastTransitionTime, value: "2026-05-30T08:14:29Z"}
            - label: "[1]"
              children:
                - {label: type,   value: Initialized}
                - {label: status, value: "True"}
  screen:
    title: Inspector
    layout:
      component: pod
```
