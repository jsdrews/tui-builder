---
type: Example Config
title: prompts_boot.yaml
description: boot-time parameters via app.prompts.
resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/prompts_boot.yaml
tags:
- example
- http
- table
- tui-builder
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-examples-prompts-boot-yaml
  resource: https://github.com/jsdrews/tui-builder/blob/v0.10.0/examples/prompts_boot.yaml
  title: 'tui-builder: examples/prompts_boot.yaml @ v0.10.0'
---

# prompts_boot.yaml

boot-time parameters via app.prompts.

It declares data sources of kind [`http`](/source-kinds/http.md); components of kind [`table`](/components/table.md).

Run it with `tui-builder examples/prompts_boot.yaml`, or inspect its data layer with `wrangl examples/prompts_boot.yaml --list`. See [tui-builder CLI](/docs/cli/tui-builder.md) and [wrangl](/docs/cli/wrangl.md).

## Header notes

```text
prompts_boot.yaml — boot-time parameters via app.prompts.

At app startup, BEFORE the main screen renders, tui-builder opens a
form to collect any app.prompts values. Each value is set as an env
var (via os.Setenv) keyed by the prompt's `key`, so the existing
${env.<KEY>} substitution covers BOTH OS env vars and boot-time
inputs — one namespace, single substitution path.

This example: prompt for a GitHub username + sort field, then feed
both into a live HTTP source URL.

Pre-populating: if the env var named by a prompt's Key is already
set, the text input pre-fills with that value. So:

  USER=charmbracelet tui-builder examples/prompts_boot.yaml

skips typing — just press enter on the pre-filled form.

Cancelling (esc) aborts the program.
```

## Config

```yaml
# prompts_boot.yaml — boot-time parameters via app.prompts.
#
# At app startup, BEFORE the main screen renders, tui-builder opens a
# form to collect any app.prompts values. Each value is set as an env
# var (via os.Setenv) keyed by the prompt's `key`, so the existing
# ${env.<KEY>} substitution covers BOTH OS env vars and boot-time
# inputs — one namespace, single substitution path.
#
# This example: prompt for a GitHub username + sort field, then feed
# both into a live HTTP source URL.
#
# Pre-populating: if the env var named by a prompt's Key is already
# set, the text input pre-fills with that value. So:
#
#   USER=charmbracelet tui-builder examples/prompts_boot.yaml
#
# skips typing — just press enter on the pre-filled form.
#
# Cancelling (esc) aborts the program.
app:
  surface: filled
  title: GitHub by user
  theme: nord
  # Boot prompts share the Parameter vocabulary with action inputs, so
  # the widget follows the data type: options: means select, type: bool
  # means toggle, everything else is text. `default:` is the starting
  # value for all three (name the option by value, not by index).
  prompts:
    - key:   USER
      label: GitHub username
      placeholder: torvalds
      default: torvalds
    - key:   SORT
      label: Sort by
      options: [updated, created, pushed, full_name]
      default: updated
    - key:   ARCHIVED
      label: Include archived repos?
      type:  bool
      default: "false"
    # mask: true renders what you type as bullets. The value is a normal
    # string everywhere else — ${env.GITHUB_TOKEN} below substitutes the
    # real text — so this is about not showing a token on a screen
    # someone may be sharing, not about storing one securely.
    #
    # It is a field rather than a type because `type:` is the DATA type
    # here (string / int / bool / duration) and masking is a rendering
    # choice on a string.
    #
    # Leave it blank to stay on unauthenticated rate limits.
    - key:   GITHUB_TOKEN
      label: GitHub token (optional)
      mask:  true

data:
  sources:
    repos:
      type: http
      # The first three boot prompts feed into the URL. The fourth is the
      # masked token — uncomment the Authorization header below to use it
      # for higher rate limits. Left commented because an empty token
      # sends `Bearer ` and GitHub 401s that, which would make the
      # example fail for anyone who skips the prompt.
      url: https://api.github.com/users/${env.USER}/repos?sort=${env.SORT}&per_page=50
      refresh: 5m
      timeout: 15s
      headers:
        Accept: application/vnd.github+json
        # Authorization: "Bearer ${env.GITHUB_TOKEN}"

tui:
  components:
    repos_table:
      type: table
      title: ${env.USER}'s repos — sort=${env.SORT}, archived=${env.ARCHIVED}
      filterable: true
      source: repos
      initial_sort: {column: Stars, desc: true}
      columns:
        - {title: Repo,        width: 32, sortable: true, value: full_name}
        - {title: Language,    width: 14, sortable: true, value: language}
        - {title: Stars,       width: 8,  sortable: true, sort: number, align: right, value: stargazers_count}
        - {title: Forks,       width: 8,  sortable: true, sort: number, align: right, value: forks_count}
        - {title: Updated,     width: 22, sortable: true, value: updated_at}
        - {title: Archived,    width: 9,  align: center,                value: archived}
        - {title: Description, width: 60,                               value: description}
  screen:
    title: ${env.USER}
    layout:
      component: repos_table
```
