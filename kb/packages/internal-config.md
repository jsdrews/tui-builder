---
type: Go Package
title: internal/config
description: 'Package config defines the YAML schema for a tui-builder TUI: an app block, a top-level components map keyed by name, and a screen whose layout tree references components by name.'
resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/config
tags:
- go-package
- tui-builder
- data-layer
generated:
  by: okfgen/0.2
  at: '2026-12-30T02:38:58Z'
sources:
- id: tui-builder-internal-config-source
  resource: https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/config
  title: github.com/jsdrews/tui-builder/internal/config source @ v0.10.0
x-okfgen-import-path: github.com/jsdrews/tui-builder/internal/config
---

# internal/config

Package `github.com/jsdrews/tui-builder/internal/config`.

Part of the data layer: it must not import internal/screen, internal/build or any tuilib package ([rule 3a](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)). The schema it defines is described in [config blocks](/config/index.md), [sources](/source-kinds/index.md) and [operators](/operators/index.md).

## Package documentation

Package config defines the YAML schema for a tui-builder TUI: an app block,
a top-level components map keyed by name, and a screen whose layout tree
references components by name. Each layout node is a tagged union — exactly one
of vstack / hstack / zstack / component must be set. Items inside vstack/hstack
carry a sizing hint (flex or fixed) and inline the same node fields.

## Dependencies

It imports [internal/expr](/packages/internal-expr.md). Third-party imports: [`gopkg.in/yaml.v3`](/external/yaml-v3.md). Imported by [cmd/example-launcher](/packages/cmd-example-launcher.md), [cmd/tui-builder](/packages/cmd-tui-builder.md), [cmd/wrangl](/packages/cmd-wrangl.md), [internal/action](/packages/internal-action.md), [internal/build](/packages/internal-build.md), [internal/datasource](/packages/internal-datasource.md), [internal/gen](/packages/internal-gen.md), [internal/pipeline](/packages/internal-pipeline.md), [internal/scaffold](/packages/internal-scaffold.md), [internal/screen](/packages/internal-screen.md).

## Guidance

- Architecture Rule: [Rule 3a: The data-layer / TUI-layer boundary is enforced in CI. Don't break it](/rules/rule-3a-the-data-layer-tui-layer-boundary-is.md)
- Architecture Rule: [Rule 3b: `${env.*}` resolution lives in the data layer, and each entry point calls it](/rules/rule-3b-env-resolution-lives-in-the-data-layer.md)

## Exported API

```go
const DefaultRetryMax = 3 ...
const DefaultFollowEvery = "2s"
const DefaultWindowPageSize = 100
const GraphQLErrorPath = "errors.0.message"
const InputHeight = 3
const ResumeSince = "${resume.since}"
var BorderShapeNames = []string{ ... }
var ColorNames = []string{ ... }
var ComponentKinds = []string{ ... }
var DefaultRetryOn = []int{ ... }
var FilterOpNames = []string{ ... }
var InputKinds = []string{ ... }
var KeymapNames = []string{ ... }
var SlotBracketNames = []string{ ... }
var SurfaceNames = []string{ ... }
func ActivityColumn(c *Component) string
func ExpandSourcesPipe(sources map[string]*Source) error
func InputRefs(s string) []string
func IsAnchorTemplate(anchor string) bool
func IsSecretHeader(name string) bool
func ParseSize(s string) (int64, error)
func ResolveParams(declared map[string]*Parameter, supplied map[string]string) (map[string]string, error)
func ScopedFilterSyntax[V any](filters map[string]V, sep string) string
func SegmentTokens(ns string, decl map[string]*Parameter) map[string]bool
func SubstituteJSON(v any, fn func(string) string) any
func SubstituteURL(u string, fn func(string) string, segments map[string]bool) string
func Suggest(s string, candidates []string) string
type APIKeyAuth struct{ ... }
type Action struct{ ... }
type ActionBinding struct{ ... }
type Activity struct{ ... }
type App struct{ ... }
type AuthSpec struct{ ... }
type BasicAuth struct{ ... }
type Borders struct{ ... }
type CacheSpec struct{ ... }
type Claim struct{ ... }
type ColorRule struct{ ... }
type Colors struct{ ... }
type Column struct{ ... }
type Component struct{ ... }
type Config struct{ ... }
    func Load(path string) (*Config, error)
    func LoadTo(path string, warn io.Writer) (*Config, error)
type Confirm struct{ ... }
type DataBlock struct{ ... }
type Distinct struct{ ... }
type EnvFrom struct{ ... }
type EnvSpec struct{ ... }
type FindConfig struct{ ... }
type Glyphs struct{ ... }
type GraphQLSpec struct{ ... }
type Growing struct{ ... }
type InspectorField struct{ ... }
type Item struct{ ... }
type JoinDriver struct{ ... }
type JoinLookup struct{ ... }
type KeyList []string
type MenuItem struct{ ... }
type MergeChild struct{ ... }
type Metric struct{ ... }
type Node struct{ ... }
type OAuth2Auth struct{ ... }
type OnCursor struct{ ... }
type OnInput struct{ ... }
type OutputConfig struct{ ... }
type PaginateConfig struct{ ... }
type Parameter struct{ ... }
type Path []string
type Prompt struct{ ... }
type QueryValue []string
type ResumeSpec struct{ ... }
type RetrySpec struct{ ... }
type Screen struct{ ... }
type Sort struct{ ... }
type Source struct{ ... }
    func NewEntry(s *Source) *Source
type TUIBlock struct{ ... }
type Tab struct{ ... }
type TreeNode struct{ ... }
type WindowConfig struct{ ... }
type ZStack struct{ ... }
```

Source: [internal/config](https://github.com/jsdrews/tui-builder/tree/v0.10.0/internal/config) at v0.10.0.
