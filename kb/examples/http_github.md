---
type: Example Config
title: http_github.yaml
description: multi-screen drilldown over GitHub's public REST API.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_github.yaml
tags:
- example
- inspector
- list
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-http-github-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/http_github.yaml
  title: 'tui-builder: examples/http_github.yaml @ v0.10.0'
---

# http_github.yaml

multi-screen drilldown over GitHub's public REST API.

It declares components of kind [`inspector`](/components/inspector.md), [`list`](/components/list.md), [`table`](/components/table.md).

Run it with `tui-builder examples/http_github.yaml`, or inspect its data layer with `wrangl examples/http_github.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
http_github.yaml — multi-screen drilldown over GitHub's public REST API.

Flow:
  users (static list)  ──enter──▶  repos table (HTTP)  ──enter──▶  repo detail (HTTP)

Each push captures the parent selection and substitutes it into the
child's data source URL — the level-2 source fetches
/users/${selection}/repos, the level-3 source fetches
/repos/${selection.Repo}.

Both sources share GitHub's base URL, Accept header, timeout and poll
interval through the `github` preset; each adds only its own path.

Polling is set to 5m so re-pushing the same screen reuses cached data
initially (each new push is a fresh fetch anyway). Press `r` to refresh
the current screen on demand.
```

## Config

```yaml
# http_github.yaml — multi-screen drilldown over GitHub's public REST API.
#
# Flow:
#   users (static list)  ──enter──▶  repos table (HTTP)  ──enter──▶  repo detail (HTTP)
#
# Each push captures the parent selection and substitutes it into the
# child's data source URL — the level-2 source fetches
# /users/${selection}/repos, the level-3 source fetches
# /repos/${selection.Repo}.
#
# Both sources share GitHub's base URL, Accept header, timeout and poll
# interval through the `github` preset; each adds only its own path.
#
# Polling is set to 5m so re-pushing the same screen reuses cached data
# initially (each new push is a fresh fetch anyway). Press `r` to refresh
# the current screen on demand.
app:
  surface: filled
  title: GitHub Explorer
  theme: nord

data:
  presets:
    github:
      type: http
      url: https://api.github.com
      refresh: 5m
      timeout: 15s
      headers:
        Accept: application/vnd.github+json
  sources:
    repos:
      extends: github
      url: /users/${selection}/repos?sort=updated&per_page=50
    repo_detail:
      extends: github
      url: /repos/${selection.Repo}

tui:
  components:
    users:
      type: list
      title: GitHub users
      filterable: true
      items:
        - torvalds
        - golang
        - charmbracelet
        - jsdrews
        - kubernetes
        - hashicorp

    repos_table:
      type: table
      title: ${selection}'s repos
      filterable: true
      source: repos
      initial_sort: {column: Stars, desc: true}
      columns:
        - {title: Repo,        width: 32, sortable: true, value: full_name}
        - {title: Language,    width: 14, sortable: true, value: language}
        - {title: Stars,       width: 8,  sortable: true, sort: number, align: right, value: stargazers_count}
        - {title: Forks,       width: 8,  sortable: true, sort: number, align: right, value: forks_count}
        - {title: Updated,     width: 22, sortable: true, value: updated_at}
        - {title: Description, width: 40, value: description}

    repo_inspector:
      type: inspector
      title: ${selection.Repo}
      filterable: true
      initial_depth: 2
      source: repo_detail
      fields:
        - {label: Full name,  path: full_name}
        - {label: Description, path: description}
        - {label: Homepage,   path: homepage}
        - {label: Language,   path: language}
        - {label: License,    path: "license.spdx_id"}
        - {label: Default branch, path: default_branch}
        - label: Stats
          children:
            - {label: Stars,       path: stargazers_count}
            - {label: Watchers,    path: subscribers_count}
            - {label: Forks,       path: forks_count}
            - {label: Open issues, path: open_issues_count}
            - {label: Size (KB),   path: size}
        - label: Timestamps
          children:
            - {label: Created,  path: created_at}
            - {label: Updated,  path: updated_at}
            - {label: Pushed,   path: pushed_at}
        - label: Owner
          children:
            - {label: Login,    path: "owner.login"}
            - {label: Type,     path: "owner.type"}
            - {label: HTML URL, path: "owner.html_url"}
  screens:
    users:
      title: Users
      layout: {component: users}
      actions:
        - {key: enter, name: open_repos, push: repos, from: users}

    repos:
      title: ${selection}
      layout: {component: repos_table}
      actions:
        - {key: enter, name: open_detail, push: detail, from: repos_table}

    detail:
      title: ${selection.Repo}
      layout: {component: repo_inspector}
  initial: users
```
