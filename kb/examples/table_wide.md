---
type: Example Config
title: table_wide.yaml
description: a table wider than the terminal, to exercise the
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/table_wide.yaml
tags:
- example
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-table-wide-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/table_wide.yaml
  title: 'tui-builder: examples/table_wide.yaml @ v0.10.0'
---

# table_wide.yaml

a table wider than the terminal, to exercise the

It declares components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/table_wide.yaml`, or inspect its data layer with `wrangl examples/table_wide.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
table_wide.yaml — a table wider than the terminal, to exercise the
table's horizontal scroll.

Keys when focused (in addition to the usual j/k, g/G, /, [/]/s):
  ← / → / h / l        scroll by HScrollStep cells
  shift+← / shift+→    snap viewport to previous / next column boundary
  0 / home             jump to the leftmost edge
  $ / end              jump to the rightmost edge

The thin bottom row inside the pane is the horizontal scrollbar
(theme.Table() enables it by default).
```

## Config

```yaml
# table_wide.yaml — a table wider than the terminal, to exercise the
# table's horizontal scroll.
#
# Keys when focused (in addition to the usual j/k, g/G, /, [/]/s):
#   ← / → / h / l        scroll by HScrollStep cells
#   shift+← / shift+→    snap viewport to previous / next column boundary
#   0 / home             jump to the leftmost edge
#   $ / end              jump to the rightmost edge
#
# The thin bottom row inside the pane is the horizontal scrollbar
# (theme.Table() enables it by default).
app:
  surface: filled
  title: Wide Table
  theme: nord

tui:
  components:
    deploys:
      type: table
      title: Deployments
      filterable: true
      initial_sort: {column: Updated, desc: true}
      columns:
        - {title: ID,         width: 8,  sortable: true, sort: number, align: right}
        - {title: Service,    width: 20, sortable: true}
        - {title: Cluster,    width: 18, sortable: true}
        - {title: Namespace,  width: 16, sortable: true}
        - {title: Image,      width: 30, sortable: true}
        - {title: Commit,     width: 12}
        - {title: Replicas,   width: 10, sortable: true, sort: number, align: right}
        - {title: CPU,        width: 8,  sortable: true, sort: si,     align: right}
        - {title: Memory,     width: 10, sortable: true, sort: si,     align: right}
        - {title: Health,     width: 10, align: center}
        - {title: Updated,    width: 12, sortable: true, sort: si,     align: right}
        - {title: Link,       width: 16}
      rows:
        - [101, frontend-web,         gke-prod-us,    web,          "ghcr.io/acme/frontend:1.42",   4f8c2a1, 8,  "1.2",  "512Mi", {value: HEALTHY,    color: green},  "2m",  {label: console, url: "https://console.example.com/d/101"}]
        - [102, frontend-mobile,      gke-prod-us,    web,          "ghcr.io/acme/mobile:1.42",     4f8c2a1, 3,  "600m", "256Mi", {value: HEALTHY,    color: green},  "2m",  {label: console, url: "https://console.example.com/d/102"}]
        - [103, api-gateway,          gke-prod-us,    edge,         "ghcr.io/acme/gateway:3.0.7",   9a1b3e4, 12, "2.4",  "1Gi",   {value: HEALTHY,    color: green},  "12m", {label: console, url: "https://console.example.com/d/103"}]
        - [104, auth-service,         gke-prod-eu,    edge,         "ghcr.io/acme/auth:2.11.3",     c2f0d8a, 6,  "1.0",  "512Mi", {value: DEGRADED,   color: yellow}, "1h",  {label: console, url: "https://console.example.com/d/104"}]
        - [105, search-indexer,       gke-prod-eu,    backend,      "ghcr.io/acme/indexer:0.18.2",  8e5a9c3, 4,  "800m", "2Gi",   {value: HEALTHY,    color: green},  "30m", {label: console, url: "https://console.example.com/d/105"}]
        - [106, recommendations,      gke-prod-eu,    backend,      "ghcr.io/acme/recs:5.4.0",      71d3e0b, 8,  "1.5",  "3Gi",   {value: HEALTHY,    color: green},  "3h",  {label: console, url: "https://console.example.com/d/106"}]
        - [107, billing-worker,       gke-prod-us,    backend,      "ghcr.io/acme/billing:11.0.0",  ee92f3a, 2,  "400m", "256Mi", {value: UNHEALTHY,  color: red},    "4h",  {label: console, url: "https://console.example.com/d/107"}]
        - [108, billing-api,          gke-prod-us,    backend,      "ghcr.io/acme/billing-api:11.0.0", ee92f3a, 4, "1.0", "512Mi", {value: DEGRADED, color: yellow}, "4h",  {label: console, url: "https://console.example.com/d/108"}]
        - [109, metrics-aggregator,   gke-prod-eu,    observability,"ghcr.io/acme/metrics:3.2.1",   12a8c4d, 5,  "1.2",  "1Gi",   {value: HEALTHY,    color: green},  "1d",  {label: console, url: "https://console.example.com/d/109"}]
        - [110, log-shipper,          gke-prod-us,    observability,"ghcr.io/acme/shipper:2.0.5",   12a8c4d, 6,  "300m", "128Mi", {value: HEALTHY,    color: green},  "1d",  {label: console, url: "https://console.example.com/d/110"}]
        - [111, alert-router,         gke-prod-eu,    observability,"ghcr.io/acme/alerts:1.7.0",    aa44b1f, 2,  "200m", "128Mi", {value: HEALTHY,    color: green},  "2d",  {label: console, url: "https://console.example.com/d/111"}]
        - [112, ml-feature-serving,   gke-prod-us,    ml,           "ghcr.io/acme/features:0.9.4",  77b9e6c, 10, "3.5",  "8Gi",   {value: HEALTHY,    color: green},  "5h",  {label: console, url: "https://console.example.com/d/112"}]
        - [113, ml-training,          gke-prod-eu,    ml,           "ghcr.io/acme/training:0.9.4",  77b9e6c, 1,  "8.0",  "32Gi",  {value: PENDING,    color: gray},   "6h",  {label: console, url: "https://console.example.com/d/113"}]
        - [114, payments-processor,   gke-prod-us,    payments,     "ghcr.io/acme/payments:6.3.1",  d8c1a2b, 6,  "1.8",  "768Mi", {value: HEALTHY,    color: green},  "10m", {label: console, url: "https://console.example.com/d/114"}]
        - [115, payments-reconciler,  gke-prod-us,    payments,     "ghcr.io/acme/recon:6.3.1",     d8c1a2b, 2,  "500m", "256Mi", {value: HEALTHY,    color: green},  "10m", {label: console, url: "https://console.example.com/d/115"}]
  screen:
    title: Deployments
    layout:
      component: deploys
```
