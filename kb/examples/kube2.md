---
type: Example Config
title: kube2.yaml
description: kube2.yaml
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/kube2.yaml
tags:
- example
- exec
- list
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-kube2-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/kube2.yaml
  title: 'tui-builder: examples/kube2.yaml @ v0.10.0'
---

# kube2.yaml

kube2.yaml

It declares data sources of kind [`exec`](/source-kinds/exec.md); components of kind [`list`](/components/list.md).

Run it with `tui-builder examples/kube2.yaml`, or inspect its data layer with `wrangl examples/kube2.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Config

```yaml
app:
  surface: filled
  title: Kubernetes
  theme: nord
data:
  sources:
    clusters:
      type: exec
      command:
        - kubectl
        - config
        - view
        - --output=json
      root: clusters
      pipe:
        - type: filter
          where: "hasPrefix(name, 'kind-')"
        - type: project
          keep:
            name: name
    namespaces:
      type: exec
      parameters:
        cluster:
          type: string
          required: true
          description: Cluster context
      command:
        - kubectl
        - --context=${params.cluster}
        - get
        - namespace
        - --output=json
      root: items
      refresh: 30s
tui:
  components:
    namespaces_list:
      type: list
      title: Namespaces
      filterable: true
      source: namespaces
      item: "metadata.name"
      colors:
        border_active: theme:accent
        selected: theme:accent
      color_rules:
        - {when: "~^kube-", color: gray}
        - {when: default, color: 'theme:accent'}
        - {when: demo, color: green}
    clusters_list:
      type: list
      title: Clusters
      source: clusters
      item: name
  screens:
    namespaces:
      title: Namespaces
      layout: {component: namespaces_list}
    clusters:
      title: Clusters
      layout: {component: clusters_list}
      #actions:
      #  - source: namespaces_list
      #    push:   pods
      #    key:    enter
      #    bind:
      #      namespace: ${selection}
  #initial: namespaces
  initial: clusters
```
