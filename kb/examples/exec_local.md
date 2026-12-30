---
type: Example Config
title: exec_local.yaml
description: data source that runs a subprocess and parses its
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/exec_local.yaml
tags:
- example
- exec
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-exec-local-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/exec_local.yaml
  title: 'tui-builder: examples/exec_local.yaml @ v0.10.0'
---

# exec_local.yaml

data source that runs a subprocess and parses its

It declares data sources of kind [`exec`](/source-kinds/exec.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/exec_local.yaml`, or inspect its data layer with `wrangl examples/exec_local.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
exec_local.yaml — data source that runs a subprocess and parses its
stdout as JSON. Same component-binding language as http; just a
different way to acquire the bytes.

Try it: every CLI you have that emits JSON becomes a tui-builder
source. `kubectl get … -o json`, `gh api`, `aws … --output json`,
`terraform output -json`, custom scripts, whatever.

This example calls `git log` once on screen activate to render the
repo's last 20 commits — no network, no auth, works in this repo.
```

## Config

```yaml
# exec_local.yaml — data source that runs a subprocess and parses its
# stdout as JSON. Same component-binding language as http; just a
# different way to acquire the bytes.
#
# Try it: every CLI you have that emits JSON becomes a tui-builder
# source. `kubectl get … -o json`, `gh api`, `aws … --output json`,
# `terraform output -json`, custom scripts, whatever.
#
# This example calls `git log` once on screen activate to render the
# repo's last 20 commits — no network, no auth, works in this repo.
app:
  surface: filled
  title: Recent commits (exec)
  theme: nord

data:
  sources:
    commits:
      type: exec
      # The format the YAML schema cares about: an argv list. First entry
      # is the binary (PATH-searched); the rest are passed as-is. No
      # shell — quoting / globbing happens here, not in /bin/sh.
      command:
        - sh
        - -c
        - >
          git log -n 20 --pretty=format:'%H%x09%h%x09%an%x09%ae%x09%aI%x09%s'
          | awk -F'\t' 'BEGIN{print "["} NR>1{print ","} {gsub(/"/, "\\\"", $6); printf "{\"hash\":\"%s\",\"short\":\"%s\",\"author\":\"%s\",\"email\":\"%s\",\"date\":\"%s\",\"subject\":\"%s\"}", $1,$2,$3,$4,$5,$6} END{print "]"}'
      # Optional: extra env on top of the inherited process env.
      # env:
      #   GIT_PAGER: cat
      timeout: 10s

tui:
      # No refresh: one fetch on screen entry. Press `r` to re-run.

  components:
    commits_table:
      type: table
      title: Recent commits
      filterable: true
      source: commits
      initial_sort: {column: Date, desc: true}
      columns:
        - {title: SHA,     width: 9,  value: short}
        - {title: Date,    width: 22, sortable: true, value: date}
        - {title: Author,  width: 22, sortable: true, value: author}
        - {title: Subject, width: 60, value: subject}
  screen:
    title: Commits
    layout:
      component: commits_table
```
