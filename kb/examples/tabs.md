---
type: Example Config
title: tabs.yaml
description: a tabbed screen.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tabs.yaml
tags:
- example
- exec
- inspector
- logview
- static
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-tabs-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/tabs.yaml
  title: 'tui-builder: examples/tabs.yaml @ v0.10.0'
---

# tabs.yaml

a tabbed screen.

It declares data sources of kind [`exec`](/source-kinds/exec.md), [`static`](/source-kinds/static.md); components of kind [`inspector`](/components/inspector.md), [`logview`](/components/logview.md), [`table`](/components/table.md); actions of kind [`exec`](/actions/exec-actions.md).

Run it with `tui-builder examples/tabs.yaml`, or inspect its data layer with `wrangl examples/tabs.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
tabs.yaml — a tabbed screen.

`tabs:` replaces `layout:`. Each tab is a small screen of its own —
a label, a layout, actions — shown one at a time under a strip:

  shift+left / shift+right   previous / next tab
  1–9                        jump straight to a tab
  click                      a tab in the strip

Keys go to the active tab: tab / shift+tab move focus inside it, and
its own bindings fire. A hidden tab pauses its polling: the Events
tab's clock stops while you're on Pods, and catches up the moment you
switch back (`poll_hidden: true` on a source keeps it polling while
hidden). The breadcrumb stays "Cluster": switching tabs
isn't moving between screens.
```

## Config

```yaml
# tabs.yaml — a tabbed screen.
#
# `tabs:` replaces `layout:`. Each tab is a small screen of its own —
# a label, a layout, actions — shown one at a time under a strip:
#
#   shift+left / shift+right   previous / next tab
#   1–9                        jump straight to a tab
#   click                      a tab in the strip
#
# Keys go to the active tab: tab / shift+tab move focus inside it, and
# its own bindings fire. A hidden tab pauses its polling: the Events
# tab's clock stops while you're on Pods, and catches up the moment you
# switch back (`poll_hidden: true` on a source keeps it polling while
# hidden). The breadcrumb stays "Cluster": switching tabs
# isn't moving between screens.
app:
  surface: filled
  title: Tabs
  theme: nord

actions:
  describe:
    description: Echo the focused pod
    inputs:
      name: {required: true}
    run: [echo, "pod ${inputs.name}"]

data:
  sources:
    pods:
      type: static
      data:
        - {name: web-7f9c, status: Running, node: node-a}
        - {name: api-5d2b, status: CrashLoopBackOff, node: node-b}
        - {name: db-0, status: Running, node: node-c}
    services:
      type: static
      data:
        - {name: web, type: LoadBalancer, port: 443}
        - {name: api, type: ClusterIP, port: 8080}
    events:
      type: exec
      refresh: 2s
      format: text
      command: [sh, -c, "date '+%H:%M:%S  heartbeat from the Events tab'"]

tui:
  components:
    pods_table:
      type: table
      title: Pods
      source: pods
      columns:
        - {title: Name, value: name, flex: 1}
        - title: Status
          value: status
          color_rules:
            - {when: Running, color: green}
            - {when: "~Crash", color: red}
        - {title: Node, value: node}
    pod_detail:
      type: inspector
      title: First pod
      source: pods
      auto: true
    services_table:
      type: table
      title: Services
      source: services
      columns:
        - {title: Name, value: name, flex: 1}
        - {title: Type, value: type}
        - {title: Port, value: port, align: right}
    events_log:
      type: logview
      title: Events
      source: events

  screen:
    title: Cluster
    initial: Pods
    tabs:
      - label: Pods
        layout:
          hstack:
            - {flex: 2, component: pods_table}
            - {flex: 1, component: pod_detail}
        actions:
          - {key: enter, action: describe, from: pods_table, bind: {name: "${selection}"}, group: read}
      - label: Services
        layout: {component: services_table}
      - label: Events
        layout: {component: events_log}
```
