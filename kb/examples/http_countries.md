---
type: Example Config
title: http_countries.yaml
description: table driven by public JSON over HTTP.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_countries.yaml
tags:
- example
- http
- passthrough
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-http-countries-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_countries.yaml
  title: 'tui-builder: examples/http_countries.yaml @ v0.10.0'
---

# http_countries.yaml

table driven by public JSON over HTTP.

It declares data sources of kind [`http`](/source-kinds/http.md), [`passthrough`](/operators/passthrough.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/http_countries.yaml`, or inspect its data layer with `wrangl examples/http_countries.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
http_countries.yaml — table driven by public JSON over HTTP.

The data is the mledoze/countries dataset (the one restcountries.com was
built from), fetched from GitHub. It needs no account or API key, which
restcountries.com itself now does.

Lifecycle:
  - On screen activate, every bound source fetches once.
  - While in flight, the pane shows a centered spinner.
  - Errors surface in the statusbar (red); successful payload SetRows's
    the table in place.
  - `r` re-fetches every source on this screen (suppressed while a
    filter is engaged so 'r' typed into search isn't hijacked).
  - `refresh:` on a source schedules polling — this example polls every
    5 minutes (GitHub caches the file for 5 minutes anyway). The dataset
    rarely changes; the point is that cursor, filter and sort survive
    each refresh.

Mapping syntax:
  data_sources.countries.url           where to fetch
  data_sources.countries.refresh       polling cadence (omit for fetch-once)
  data_sources.countries.root          dot-path into the response that
                                       identifies the iterable root (empty
                                       when the response itself is an array)
  components.countries.source          name of the data source
  components.countries.columns[].value dot-path per cell, evaluated per
                                       element of the iterable root
```

## Config

```yaml
# http_countries.yaml — table driven by public JSON over HTTP.
#
# The data is the mledoze/countries dataset (the one restcountries.com was
# built from), fetched from GitHub. It needs no account or API key, which
# restcountries.com itself now does.
#
# Lifecycle:
#   - On screen activate, every bound source fetches once.
#   - While in flight, the pane shows a centered spinner.
#   - Errors surface in the statusbar (red); successful payload SetRows's
#     the table in place.
#   - `r` re-fetches every source on this screen (suppressed while a
#     filter is engaged so 'r' typed into search isn't hijacked).
#   - `refresh:` on a source schedules polling — this example polls every
#     5 minutes (GitHub caches the file for 5 minutes anyway). The dataset
#     rarely changes; the point is that cursor, filter and sort survive
#     each refresh.
#
# Mapping syntax:
#   data_sources.countries.url           where to fetch
#   data_sources.countries.refresh       polling cadence (omit for fetch-once)
#   data_sources.countries.root          dot-path into the response that
#                                        identifies the iterable root (empty
#                                        when the response itself is an array)
#   components.countries.source          name of the data source
#   components.countries.columns[].value dot-path per cell, evaluated per
#                                        element of the iterable root
app:
  surface: filled
  title: Countries
  theme: nord
data:
  sources:
    countries:
      type: http
      url: https://raw.githubusercontent.com/mledoze/countries/master/countries.json
      refresh: 5m
      timeout: 15s
    all_countries:
      type: passthrough
      from: countries
tui:
  components:
    countries:
      type: table
      title: Countries
      filterable: true
      columns:
        - {title: Code, width: 6, sortable: true, value: cca2}
        - {title: Name, width: 26, sortable: true, value: name.common}
        - {title: Region, width: 16, sortable: true, value: region}
        - {title: Capital, width: 22, sortable: true, value: capital.0}
        - {title: Area km², width: 14, sortable: true, sort: number, align: right, value: area}
      source: all_countries
  screen:
    title: Countries
    layout:
      component: countries
```
