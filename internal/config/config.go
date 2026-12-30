// Package config defines the YAML schema for a tui-builder TUI: an app block,
// a top-level components map keyed by name, and a screen whose layout tree
// references components by name. Each layout node is a tagged union —
// exactly one of vstack / hstack / zstack / component must be set. Items
// inside vstack/hstack carry a sizing hint (flex or fixed) and inline the
// same node fields.
package config

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the top-level document. Layered into three blocks that
// match the architectural boundary enforced in code:
//
//   - `app:`  — config-wide metadata (title, etc.).
//   - `data:` — the data layer. Sources + pipelines live here. This
//     block is completely independent of any TUI — wrangl
//     reads only `app:` + `data:` and never touches `tui:`.
//   - `tui:`  — the presentation layer. Components and screens live
//     here. References data by name but doesn't define it.
//
// Either Tui.Screen (single-screen) or Tui.Screens + Tui.Initial
// (multi-screen) must be set, not both.
type Config struct {
	App  App       `yaml:"app"`
	Data DataBlock `yaml:"data,omitempty"`
	TUI  TUIBlock  `yaml:"tui,omitempty"`
	// Actions is the write side: named units of work bound to keys by
	// `tui.screens.*.actions`. Peer to `data.sources:` rather than an
	// entry in it — see action.go for why a mutation must never live in
	// the polled source graph.
	//
	// Inline action declarations are hoisted into this map at load time,
	// so post-Load it holds every action the config can perform
	// regardless of how it was written.
	Actions map[string]*Action `yaml:"actions,omitempty"`

	// envSubstituted records that SubstituteEnv has already run, so a
	// second call is a no-op rather than a second pass over values that
	// are now data rather than templates. See SubstituteEnv.
	envSubstituted bool
	// envResolved records that ResolveEnv has already run.
	envResolved bool
	// dir is the directory of the config file, for relative paths.
	dir string
}

// DataBlock holds the data-layer definitions. Every entry under
// `data.sources:` is a *Source whose `type:` field picks its kind.
// Both leaf kinds (http / exec / file / websocket / static / merge)
// and operator kinds (passthrough / filter / project / derive / sort
// / union / compose / join / cache) share the single map and are
// addressable by name from `tui.components` and from wrangl.
type DataBlock struct {
	// Sources is the unified data map. Every entry is a *Source
	// whose `type:` field discriminates its kind (one of the leaf
	// kinds — http / exec / file / websocket / static / merge — or
	// operator kinds — passthrough / filter / project / derive / sort
	// / union / compose / join / cache). Each kind reads only the
	// fields it cares about; the others are silently ignored.
	Sources map[string]*Source `yaml:"sources,omitempty"`
	// Presets are named, partial leaves that sources `extends:` to
	// share settings. A preset produces nothing: Load folds each one
	// into the sources that extend it (see preset.go), and leaves each
	// entry here resolved against the presets it extends in turn.
	Presets map[string]*Source `yaml:"presets,omitempty"`
}

// TUIBlock holds the presentation-layer definitions: components and
// screens. Components reference data by name (source or pipeline)
// but never define data themselves — this is the data-layer / TUI-
// layer boundary expressed in the YAML schema.
type TUIBlock struct {
	Components map[string]*Component `yaml:"components,omitempty"`
	// Screen is the single-screen shorthand. Mutually exclusive with Screens.
	Screen Screen `yaml:"screen,omitempty"`
	// Screens is the multi-screen map keyed by name. Mutually exclusive
	// with Screen. Initial picks the root.
	Screens map[string]*Screen `yaml:"screens,omitempty"`
	// Initial names the root screen when Screens is used. Required iff
	// Screens is non-empty.
	Initial string `yaml:"initial,omitempty"`
}

// JoinDriver names the iterable whose rows seed the join.
type JoinDriver struct {
	// From references a source or pipeline that returns an iterable.
	From string `yaml:"from"`
}

// JoinLookup names a per-row fetch and how to derive its params from
// the driver row.
type JoinLookup struct {
	// From references a data source (NOT a pipeline) whose
	// `parameters:` block enumerates what it needs to run.
	From string `yaml:"from"`
	// On maps the lookup source's parameter names → expressions
	// evaluated against the driver row. Expressions use the same
	// language as filter / derive / sort / project. Common forms:
	//
	//   on:
	//     namespace: metadata.namespace
	//     name:      metadata.name
	//     port:      "1000 + spec.containerPort"
	On map[string]string `yaml:"on"`
}

// PaginateConfig controls multi-page walking on an http source. Only
// meaningful when the source's `type:` is `http` and Format is JSON
// (not text). Set via `paginate:` in YAML.
//
// Strategy semantics:
//
//   - "link": the response body carries a URL for the next page at
//     dot-path NextPath. Django REST Framework does this — every
//     response has `{next: "https://...?page=2", ...}`. AWX, GitLab
//     (some endpoints), and many other REST APIs use this shape.
//     Walk: fetch → apply Root: to get items → follow NextPath →
//     repeat until next is null / missing / empty string.
//
// Additional strategies (link_header for GitHub, cursor for Stripe,
// offset for manual paging) can layer on later behind the same
// discriminator without breaking configs.
type PaginateConfig struct {
	// Strategy picks the page-walking method. Required; must be one
	// of the values enumerated above.
	Strategy string `yaml:"strategy"`
	// NextPath is the dot-path into the RAW response (pre-Root
	// slicing) that carries the next page's URL. Required for
	// strategy "link". Common values: "next", "links.next",
	// "meta.pagination.next".
	NextPath string `yaml:"next_path,omitempty"`
	// MaxPages caps the walk. Zero (or unset) means the default of 20;
	// there is deliberately no unlimited setting — one runaway API could
	// OOM the process.
	MaxPages int `yaml:"max_pages,omitempty"`
	// OnPageError chooses what happens when a mid-walk page fails:
	//   "" / "fail" (default) — abort, return the error
	//   "skip"                — return the accumulated pages so far
	//                            (subsequent pages simply omitted)
	OnPageError string `yaml:"on_page_error,omitempty"`

	// ── cursor: the response names the next page's cursor ──
	// CursorPath is a locator for the next cursor; CursorParam the query
	// parameter it's sent in (or use Patch to put it in the body).
	CursorPath  string `yaml:"cursor_path,omitempty"`
	CursorParam string `yaml:"cursor_param,omitempty"`

	// ── offset / page: the walk counts ──
	OffsetParam string `yaml:"offset_param,omitempty"`
	PageParam   string `yaml:"page_param,omitempty"`
	// PageStart is the first page's number: 1 unless set (0 for
	// zero-based APIs such as Algolia).
	PageStart *int `yaml:"page_start,omitempty"`
	// TotalPath is a locator for the total item count; the walk stops
	// once it has that many.
	TotalPath string `yaml:"total_path,omitempty"`

	// ── shared ──
	// LimitParam carries PageSize (default DefaultWindowPageSize).
	LimitParam string `yaml:"limit_param,omitempty"`
	PageSize   int    `yaml:"page_size,omitempty"`
	// MoreWhen is an expression over the raw response: false ends the
	// walk (`has_more`, `!isLast`).
	MoreWhen string `yaml:"more_when,omitempty"`
	// StopOnShortPage ends the walk on a page shorter than PageSize.
	StopOnShortPage bool `yaml:"stop_on_short_page,omitempty"`
	// Patch is merged into each request: into the query string with no
	// body, else into json: / form:. Its ${paginate.*} tokens are the
	// walk's position. Not for strategy link.
	Patch map[string]any `yaml:"patch,omitempty"`
}

// WindowConfig opts an http source into *windowed* paging — the lazy
// counterpart to PaginateConfig. Where `paginate:` walks every page up
// front and hands back one flat list, `window:` fetches only the rows
// the user is looking at, and re-fetches when they scroll or filter.
//
// The difference matters at scale: `paginate:` over a 30,000-row endpoint
// means 300 requests before the first frame. `window:` means one request
// for the first 100 rows, and one more each time the user scrolls past
// what's loaded. It also means the *server* answers the filter, so
// "author:tolkien" searches all 30,000 rows rather than the 100 that
// happen to be resident.
//
// Supported on `type: http` and `type: exec`. The two carry the request
// differently, and the fields split accordingly:
//
//   - http templates it into the query string, so it names query
//     parameters: OffsetParam / LimitParam / SearchParam / SortParam,
//     with Filters mapping a column title to a parameter.
//   - exec templates it into the argv via ${window.offset},
//     ${window.limit}, ${window.search}, ${window.sort},
//     ${window.sort_dir}, and ${window.filters.<name>} — so the *Param
//     fields don't apply, and Filters maps a column title to the token
//     suffix instead.
//
// PageSize, Prefetch, TotalPath, and Filters are shared; validation
// rejects the fields that can't apply to the kind in use rather than
// ignoring them, since a silently-ignored offset_param means the
// command returns page one forever.
//
// A source with `window:` set may only be bound to a `type: table`
// component — table is the only component that can hold a sparse window
// (tuilib's table.SetWindow). Binding it elsewhere is a config error.
//
// The bound table switches to remote filtering and sorting
// automatically: the filter the user types is reported to this source
// rather than applied to the rows on screen, because filtering one page
// of a larger set isn't filtering.
type WindowConfig struct {
	// PageSize is how many rows one request asks for. Default
	// DefaultWindowPageSize.
	PageSize int `yaml:"page_size,omitempty"`
	// Prefetch is how many extra pages to pull beyond the rows actually
	// on screen. 0 (default) fetches only what's needed — the user sees
	// placeholder rows briefly at each page boundary. 1 usually hides
	// that, at the cost of an extra request per boundary.
	Prefetch int `yaml:"prefetch,omitempty"`

	// OffsetParam is the query parameter carrying the first row wanted
	// (e.g. "offset", "_start", "skip"). On http, this or PageParam;
	// rejected on exec, which uses ${window.offset} in the argv instead.
	OffsetParam string `yaml:"offset_param,omitempty"`
	// LimitParam is the query parameter carrying the page size (e.g.
	// "limit", "_limit", "per_page"). Required on http; rejected on
	// exec, which uses ${window.limit} in the argv instead.
	LimitParam string `yaml:"limit_param,omitempty"`
	// PageParam is the query parameter carrying a page number instead of
	// a row offset (e.g. "page"), for APIs that page by number. Exactly
	// one of OffsetParam / PageParam on a seekable http window. A window
	// spanning several pages is fetched one page at a time.
	PageParam string `yaml:"page_param,omitempty"`
	// PageStart is the first page's number with PageParam: 1 unless set
	// (0 for zero-based APIs).
	PageStart *int `yaml:"page_start,omitempty"`
	// TotalPath is the dot-path into the RAW response (pre-`root:`
	// slicing) holding the total row count — "numFound", "count",
	// "meta.total". Optional: without it the table can't show a
	// scrollbar proportion or a row count, and treats the end of what
	// has loaded as the end of the set.
	TotalPath string `yaml:"total_path,omitempty"`

	// SearchParam is the query parameter that answers *bare* filter
	// terms — the words the user types with no "column:" prefix. All
	// bare terms are joined with spaces into one value. Without it,
	// bare terms are dropped (and validation requires that a source
	// declaring no SearchParam declares at least one entry in Filters,
	// so a filterable table always has some way to filter).
	SearchParam string `yaml:"search_param,omitempty"`
	// Filters maps a column *title* to the destination that answers a
	// scoped term. On http the destination is a query parameter, so a
	// "author:tolkien" term becomes "?author=tolkien"; on exec it is a
	// token suffix, so the same term reaches the command as
	// ${window.filters.author}. Titles match the bound table's
	// `columns[].title` — the user can type any unambiguous prefix of
	// one, and it arrives here resolved to the full title.
	// A scoped term whose column isn't listed here degrades to a bare
	// term (and so lands in SearchParam), which is what the user meant
	// often enough to beat dropping it.
	Filters map[string]string `yaml:"filters,omitempty"`
	// FilterColumnOps is a `filters:` entry written as a map — a column's
	// param per comparison ({gte: year_from, lte: year_to}) rather than
	// one param for `contains`. It shares the `filters:` key, so it is
	// split out when the window is decoded (UnmarshalYAML). http only.
	FilterColumnOps map[string]map[string]string `yaml:"-"`
	// FilterOps is the window's one filter rule: a param template per
	// comparison, each using ${column.value} for the column's plain
	// `value:` key — {contains: "${column.value}__icontains", gte:
	// "${column.value}__gte"}. It covers every visible column of a bound
	// table whose value is one plain key, except FilterExcept and those
	// `filters:` names itself. http only.
	FilterOps map[string]string `yaml:"filter_ops,omitempty"`
	// FilterExcept lists column titles the rule leaves alone: numbers,
	// ids, enums the API can't match on.
	FilterExcept []string `yaml:"filter_except,omitempty"`
	// FilterParams is where each comparison on each column is sent,
	// title → op → param, worked out at load from Filters,
	// FilterColumnOps and FilterOps. What the request builder reads.
	FilterParams map[string]map[string]string `yaml:"-"`
	// ruleKeys and ruleSeen record, while bound tables are checked, the
	// value key the rule used for each title and every title a bound
	// table has, so two tables can't disagree and filter_except can't
	// name a column none has.
	ruleKeys map[string]string
	ruleSeen map[string]bool

	// SortParam is the query parameter carrying the sort field. Without
	// it, a sortable column on the bound table asks for a sort the
	// source can't answer, so validation rejects that combination.
	SortParam string `yaml:"sort_param,omitempty"`
	// Sorts maps a column title to the sort field name the API wants,
	// for APIs whose sort tokens aren't the column titles ("Year" →
	// "first_publish_year"). Unlisted columns send their title as-is.
	Sorts map[string]string `yaml:"sorts,omitempty"`
	// SortFields lists the API's sort fields. A bound table's column
	// whose `sorts:` entry, or else plain one-key `value:`, is listed
	// becomes sortable without `sortable: true`, and sends that field.
	// The restriction belongs to the API, not to each table.
	SortFields []string `yaml:"sort_fields,omitempty"`
	// SortDescPrefix is prepended to the sort field for a descending
	// sort — "-" covers Django REST (`ordering=-created`) and most of
	// what follows it. Empty means the API has no descending form, so
	// both directions send the same value.
	SortDescPrefix string `yaml:"sort_desc_prefix,omitempty"`

	// Cursor makes the source Anchored: reachable only by walking from
	// an edge, with no offsets and no total — Elasticsearch search_after,
	// a log API filtered by timestamp, any ?after=<token> API. It is the
	// dot-path to each item's cursor, the value the next request walks
	// from (ES: sort, Prefect: timestamp). Non-string values are carried
	// as JSON. With it set, the offset and total fields don't apply.
	Cursor string `yaml:"cursor,omitempty"`
	// Older and Newer are what changes in the request between walking
	// towards older items and towards newer ones: JSON-merged into
	// `body:`, or set as query parameters on a request with no body. A
	// field whose value is exactly ${window.cursor} is left out when there
	// is no cursor yet (the first request, from the newest item). http
	// only; an exec command reads ${window.cursor} and ${window.dir}.
	Older map[string]any `yaml:"older,omitempty"`
	Newer map[string]any `yaml:"newer,omitempty"`
	// Anchor is where an Anchored view starts: "newest" (default),
	// "oldest", or a template that resolves to a cursor (a time from
	// ${params.since}, a value typed into ${input.jump_to}) — the view
	// jumps there, and again whenever an input it reads commits. A
	// template that resolves empty means newest. Only with Cursor.
	Anchor string `yaml:"anchor,omitempty"`
	// Find answers a search across the whole set rather than only what's
	// loaded: `n` / `N` past the items held ask the source where the next
	// match is. See FindConfig.
	Find *FindConfig `yaml:"find,omitempty"`
	// ViewportDelay is how long scrolling must pause before rows are
	// requested, a duration; "-" asks at once. Empty is tuilib's default.
	ViewportDelay string `yaml:"viewport_delay,omitempty"`

	// Growing says the set is still gaining items at its newest end — a
	// running job's events. While it's growing, a bound eventlog follows
	// the newest item and the source is polled every FollowEvery; when it
	// stops, tuilib makes one final read. Only an eventlog can bind a
	// growing source. See Growing.
	Growing *Growing `yaml:"growing,omitempty"`
	// FollowEvery is the poll interval while Growing. A duration string;
	// empty is DefaultFollowEvery.
	FollowEvery string `yaml:"follow_every,omitempty"`
}

// DefaultFollowEvery is the poll interval for a growing source when
// `follow_every:` is unset. Matches tuilib's own default.
const DefaultFollowEvery = "2s"

// Growing is `window.growing:`. It's written either as `true` — growing
// for as long as the screen is open — or as a condition on another
// source:
//
//	growing: {source: job, while: 'status in ["pending", "running"]'}
//
// The condition is an expression over that source's value, re-evaluated
// whenever it answers. That is the AWX shape: whether a job's events are
// still arriving is a field on the job, not on the events.
type Growing struct {
	// Always is the `growing: true` form.
	Always bool `yaml:"-"`
	// Source names the data entry whose value decides.
	Source string `yaml:"source,omitempty"`
	// While is the expression, true while items are still arriving.
	While string `yaml:"while,omitempty"`
}

// UnmarshalYAML accepts `growing: true` as well as the map form.
func (g *Growing) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var b bool
		if err := node.Decode(&b); err != nil {
			return fmt.Errorf("growing: expected true or {source, while}, got %q", node.Value)
		}
		*g = Growing{Always: b}
		return nil
	}
	type plain Growing
	return node.Decode((*plain)(g))
}

// FindConfig is `window.find:` — the request that finds the next match
// for a search term. On http it's a patch over the source's request:
// query parameters, or fields merged into its JSON body. On exec it's a
// command of its own, templated with the same tokens. Its tokens are
// ${window.term} (what the user searched for), ${window.dir} (older or
// newer: before or after the current item), ${window.cursor} (the
// current item's cursor) and ${window.from} (its position, Seekable
// only), plus the filter tokens a window request takes.
//
// The reply's first item is the match; none means no match. On an
// Anchored source the view re-anchors at its cursor. On a Seekable one,
// Position says where in the whole (filtered) set it sits.
type FindConfig struct {
	Params map[string]any `yaml:"params,omitempty"`
	Body   map[string]any `yaml:"body,omitempty"`
	// Command is an exec window's search: the argv that prints the
	// match, in the source's own shape (its root and fields).
	Command []string `yaml:"command,omitempty"`
	// Position is the dot-path in the matching item to its 0-based
	// position in the set. Required on a Seekable source; an Anchored
	// one finds by cursor.
	Position string `yaml:"position,omitempty"`
}

// IsAnchorTemplate reports whether an anchor is a template rather than
// newest / oldest.
func IsAnchorTemplate(anchor string) bool { return strings.Contains(anchor, "${") }

// DefaultWindowPageSize is the window size used when WindowConfig.PageSize
// is unset. Matches tuilib's source.DefaultPageSize — big enough that a
// full screen is one request, small enough that the first frame is cheap.
const DefaultWindowPageSize = 100

// App configures the surrounding tuilib app shell.
type App struct {
	// Title is the terminal window's title, set once at startup.
	Title string `yaml:"title,omitempty"`
	// Version renders on the right side of the statusbar.
	Version string `yaml:"version,omitempty"`
	// Theme names a built-in theme.Theme.Name to use as the initial palette.
	// Unknown names fall through to the first theme.
	Theme string `yaml:"theme,omitempty"`
	// Surface names the built-in surface to start on: how every pane's
	// edge and body are drawn, independent of the palette. One of
	// SurfaceNames; unset is filled.
	Surface string `yaml:"surface,omitempty"`
	// Colors forces the colour depth instead of detecting it from TERM
	// and COLORTERM: one of ColorNames. "auto" (the default) detects.
	// For terminals that support more than they say — tmux often hides
	// COLORTERM — so colours and filled surfaces don't degrade.
	Colors string `yaml:"colors,omitempty"`
	// Glyphs overrides the marks components draw — row cursors, expand
	// arrows, scrollbar thumbs, sort indicators. Unset fields keep the
	// library's own mark, so overriding one arrow doesn't blank the
	// other twelve.
	Glyphs Glyphs `yaml:"glyphs,omitempty"`
	// Borders picks the border shapes and how a pane's title meets the
	// border line. Same story as Glyphs: an unset field keeps tuilib's
	// default (normal for components, thick for overlays).
	//
	// Both blocks apply to every palette rather than to Theme alone.
	// A theme is a choice of color; glyphs and border shapes are a
	// choice of vocabulary, and cycling themes at runtime (`t`) should
	// not change the vocabulary halfway through.
	Borders Borders `yaml:"borders,omitempty"`
	// ActionsKey opens the action menu — the picker listing every verb
	// this screen has, with its shortcut and a visible reason next to
	// anything unavailable.
	//
	// Defaults to "a"; set it to "-" to turn the menu off, which also
	// turns off right-click targeting and the menu-scoped shortcuts,
	// since all three are the one switch on tuilib's side. Like the
	// other two globals, no action may bind it.
	ActionsKey string `yaml:"actions_key,omitempty"`
	// ThemeKey cycles the palette, live, through every built-in theme
	// — the same list Theme picks the initial one from.
	//
	// Defaults to "t"; set it to "-" to pin the app to one palette. It
	// is a key the shell claims globally, so no action may bind it;
	// the validator rejects the collision rather than letting one
	// silently shadow the other.
	ThemeKey string `yaml:"theme_key,omitempty"`
	// SurfaceKey cycles the surface, live, through every built-in one,
	// starting from Surface. Defaults to "T"; "-" pins the surface.
	// Claimed globally like ThemeKey.
	SurfaceKey string `yaml:"surface_key,omitempty"`
	// OutputKey opens tuilib's output console — the scrollback that
	// collects every statusbar message and everything a subprocess
	// streams, with a statusbar badge counting events and a picker for
	// killing what's still running.
	//
	// Defaults to "o"; set it to "-" to turn the console off. It is a
	// key the shell claims globally, so no action may bind it — the
	// validator rejects that rather than letting one silently shadow
	// the other.
	OutputKey string `yaml:"output_key,omitempty"`
	// QuitKey quits from the root screen. Defaults to "q"; ctrl+c always
	// quits as well. It can be rebound but not turned off ("-" is an
	// error): an app nobody can close is a bug, not a preference.
	QuitKey string `yaml:"quit_key,omitempty"`
	// SuspendKey suspends the app to the shell. Defaults to "ctrl+z";
	// "-" turns suspending off.
	SuspendKey string `yaml:"suspend_key,omitempty"`
	// HelpKey opens the key overlay. Defaults to "?". It can be rebound
	// but not turned off: the overlay is the one place every binding is
	// discoverable.
	HelpKey string `yaml:"help_key,omitempty"`
	// Mouse is the mouse mode: "click" (default) or "off". Off gives the
	// terminal back its own click-drag text selection.
	Mouse string `yaml:"mouse,omitempty"`
	// DoubleClick is the double-click window, a duration. Unset defers
	// to the user's tuilib config file (double_click_ms), then tuilib's
	// default.
	DoubleClick string `yaml:"double_click,omitempty"`
	// EscPops makes esc go back one screen. Defaults to true; false
	// leaves going back to actions.
	EscPops *bool `yaml:"esc_pops,omitempty"`
	// Output configures the output console's non-visual knobs. Its
	// colors come from the theme.
	Output *OutputConfig `yaml:"output,omitempty"`
	// ActionsTitle titles the action menu. Defaults to tuilib's
	// "Actions".
	ActionsTitle string `yaml:"actions_title,omitempty"`
	// ActionGroups orders the action menu's group headings. Groups it
	// doesn't list follow in the order a screen's bindings name them.
	// Every name must be a group some binding uses, to catch typos.
	ActionGroups []string `yaml:"action_groups,omitempty"`
	// FormSpacing is the number of blank lines between form fields, in
	// action-input forms and boot prompts alike. Unset (0) keeps tuilib's
	// default of 1.
	FormSpacing int `yaml:"form_spacing,omitempty"`
	// Keys remaps the navigation keys of every list, table and tree, by
	// binding name (KeymapNames). A remap is a personal habit rather
	// than a per-pane choice, so there are no per-component keymaps.
	Keys map[string]KeyList `yaml:"keys,omitempty"`
	// Prompts collected at boot, before any screen renders. Each
	// prompt's Key becomes an env var (set via os.Setenv) whose value
	// is whatever the user typed / picked, so the existing
	// ${env.<KEY>} substitution covers BOTH OS env vars and these
	// boot-time params. Cancel from the form aborts the program.
	//
	// Use for: which symbols to watch (URL param), which cluster to
	// hit (URL host), which flags to pass to a CLI source (exec
	// argv). Anything that's "configure at startup, then constant."
	//
	// Pre-populating: if the env var named by a prompt's Key is
	// already set, the prompt's input is pre-filled with that value —
	// so `SYMBOLS=btcusdt,ethusdt tui-builder ...` lets you skip the
	// modal entirely.
	Prompts []Prompt `yaml:"prompts,omitempty"`

	// Env declares environment variables the config depends on.
	// Load-time behavior:
	//   - `required: true` + unset (and no default) → hard error at
	//     Load with a message naming every missing var at once so
	//     the user fixes them in one edit rather than one-at-a-time.
	//   - `default:` + unset → os.Setenv applied so downstream
	//     ${env.X} substitution picks up the default value. Same
	//     semantics as app.prompts defaults.
	//   - Referenced-but-undeclared `${env.X}` in a URL / Command /
	//     Header / Body / Action.Run / etc. → stderr warning at
	//     Load. Not a hard error because empty-string substitution
	//     is a legitimate pattern for some fields (optional
	//     headers, feature-flag env vars).
	//
	// Purpose: catch "I forgot to export AWX_TOKEN" at load time
	// with a clear message, rather than at first fetch with a
	// cryptic 401 or a double-slash URL.
	Env []EnvSpec `yaml:"env,omitempty"`
}

// Glyphs overrides tuilib's glyph vocabulary — the single-character
// marks components draw. Every field is optional; an empty one keeps
// whatever the palette already had, which is what lets a config change
// the cursor without restating the twelve marks it doesn't care about.
//
// Each value must be exactly one character. A two-character cursor
// shifts every list row by a column and pushes every table cell out of
// line with its header — which reads as a rendering bug rather than as
// the config that caused it, so the validator rejects it.
type Glyphs struct {
	// Cursor marks the focused row in list, logview and the action menu.
	Cursor string `yaml:"cursor,omitempty"`
	// Mark marks a selected row where multi-select is enabled.
	Mark string `yaml:"mark,omitempty"`
	// ExpandOpen / ExpandClosed are the disclosure arrows in tree and
	// inspector.
	ExpandOpen   string `yaml:"expand_open,omitempty"`
	ExpandClosed string `yaml:"expand_closed,omitempty"`
	// Rule is the horizontal line under an inline filter, drawn
	// identically by every filterable component.
	Rule string `yaml:"rule,omitempty"`
	// ScrollThumb / ScrollTrack are the vertical scrollbar;
	// HScrollThumb / HScrollTrack the horizontal one.
	ScrollThumb  string `yaml:"scroll_thumb,omitempty"`
	ScrollTrack  string `yaml:"scroll_track,omitempty"`
	HScrollThumb string `yaml:"h_scroll_thumb,omitempty"`
	HScrollTrack string `yaml:"h_scroll_track,omitempty"`
	// SortAsc / SortDesc follow the active column's title in a table.
	SortAsc  string `yaml:"sort_asc,omitempty"`
	SortDesc string `yaml:"sort_desc,omitempty"`
	// ColumnSep divides table columns.
	ColumnSep string `yaml:"column_sep,omitempty"`
	// Placeholder fills a row a windowed table hasn't received yet.
	Placeholder string `yaml:"placeholder,omitempty"`
	// Mask is drawn per typed character in a masked input.
	Mask string `yaml:"mask,omitempty"`
	// ActivityOK / ActivityFail / ActivityChanged report how a row's
	// work ended: done, failed, or done and changed something.
	ActivityOK      string `yaml:"activity_ok,omitempty"`
	ActivityFail    string `yaml:"activity_fail,omitempty"`
	ActivityChanged string `yaml:"activity_changed,omitempty"`
}

// OutputConfig is `app.output:`.
type OutputConfig struct {
	// MaxRecords caps the console's scrollback. 0 keeps tuilib's default.
	MaxRecords int `yaml:"max_records,omitempty"`
	// ExportDir is where the console writes exported logs. Empty keeps
	// tuilib's default.
	ExportDir string `yaml:"export_dir,omitempty"`
}

// KeyList is one or more key names. In YAML it is a single string or a
// list: `filter: /` or `up: [k, up]`.
type KeyList []string

// UnmarshalYAML accepts a scalar or a sequence, like Path.
func (k *KeyList) UnmarshalYAML(node *yaml.Node) error {
	var p Path
	if err := p.UnmarshalYAML(node); err != nil {
		return fmt.Errorf("keys: expected a key or a list of keys, got %s", node.Tag)
	}
	*k = KeyList(p)
	return nil
}

// KeymapNames are the bindings `app.keys` may remap. Each applies to
// every list, table and tree that has it (sorting and column moves are
// table-only).
var KeymapNames = []string{
	"up", "down", "top", "bottom", "half_up", "half_down", "filter",
	"mark", "mark_all", "clear_marks", "mark_range",
	"sort_prev", "sort_next", "sort_dir", "col_prev", "col_next",
}

// Borders picks the line shapes of the Outlined surface every pane is
// drawn with. Values come from BorderShapeNames; an unset field leaves
// tuilib's own shape in place.
type Borders struct {
	// Active is the shape of every ordinary component, focused or not:
	// focus is signalled by colour.
	Active string `yaml:"active,omitempty"`
	// Inactive is no longer supported: a surface draws the same lines
	// whether a pane is focused or not. Kept only so a config setting it
	// gets a load error that says so, rather than "unknown field".
	Inactive string `yaml:"inactive,omitempty"`
	// Overlay is for what floats above content — confirm, alert, the
	// output console, the action menu. Defaults to thick, because a
	// heavier line is what separates an overlay from the pane it covers.
	Overlay string `yaml:"overlay,omitempty"`
	// SlotBrackets controls how a pane's title meets the border line.
	// One of SlotBracketNames:
	//
	//	none     ── title ──     (default)
	//	corners  ┐ title ┌       reads as a labelled tab
	//	tees    ─┤ title ├─
	SlotBrackets string `yaml:"slot_brackets,omitempty"`
}

// BorderShapeNames are the shapes `app.borders.{active,overlay}`
// accept. internal/build maps each one to its lipgloss constructor; a
// test there walks this list so the two can't drift apart.
var BorderShapeNames = []string{
	"normal", "rounded", "thick", "double", "hidden", "block", "ascii",
}

// ColorNames are the values `app.colors` accepts.
var ColorNames = []string{"auto", "truecolor", "256", "16"}

// SurfaceNames are the surfaces `app.surface` accepts, in the order the
// surface key cycles them; the first is the default, matching tuilib's.
// internal/build maps each to tuilib's built-in; a test there walks this
// list so the two can't drift apart.
var SurfaceNames = []string{"filled", "outlined", "banded", "elevated", "accented"}

// SlotBracketNames are the values `app.borders.slot_brackets` accepts.
var SlotBracketNames = []string{"none", "corners", "tees"}

// EnvSpec declares one environment variable dependency. Same shape
// as Parameter (required + default + description) but scoped to
// process-level env rather than per-source parameters.
type EnvSpec struct {
	// Name is the env var name (e.g. AWX_TOKEN). Required.
	Name string `yaml:"name"`
	// Required, when true, makes Load fail hard if the var is unset
	// in the environment AND no default is given. Mutually exclusive
	// with Default (default implies optional).
	Required bool `yaml:"required,omitempty"`
	// Default is applied via os.Setenv when the var is unset in the
	// environment at Load time. Mutually exclusive with Required.
	Default string `yaml:"default,omitempty"`
	// Description surfaces in the missing-required error message so
	// the user knows what to set the var to. Optional but strongly
	// recommended — a good description turns a cryptic failure into
	// a self-serve fix.
	Description string `yaml:"description,omitempty"`
	// From reads the value from a file or a command when the var is
	// unset. Resolved by ResolveEnv at the entry points, never by
	// Load. Not with Default.
	From *EnvFrom `yaml:"from,omitempty"`
}

// EnvFrom is where an app.env var's value comes from: exactly one of
// File or Command.
type EnvFrom struct {
	// File is read whole and trimmed. `~` and ${env.X} expand; a
	// relative path is relative to the config file's directory.
	File string `yaml:"file,omitempty"`
	// Command runs as argv, no shell; its trimmed stdout is the value.
	// stdin and stderr are the terminal's, so a password prompt works.
	Command []string `yaml:"command,omitempty"`
	// Timeout bounds Command, as a Go duration. Default 60s.
	Timeout string `yaml:"timeout,omitempty"`
}

// Screen describes one screen — its breadcrumb title, its layout tree,
// and any action bindings that push other screens.
type Screen struct {
	// Title shows in the breadcrumb. May contain ${selection} tokens
	// when this screen is reachable via a push action.
	Title string `yaml:"title,omitempty"`
	// Layout is the root of the layout tree. Exactly one of Layout and
	// Tabs.
	Layout Node `yaml:"layout,omitempty"`
	// Actions bind keys to entries in the top-level `actions:`
	// registry, or declare one inline. See ActionBinding. A tabbed
	// screen has none of its own; each tab declares its actions.
	Actions []ActionBinding `yaml:"actions,omitempty"`

	// Tabs makes this a tabbed screen: each tab is a small screen of its
	// own (label, layout, actions), shown one at a time under a strip.
	// Hidden tabs pause their polling and refetch when shown (a source
	// with poll_hidden: true keeps going); keys go to the active one.
	// The fields below configure the strip and only apply with Tabs.
	Tabs []Tab `yaml:"tabs,omitempty"`
	// StripPos puts the tab strip at the "top" (default) or "bottom".
	StripPos string `yaml:"strip_pos,omitempty"`
	// Initial is the label of the tab the screen opens on. Defaults to
	// the first.
	Initial string `yaml:"initial,omitempty"`
	// PrevKey / NextKey switch tabs. Default shift+left / shift+right;
	// "-" turns one off.
	PrevKey string `yaml:"prev_key,omitempty"`
	NextKey string `yaml:"next_key,omitempty"`
	// NumberKeys: false turns off 1–9 jumping straight to a tab.
	NumberKeys *bool `yaml:"number_keys,omitempty"`
}

// Tab is one tab of a tabbed screen.
type Tab struct {
	// Label names the tab in the strip. Unique within the screen.
	Label string `yaml:"label"`
	// Layout is the tab's layout tree, as a screen's would be.
	Layout Node `yaml:"layout"`
	// Actions are the tab's own bindings; `from:` names a component in
	// this tab.
	Actions []ActionBinding `yaml:"actions,omitempty"`
}

// HasContent reports whether s declares a layout or tabs.
func (s *Screen) HasContent() bool { return s.Layout.set() > 0 || len(s.Tabs) > 0 }

// Bindings returns every action-binding list s declares, with its config
// path: the screen's own, then each tab's.
func (s *Screen) Bindings(path string) map[string]*[]ActionBinding {
	out := map[string]*[]ActionBinding{path: &s.Actions}
	for i := range s.Tabs {
		out[fmt.Sprintf("%s.tabs[%d]", path, i)] = &s.Tabs[i].Actions
	}
	return out
}

// ActionMenuKey returns the action-menu key with the default applied,
// or "" when the config turned the menu off with "-". Same shape as
// OutputConsoleKey and ThemeCycleKey.
func (a *App) ActionMenuKey() string {
	switch a.ActionsKey {
	case "":
		return "a"
	case "-":
		return ""
	}
	return a.ActionsKey
}

// ThemeCycleKey returns the theme-cycle key with the default applied,
// or "" when the config pinned the palette with "-". Same shape as
// OutputConsoleKey, and for the same reason: one place owns the default.
func (a *App) ThemeCycleKey() string {
	switch a.ThemeKey {
	case "":
		return "t"
	case "-":
		return ""
	}
	return a.ThemeKey
}

// SurfaceCycleKey returns the surface-cycle key with the default
// applied, or "" when the config pinned the surface with "-".
func (a *App) SurfaceCycleKey() string {
	switch a.SurfaceKey {
	case "":
		return "T"
	case "-":
		return ""
	}
	return a.SurfaceKey
}

// QuitKeyName returns the quit key with the default applied. ctrl+c
// quits too, whatever this says.
func (a *App) QuitKeyName() string {
	if a.QuitKey == "" {
		return "q"
	}
	return a.QuitKey
}

// SuspendKeyName returns the suspend key with the default applied, or
// "" when the config turned suspending off with "-".
func (a *App) SuspendKeyName() string {
	switch a.SuspendKey {
	case "":
		return "ctrl+z"
	case "-":
		return ""
	}
	return a.SuspendKey
}

// HelpKeyName returns the help-overlay key with the default applied.
func (a *App) HelpKeyName() string {
	if a.HelpKey == "" {
		return "?"
	}
	return a.HelpKey
}

// EscPopsScreens reports whether esc goes back one screen.
func (a *App) EscPopsScreens() bool { return a.EscPops == nil || *a.EscPops }

// OutputConsoleKey returns the console key with the default applied, or
// "" when the config disabled it with "-". Callers use this rather than
// reading OutputKey so the default lives in one place.
func (a *App) OutputConsoleKey() string {
	switch a.OutputKey {
	case "":
		return "o"
	case "-":
		return ""
	}
	return a.OutputKey
}

// MergeChild names a child source plus the tags merge should inject
// into every row that originated from that child. Tags are key/value
// strings written at the top level of each map-shaped item — same
// substrate as the legacy TagField but with arbitrary keys and values
// instead of one literal source-name.
//
// Order in the parent `children:` list determines child fetch order
// (mirrors the legacy `sources:` order), so deterministic UIs that
// depend on row order get the same shape under both forms.
type MergeChild struct {
	// Source is the name of a data source defined elsewhere in
	// the config. Required.
	Source string `yaml:"source"`
	// Tags are injected into every map-shaped row produced by this
	// child. Existing keys on the row survive — tagging is purely
	// additive. Non-map rows (scalars, arrays) pass through
	// untouched, same as TagField.
	Tags map[string]string `yaml:"tags,omitempty"`
}

// Parameter declares one typed input slot on a data source. Callers
// bind values; the source references them with ${params.<name>}.
//
// Today's POC schema is minimal — `type` is informational (`string`
// covers all current uses); `required` + `default` are mutually
// exclusive (a default makes a param effectively optional). Validation
// rules, complex types, and computed defaults are deferred until a
// concrete need surfaces.
type Parameter struct {
	// Type is the value's data type: string (default), int, bool,
	// duration. It also PICKS THE FORM WIDGET when this parameter has
	// to be collected from the user (an action input nobody bound):
	// bool renders a yes/no toggle, everything else a text input,
	// unless Options is set — then it's a select regardless of type.
	//
	// Note this is the data type, not the widget name. There is
	// deliberately no `type: select`: "one of these strings" is a
	// string that happens to have Options, and conflating the two axes
	// is what made the old Prompt schema need both a Type and an
	// InitialIdx.
	Type string `yaml:"type,omitempty"`
	// Required means callers MUST supply a value before the source or
	// action can run. Mutually exclusive with Default. For an action
	// input, "supply" means either a bind: entry at the call site or a
	// value typed into the generated form.
	Required bool `yaml:"required,omitempty"`
	// Default is the value used when no caller supplies one, and the
	// value a generated form field starts on. Setting Default implies
	// the param is optional. For type: bool use "true" / "false"; for
	// a param with Options, one of the option strings.
	Default string `yaml:"default,omitempty"`
	// Description shows up in --list / --describe / --list-actions
	// output. One-line summary.
	Description string `yaml:"description,omitempty"`
	// Segment marks the value as one URL path segment: in a url's path
	// it's fully escaped, "/" included, rather than keeping "/" so that
	// owner/repo spans two segments. An OpenAPI `in: path` parameter.
	Segment bool `yaml:"segment,omitempty"`

	// The remaining fields matter only when this parameter is rendered
	// as a form field. They're inert for wrangl --param binding.

	// Label is the form field's caption. Defaults to the param name.
	Label string `yaml:"label,omitempty"`
	// Placeholder is the empty-state hint inside a text input.
	Placeholder string `yaml:"placeholder,omitempty"`
	// Options turns the field into a select over these choices. Legal
	// for any Type; the chosen option is the value.
	Options []string `yaml:"options,omitempty"`
	// Mask renders typed characters as bullets. Display only: the value
	// substitutes, binds and os.Setenv's as the real string everywhere
	// else. It exists so an API token isn't typed in the clear on a
	// screen someone may be sharing — not as a secret-storage mechanism.
	//
	// A field rather than a Type, because Type is the DATA type and
	// masking is a rendering choice on a string. `type: password` would
	// put a widget name on the axis that otherwise holds string / int /
	// bool / duration, which is the conflation the Parameter schema
	// exists to avoid.
	Mask bool `yaml:"mask,omitempty"`
	// Order sorts fields in a generated form. Inputs live in a map, and
	// map iteration has no order — without this, a two-field form would
	// render its fields in a different sequence run to run. Ties break
	// alphabetically, so leaving Order unset everywhere is stable, just
	// alphabetical.
	Order int `yaml:"order,omitempty"`
	// Validate is an expression over `value` (the field's answer: a
	// string, or a bool for a yes/no field), true when it's acceptable.
	// Only where a form collects the value: action inputs and
	// app.prompts.
	Validate string `yaml:"validate,omitempty"`
	// Invalid is the message shown when Validate is false. Needs
	// Validate.
	Invalid string `yaml:"invalid,omitempty"`
}

// Confirm is a binding's `confirm:` — the message, and which button the
// modal starts on:
//
//	confirm: "Delete ${selection}?"
//	confirm: {message: "Restart ${selection}?", default: yes}
type Confirm struct {
	Message string `yaml:"message,omitempty"`
	// Default is "no" (the default: Cancel starts highlighted, the safe
	// side for a destructive action) or "yes".
	Default string `yaml:"default,omitempty"`
}

// UnmarshalYAML accepts the bare message or the map form.
func (c *Confirm) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&c.Message)
	}
	type plain Confirm
	return node.Decode((*plain)(c))
}

// MarshalYAML writes the short form back when there's no default.
func (c Confirm) MarshalYAML() (any, error) {
	if c.Default == "" {
		return c.Message, nil
	}
	type plain Confirm
	return plain(c), nil
}

// IsZero lets `omitempty` drop an unset confirm.
func (c Confirm) IsZero() bool { return c.Message == "" && c.Default == "" }

// Prompt is one field in the boot-time form (`app.prompts:`), which
// runs before any screen renders and os.Setenv's each value under its
// Key so ${env.<KEY>} resolves downstream.
//
// It is an ordered list rather than a map because a form has a reading
// order and boot prompts are usually a short deliberate sequence. The
// field vocabulary is Parameter's, inlined — one widget schema for boot
// prompts and action inputs alike.
//
// Action inputs are NOT prompts. An action declares typed `inputs:`;
// anything the call site doesn't bind is collected in a generated form
// built from those same Parameter fields. There is no separate
// ${prompt.*} namespace.
type Prompt struct {
	// Key names the env var the collected value is written to.
	Key       string `yaml:"key"`
	Parameter `yaml:",inline"`
}

// Node is a tagged-union layout node. Exactly one of VStack / HStack /
// ZStack / Component must be non-empty. Component is the name of a
// component defined in Config.Components.
type Node struct {
	VStack    []Item  `yaml:"vstack,omitempty"`
	HStack    []Item  `yaml:"hstack,omitempty"`
	ZStack    *ZStack `yaml:"zstack,omitempty"`
	Component string  `yaml:"component,omitempty"`
}

// Item is a child of a vstack or hstack. It carries a sizing hint (flex or
// fixed) plus an inlined Node. Exactly one of Flex / Fixed should be set;
// when both are zero, Flex=1 is assumed.
type Item struct {
	Flex  int `yaml:"flex,omitempty"`
	Fixed int `yaml:"fixed,omitempty"`
	Node  `yaml:",inline"`
}

// ZStack overlays Overlay on top of Base. Both fill the parent rect.
type ZStack struct {
	Base    Node `yaml:"base"`
	Overlay Node `yaml:"overlay"`
}

// Component is a leaf node — one of the supported tuilib components: list,
// table, logview, tree, inspector. Most fields are kind-specific; the
// validator rejects mismatched combinations.
type Component struct {
	// Type selects the component kind: list | table | logview | tree |
	// inspector.
	Type string `yaml:"type"`
	// Title sits on the component's pane border.
	Title string `yaml:"title,omitempty"`
	// Filterable enables the embedded '/' filter on list/table/inspector.
	// (For logview/tree, use Searchable.)
	Filterable bool `yaml:"filterable,omitempty"`
	// FilterPlaceholder is the empty-state hint inside the filter input.
	FilterPlaceholder string `yaml:"filter_placeholder,omitempty"`
	// InitialFilter pre-populates the filter value (and applies it).
	InitialFilter string `yaml:"initial_filter,omitempty"`
	// InitialCursor places the cursor at a specific row index on startup.
	InitialCursor int `yaml:"initial_cursor,omitempty"`

	// Windowed is derived, not authored: Config.Validate sets it on a
	// table whose `source:` names an entry declaring `window:`. It rides
	// on the component (rather than being looked up at build time)
	// because buildTable only ever sees the component — and because a
	// pushed screen's cloned component needs to stay windowed without
	// re-deriving anything.
	//
	// A windowed table holds a sparse slice of a larger set, so it
	// filters and sorts remotely and paints unloaded rows as
	// placeholders. See WindowConfig.
	Windowed bool `yaml:"-"`
	// Spanned is derived alongside Windowed: set on a table whose source
	// is Anchored (`window.cursor:`). A span table holds a contiguous run
	// of rows grown at either end, keyed by cursor plus mark_key, so
	// marking works there and sorting doesn't (the order is the walk's).
	Spanned bool `yaml:"-"`

	// Source names the data entry this component is bound to. The
	// entry can be any kind (leaf source or pipeline operator) —
	// after the sources/pipelines unification, components don't
	// distinguish between them at the schema level. When Source is
	// set, the static Items/Rows/Fields are ignored and the
	// component is populated by the entry's response after each
	// fetch. Use Item (list), per-column Value (table), or per-field
	// Path (inspector) to map from response shape to component
	// shape.
	Source string `yaml:"source,omitempty"`
	// Item is the dot-path used by a list bound to a data source to pluck
	// the display string for each element of the iterable root.
	Item string `yaml:"item,omitempty"`

	// Colors overrides individual theme tokens on this component. Unset
	// fields fall through to the theme. Color values accept named colors
	// (red, green, gray, bright_red, ...), 0-255 palette indices ("160"),
	// or hex strings ("#ff8800").
	Colors *Colors `yaml:"colors,omitempty"`

	// ColorRules drive data-aware coloring for components with a single
	// value stream — list items and logview lines — and for an `auto:
	// true` inspector's leaves, scoped by each rule's Path. (For table,
	// rules live per Column; for a declared inspector, per
	// InspectorField.) Rules
	// evaluate in order, first match wraps the rendered text with
	// ansi.CellColor.
	ColorRules []ColorRule `yaml:"color_rules,omitempty"`

	// Markable turns on multi-select: the component grows a mark
	// gutter and binds x / X / A / D (toggle, range-extend from the
	// last mark, all, none). Supported on list, table and tree; a
	// load error anywhere else, because tuilib ships no marking there
	// and a mark key that quietly did nothing would read as broken.
	//
	// Marks are held by KEY, never by index, so a poll that reorders
	// rows between marking and acting can't slide the selection onto
	// neighbours. Where that key comes from depends on the kind — see
	// MarkKey.
	Markable bool `yaml:"markable,omitempty"`
	// MarkKey is the dot-path to a stable per-row identity, and is
	// REQUIRED on a source-bound markable table. It is read from the
	// original source item, not the rendered cells, so the identity
	// can be a field the table never displays (`metadata.uid`, `id`,
	// a self-link) — usually the right one.
	//
	// It is deliberately not defaulted to the first column. That
	// fails two ways, both silent and data-dependent: a non-unique
	// first column (pods named the same across namespaces) collapses
	// two rows onto one key, so marking one marks both; and a
	// volatile one (AGE, STATUS, RESTARTS) changes on the next poll,
	// so the user's marks evaporate. tuilib protects against index
	// drift; nothing can protect against a key that isn't stable.
	// One load error the author fixes once beats a selection that
	// goes wrong at 2am.
	//
	// Not accepted on the kinds that already have an identity: a
	// list keys on its item string, a tree on a node's path (the
	// same path it uses for expansion state), and a static table on
	// the row's position, which cannot drift because nothing
	// repolls it. Setting it there means the author expected it to
	// do something.
	//
	// Distinct from RowKey below, which changes how a STREAMING
	// table inserts rows. They can differ, and setting one must not
	// silently do the other's job.
	MarkKey Path `yaml:"mark_key,omitempty"`

	// Activity makes rows show a spinner while the data says work is
	// running on them — a pod Pending, a sync Running, a job queued. The
	// server's data is the truth: every fetch re-evaluates every row. See
	// Activity. Table, list and tree only, bound to a fetched or polled
	// source.
	Activity *Activity `yaml:"activity,omitempty"`

	// list fields
	Items []string `yaml:"items,omitempty"`

	// menu fields. A menu's `items:` are maps, a list's strings, so the
	// key is routed by `type:` when the component is decoded (see
	// UnmarshalYAML); MenuItems has no key of its own.
	MenuItems []MenuItem `yaml:"-"`

	// table fields
	Columns     []Column `yaml:"columns,omitempty"`
	Rows        [][]any  `yaml:"rows,omitempty"`
	InitialSort *Sort    `yaml:"initial_sort,omitempty"`
	// SortDebounce is how long a windowed table waits for sort input to
	// go quiet before asking the source for a new order, so stepping
	// through columns with [ / ] sends one request instead of one per
	// keypress. A duration string; empty is tuilib's default and "0"
	// commits every change at once. Only windowed tables sort remotely,
	// so it's a load error anywhere else.
	SortDebounce string `yaml:"sort_debounce,omitempty"`
	// LoadingLabel is shown beside the spinner while a list, table or
	// tree has no data yet. Templated like Title.
	LoadingLabel string `yaml:"loading_label,omitempty"`
	// LineNumbers numbers a logview's lines in a gutter.
	LineNumbers bool `yaml:"line_numbers,omitempty"`
	// Gutter: false hides an eventlog's position gutter.
	Gutter *bool `yaml:"gutter,omitempty"`
	// NewFor is how long an eventlog marks items that just loaded, a
	// duration; "-" never marks them.
	NewFor string `yaml:"new_for,omitempty"`
	// MaxRows caps the table when bound to a streaming source — each
	// arriving JSON frame is prepended as a new row, oldest rows
	// dropped past this size. 0 (default) implies 100 for streaming
	// tables (unbounded growth would eat memory); ignored for
	// non-streaming bindings and for keyed-upsert mode (see RowKey).
	// Set explicitly to override or to -1 for truly unbounded.
	MaxRows int `yaml:"max_rows,omitempty"`
	// RowKey turns a streaming-bound table into a keyed-upsert view —
	// the L1 order-book / status-table / "one row per X" pattern. The
	// dot-path picks a key out of each event; when an event arrives
	// whose key matches an existing row, that row is updated in
	// place (cursor stays put). When the key is new, the row appends.
	// Without RowKey, streaming events prepend to a ring buffer
	// (live-tape pattern). MaxRows is ignored in keyed mode — row
	// count is naturally bounded by the number of distinct keys.
	RowKey Path `yaml:"row_key,omitempty"`

	// eventlog fields. An eventlog binds only to a windowed source; each
	// item draws as the lines of its Text.
	//
	// Key is the dot-path to each item's identity: what enter hands an
	// action as ${selection}, and what dedupes items. Required.
	Key Path `yaml:"key,omitempty"`
	// Text is the dot-path to an item's text, split on newlines. An empty
	// value draws as a dim "· no output" line — the item still happened.
	// Required.
	Text Path `yaml:"text,omitempty"`
	// Mark is an optional dot-path shown as-is in the gutter, normally
	// the server's timestamp.
	Mark Path `yaml:"mark,omitempty"`
	// Start is where the view opens once the source isn't growing:
	// "oldest" (default) or "newest". A growing source always opens at
	// the newest item and follows.
	Start string `yaml:"start,omitempty"`
	// MaxItems caps the items held; the end furthest from the view is
	// trimmed. Zero is tuilib's default.
	MaxItems int `yaml:"max_items,omitempty"`

	// logview fields
	Lines      []string `yaml:"lines,omitempty"`
	Searchable bool     `yaml:"searchable,omitempty"`
	MaxLines   int      `yaml:"max_lines,omitempty"`
	FilterMode bool     `yaml:"filter_mode,omitempty"`
	// InitialQuery pre-populates the search query on logview / tree /
	// textview.
	InitialQuery string `yaml:"initial_query,omitempty"`

	// textview fields
	// Content seeds the initial body. Overridden by SetContent when the
	// component is source-bound. Static-content mode is handy for help
	// panes, licence text, or any doc you want available in-app without
	// a fetch.
	Content string `yaml:"content,omitempty"`
	// Wrap toggles word-wrap for textview. Default off matches tuilib's
	// zero-value default; wrap is also runtime-toggleable via `w`.
	Wrap bool `yaml:"wrap,omitempty"`

	// tree fields
	Root *TreeNode `yaml:"root,omitempty"`
	// Label is the dot-path (or fallback chain) picking each leaf's
	// display label from a source-bound tree's items. Required when
	// `type: tree` binds a `source:`; ignored for static-root trees.
	// Same semantics as list.Item and table.Column.Value.
	Label Path `yaml:"label,omitempty"`
	// GroupBy is the dot-path bucketing a flat iterable into named
	// parent nodes — useful for kubectl-shape data where a single
	// list of resources should render categorized by kind. Buckets
	// preserve first-appearance order; each item lands under the
	// parent whose label equals its GroupBy value (stringified).
	// Optional — when empty, all items become direct children of
	// the root. Mutually exclusive with Children.
	GroupBy Path `yaml:"group_by,omitempty"`
	// Children is the dot-path on each node pointing to its list of
	// child nodes. Enables recursive walking of a nested source
	// response — filesystem trees, org charts, k8s owner-reference
	// graphs, any structure where each record already knows its
	// descendants. When Children is set, GroupBy is ignored. The
	// source's response can be either a single root node (map) or
	// a list of top-level nodes; nodes with a missing / empty
	// Children path are leaves.
	Children Path `yaml:"children,omitempty"`
	// RootLabel is the display label for the root node of a source-
	// bound tree. Supports ${selection.*} / ${env.*} / ${prompt.*}
	// substitution. Defaults to the component's Title when empty;
	// falls back to the source name if both are empty. Kept stable
	// across data refreshes so tuilib.tree.SetRoot's expanded-state
	// preservation actually hits — the label is the key.
	RootLabel string `yaml:"root_label,omitempty"`

	// inspector fields
	Fields []InspectorField `yaml:"fields,omitempty"`
	// Auto opts a source-bound inspector into deriving its field tree
	// from the fetched data via inspector.FromAny. Fields is ignored
	// when Auto is true — the user is either declaring the record
	// shape or asking for whatever-comes-back, not both. Handles
	// nested maps and arrays natively (feature C from the tui-builder
	// integration batch), so `map[string]any` / `[]any` no longer
	// stringify to `map[...]` under a scalar field.
	Auto bool `yaml:"auto,omitempty"`

	// shared hierarchical fields (tree, inspector). InitialDepth pre-
	// expands every node whose depth is < InitialDepth: 0 = root only,
	// 1 = root expanded, 2 = root + first level, …
	InitialDepth int `yaml:"initial_depth,omitempty"`

	// OnCursor makes this component reactive to another component's
	// cursor. The driver's RowFocusedMsg triggers a re-bind of the
	// target's source parameters via the Bind map (templates evaluated
	// against the driver's current focused row via ${cursor.*}), then
	// a re-fetch through the source's param cache. Used to build
	// "table on top, detail below" interfaces where scrolling the top
	// pane refreshes the bottom.
	OnCursor *OnCursor `yaml:"on_cursor,omitempty"`
	// OnInput rebinds this component's source parameters from inputs
	// on the screen (${input.NAME}), refetching when one
	// commits. For a component with no cursor driver; ${input.*} also
	// works inside on_cursor.bind.
	OnInput *OnInput `yaml:"on_input,omitempty"`

	// input:
	//
	// Initial is the value bound before anything is committed: the
	// input's text (templated with ${env.*}).
	Initial string `yaml:"initial,omitempty"`
	// Placeholder is shown in an empty input.
	Placeholder string `yaml:"placeholder,omitempty"`
	// CharLimit caps an input's length; 0 is no limit.
	CharLimit int `yaml:"char_limit,omitempty"`
	// Mask shows an input's characters as bullets.
	Mask bool `yaml:"mask,omitempty"`
}

// OnInput is a component's `on_input:` — source parameters filled from
// inputs on the same screen:
//
//	on_input:
//	  bind: {q: "${input.search}"}
type OnInput struct {
	Bind map[string]string `yaml:"bind"`
}

// InputHeight is an input's height in rows: a bordered
// one-line field. A layout item holding one defaults to it.
const InputHeight = 3

// InputKinds are the component kinds that hold a value other components
// read as ${input.NAME}.
var InputKinds = []string{"input"}

// Activity is a component's `activity:` block: which field says what a
// row is doing, and which of its values mean "busy".
//
//	activity:
//	  status: status.phase           # the field; shown beside the spinner
//	  busy: [Pending, Terminating]   # these values are busy, or…
//	  busy_when: 'observedGeneration < generation'   # …an expression
//	  column: Status                 # table only: where the spinner draws
type Activity struct {
	// Status is the dot-path to the field that says what a row is doing.
	// Its value is the label shown beside the spinner while busy.
	Status Path `yaml:"status,omitempty"`
	// Busy lists the Status values that mean work is running. Exactly
	// one of Busy and BusyWhen.
	Busy []string `yaml:"busy,omitempty"`
	// BusyWhen is an expression over the row's item, true while busy.
	BusyWhen string `yaml:"busy_when,omitempty"`
	// Column is the table column the spinner replaces. Defaults to the
	// column whose `value:` is Status.
	Column string `yaml:"column,omitempty"`
	// Revision is the dot-path to a value that moves when work on the
	// row finishes, so a request whose status ends where it began still
	// reads as done (e.g. metadata.resourceVersion).
	Revision Path `yaml:"revision,omitempty"`
}

// OnCursor wires a component to another component's cursor state.
// Driver may be a table, list, or tree — all three emit tuilib
// focus-change messages (table.RowFocusedMsg from v0.16.0;
// list.SelectedChangedMsg and tree.SelectedChangedMsg from v0.17.0).
// The pattern:
//
//	inspector:
//	  type: inspector
//	  source: pod_detail
//	  auto: true
//	  on_cursor:
//	    source: pods_table            # driver component name
//	    bind:
//	      name:      ${cursor.Name}   # driver row cells feed the target
//	      namespace: ${cursor.Namespace} # source's params
//
// Bind templates can reference ${cursor.*} (the driver's current row)
// alongside ${env.*} — same substitution as everywhere else, minus
// selection/prompt which don't apply mid-screen.
type OnCursor struct {
	// Source names the driver component in the same screen's layout.
	Source string `yaml:"source"`
	// Bind maps destination-source parameter names to templates
	// evaluated against the driver's current cursor. Values support
	// ${cursor.*} and ${env.*}. Every declared param in the target
	// source's Parameters map should have an entry; the fetcher
	// substitutes an empty string for unresolved cells so the URL
	// stays well-formed even when the cursor lands on a row missing
	// a referenced column.
	Bind map[string]string `yaml:"bind,omitempty"`
}

// Sort declares an initial table sort. Column may be a column title
// (case-insensitive prefix match) or a 1-based column number; the column
// must be Sortable.
type Sort struct {
	Column string `yaml:"column"`
	Desc   bool   `yaml:"desc,omitempty"`
}

// Column declares one table column. Width sizing modes mirror table.Column:
// Width>0 fixed, Width==0 content-auto, Flex>0 expands.
type Column struct {
	Title    string `yaml:"title"`
	Width    int    `yaml:"width,omitempty"`
	Flex     int    `yaml:"flex,omitempty"`
	MaxWidth int    `yaml:"max_width,omitempty"`
	Align    string `yaml:"align,omitempty"` // left | right | center
	// Sortable makes the column sortable. Unset, a windowed source's
	// `sort_fields:` decides; an explicit false opts a listed column
	// out. See IsSortable.
	Sortable *bool `yaml:"sortable,omitempty"`
	// Sort picks the comparator when Sortable is true.
	//   "" / "string"  case-insensitive lex on the ANSI-stripped cell (default)
	//   "number"       strconv.ParseFloat after stripping commas
	//   "si"           number + K/M/B/G/T suffix (1K=1e3, 1M=1e6, …)
	Sort string `yaml:"sort,omitempty"`
	// Value is the dot-path (or fallback chain of dot-paths) used by a
	// data-source-bound table to pluck the cell from each iterable-root
	// element. A scalar string ("name.common") is the common case; a
	// list of strings is tried in order and the first non-empty result
	// wins — useful for kube-style computed fields where the
	// authoritative value lives under different keys depending on
	// state (e.g. container waiting reason → terminated reason →
	// pod phase).
	Value Path `yaml:"value,omitempty"`
	// ColorRules apply data-driven coloring per cell in this column.
	// Rules are evaluated in order; the first match wraps the cell value
	// with ansi.CellColor (preserves the selected-row background). When
	// no rule matches the cell is rendered plain. See ColorRule for the
	// `when:` syntax.
	ColorRules []ColorRule `yaml:"color_rules,omitempty"`
	// Bold renders the column's cells bold, outside any color rule's
	// color, so the selected-row background still passes through.
	Bold bool `yaml:"bold,omitempty"`
	// Hidden opts the column out of rendering while keeping it in the
	// row payload — it still participates in filter matching AND still
	// shows up in Selected() / RowFocusedMsg cells. This is the
	// "identity column" pattern: bind ${cursor.Namespace} against a
	// hidden Namespace column so a drilldown gets the value without
	// giving up screen real estate. Passed through to tuilib's
	// table.Column.Hidden (shipped in v0.16.0).
	Hidden bool `yaml:"hidden,omitempty"`
	// Metric draws the cell as a badge, ratio, progress bar or sparkline
	// from one or more paths, instead of the text at `value:`.
	Metric *Metric `yaml:"metric,omitempty"`
	// Distinct supplies the values a windowed table's filter suggests for
	// this column, which otherwise come only from the page that's loaded.
	Distinct *Distinct `yaml:"distinct,omitempty"`
}

// IsSortable reports whether the column sorts: `sortable:` as written,
// or as a windowed source's `sort_fields:` set it at load.
func (c Column) IsSortable() bool { return c.Sortable != nil && *c.Sortable }

// Metric is `metric:` on a table column or an inspector field: an inline
// summary drawn by tuilib's pkg/metrics. Exactly one kind key is set, and
// its inputs are dot-paths in the order tuilib's function takes them.
// Anything computed belongs in a derive operator, not here.
//
//	metric: {ratio: [status.readyReplicas, spec.replicas]}
//	metric: {badge: [ok, warn, down]}
//	metric: {bar: cpu_pct, max: 100, color: blue}
//	metric: {spark: latency_series}
type Metric struct {
	// Badge is three paths: the ok, warn and down counts ("12✓ 3⚠ 1✗").
	Badge []string `yaml:"badge,omitempty"`
	// Ratio is two paths: done and total ("3/5", colored by completion).
	Ratio []string `yaml:"ratio,omitempty"`
	// Bar is the path to a value drawn as a progress bar against Max.
	Bar string `yaml:"bar,omitempty"`
	// Spark is the path to a list of numbers drawn as a sparkline.
	Spark string `yaml:"spark,omitempty"`
	// Max is the bar's full value: a number, or a path to one. Required
	// with Bar.
	Max string `yaml:"max,omitempty"`
	// Width is the bar's or sparkline's width in cells. Defaults to the
	// column's width, else 10.
	Width int `yaml:"width,omitempty"`
	// Color fixes a bar's or sparkline's color (a color name or a 0–255
	// index) instead of tuilib's severity colors.
	Color string `yaml:"color,omitempty"`
}

// Kind names the metric's one kind key, or "" when none (or several)
// are set.
func (m *Metric) Kind() string {
	kinds := []struct {
		name string
		set  bool
	}{{"badge", m.Badge != nil}, {"ratio", m.Ratio != nil}, {"bar", m.Bar != ""}, {"spark", m.Spark != ""}}
	kind := ""
	for _, k := range kinds {
		if k.set {
			if kind != "" {
				return ""
			}
			kind = k.name
		}
	}
	return kind
}

// FirstInput is the path whose raw value `${selection.<col>}` captures:
// a metric column's glyphs are no use in a URL or argv.
func (m *Metric) FirstInput() string {
	switch m.Kind() {
	case "badge":
		return m.Badge[0]
	case "ratio":
		return m.Ratio[0]
	case "bar":
		return m.Bar
	case "spark":
		return m.Spark
	}
	return ""
}

// validate checks the metric's own shape.
func (m *Metric) validate(path string) error {
	n := 0
	for _, set := range []bool{m.Badge != nil, m.Ratio != nil, m.Bar != "", m.Spark != ""} {
		if set {
			n++
		}
	}
	if n != 1 {
		return fmt.Errorf("%s: set exactly one of badge, ratio, bar, spark", path)
	}
	switch m.Kind() {
	case "badge":
		if len(m.Badge) != 3 {
			return fmt.Errorf("%s.badge: needs three paths (ok, warn, down), got %d", path, len(m.Badge))
		}
	case "ratio":
		if len(m.Ratio) != 2 {
			return fmt.Errorf("%s.ratio: needs two paths (done, total), got %d", path, len(m.Ratio))
		}
	case "bar":
		if m.Max == "" {
			return fmt.Errorf("%s: a bar needs `max:` (a number or a path)", path)
		}
	}
	if m.Max != "" && m.Kind() != "bar" {
		return fmt.Errorf("%s: `max:` only applies to a bar", path)
	}
	if k := m.Kind(); (m.Color != "" || m.Width != 0) && k != "bar" && k != "spark" {
		return fmt.Errorf("%s: `color:` and `width:` only apply to a bar or a sparkline (a %s colors itself and sizes to its text)", path, k)
	}
	if m.Width < 0 {
		return fmt.Errorf("%s.width: can't be negative", path)
	}
	return nil
}

// Distinct is a column's `distinct:` — a fixed list of values, or a
// source whose answer is that list:
//
//	distinct: [Running, Pending, Failed]
//	distinct: {source: phases}
type Distinct struct {
	Values []string `yaml:"-"`
	// Source names a data entry returning a list of strings. It is
	// fetched (and polled) alongside the table.
	Source string `yaml:"source,omitempty"`
}

// UnmarshalYAML accepts the list form or the `{source:}` form.
func (d *Distinct) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.SequenceNode {
		return node.Decode(&d.Values)
	}
	type plain Distinct
	return node.Decode((*plain)(d))
}

// ColorRule pairs a `when:` matcher with a `color:`. Recognised `when:`
// syntax: exact case-insensitive string, "~regex", numeric comparison
// ("> 5", "<= 10", "== 0", "!= 0", with optional K/M/B/G/T suffix on
// the right-hand side), or empty (always — useful as a terminal default
// rule).
type ColorRule struct {
	When  string `yaml:"when,omitempty"`
	Color string `yaml:"color"`
	// Path scopes a rule on an `auto: true` inspector to the fields at a
	// dot-path from the record root ("status", "items.*.state"); "*"
	// matches any one key or index. Empty matches every leaf. Not valid
	// elsewhere: a column or a field already says where.
	Path string `yaml:"path,omitempty"`
}

// TreeNode is a node in a tree component's root. Children may be empty
// for leaves. Cycle detection is not performed — define a DAG only.
type TreeNode struct {
	Label    string      `yaml:"label"`
	Children []*TreeNode `yaml:"children,omitempty"`
}

// InspectorField is one entry in an inspector component — a label / value
// pair with optional nested children that render as an expandable subtree.
// Pass an empty Value when the field is just a header for its Children.
// When the inspector is data-source-bound, Path overrides Value: the
// resolved dot-path into the source response becomes the displayed value.
type InspectorField struct {
	Label string `yaml:"label"`
	Value string `yaml:"value,omitempty"`
	Path  string `yaml:"path,omitempty"`
	// ColorRules wrap this field's rendered value with ansi.CellColor
	// when a rule matches. Same syntax as Column.ColorRules.
	ColorRules []ColorRule      `yaml:"color_rules,omitempty"`
	Children   []InspectorField `yaml:"children,omitempty"`
	// Metric draws the value as a badge, ratio, bar or sparkline read
	// from the inspector's data, in place of Value / Path.
	Metric *Metric `yaml:"metric,omitempty"`
}

// Colors is the per-component palette override. Each field maps to one
// tuilib component Options field; only fields the component understands
// are consulted (e.g. Header/SelectedBG apply to tables, Label/Value
// apply to inspectors). Unset fields fall through to the theme.
type Colors struct {
	// All panes:
	BorderActive   string `yaml:"border_active,omitempty"`
	BorderInactive string `yaml:"border_inactive,omitempty"`
	Spinner        string `yaml:"spinner,omitempty"`

	// list:
	Selected string `yaml:"selected,omitempty"`

	// table:
	SelectedFG      string `yaml:"selected_fg,omitempty"`
	SelectedBG      string `yaml:"selected_bg,omitempty"`
	Header          string `yaml:"header,omitempty"`
	Cell            string `yaml:"cell,omitempty"`
	ColumnSeparator string `yaml:"column_separator,omitempty"`
	HeaderRule      string `yaml:"header_rule,omitempty"`

	// inspector:
	Label string `yaml:"label,omitempty"`
	Value string `yaml:"value,omitempty"`

	// inspector / logview / tree:
	Match         string `yaml:"match,omitempty"`
	CurrentLineBG string `yaml:"current_line_bg,omitempty"`

	// list / table / tree: the ✓ on a marked row off the cursor.
	Mark string `yaml:"mark,omitempty"`
	// logview / eventlog: the line-number or position gutter.
	Gutter string `yaml:"gutter,omitempty"`
	// eventlog: positions of items that just loaded.
	New string `yaml:"new,omitempty"`
}

// MenuItem is one entry in a `type: menu` component: a screen to open,
// under an optional group heading.
type MenuItem struct {
	// Label is the entry's text, and what the filter matches (with Group).
	Label string `yaml:"label"`
	// Screen names the screen in tui.screens that choosing the item pushes.
	Screen string `yaml:"screen"`
	// Group files the item under a heading. Headings appear only when the
	// menu's items name two or more groups.
	Group string `yaml:"group,omitempty"`
	// Description is drawn dimmed beside the label, cut off when space
	// runs out. Not searched by the filter.
	Description string `yaml:"description,omitempty"`
	// Bind fills the destination screen's source `parameters:`, as a push
	// binding's bind: does. Values are literals or ${env.*}: a menu has no
	// selection to read.
	Bind map[string]string `yaml:"bind,omitempty"`
}

// UnmarshalYAML decodes a component, sending `items:` to MenuItems when
// the component is a menu and to Items otherwise.
func (c *Component) UnmarshalYAML(n *yaml.Node) error {
	type plain Component
	if n.Kind != yaml.MappingNode {
		return n.Decode((*plain)(c))
	}
	var kind string
	var items *yaml.Node
	rest := *n
	rest.Content = nil
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Value == "type" {
			kind = v.Value
		}
		if k.Value == "items" {
			items = v
		}
	}
	if kind != "menu" || items == nil {
		return n.Decode((*plain)(c))
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value != "items" {
			rest.Content = append(rest.Content, n.Content[i], n.Content[i+1])
		}
	}
	if err := rest.Decode((*plain)(c)); err != nil {
		return err
	}
	return items.Decode(&c.MenuItems)
}

// FilterOpNames are the comparisons filter_ops and a `filters:` map
// entry can name, as the filter bar types them: name:x, name=x, name!=x,
// year>x, year>=x, year<x, year<=x.
var FilterOpNames = []string{"contains", "eq", "ne", "gt", "gte", "lt", "lte"}

// UnmarshalYAML decodes a window, splitting `filters:` into string
// entries (Filters) and map entries (FilterColumnOps).
func (w *WindowConfig) UnmarshalYAML(n *yaml.Node) error {
	type plain WindowConfig
	if n.Kind != yaml.MappingNode {
		return n.Decode((*plain)(w))
	}
	rest := *n
	rest.Content = nil
	var filters *yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "filters" && n.Content[i+1].Kind == yaml.MappingNode {
			filters = n.Content[i+1]
			continue
		}
		rest.Content = append(rest.Content, n.Content[i], n.Content[i+1])
	}
	if err := rest.Decode((*plain)(w)); err != nil {
		return err
	}
	if filters == nil {
		return nil
	}
	for i := 0; i+1 < len(filters.Content); i += 2 {
		title, v := filters.Content[i].Value, filters.Content[i+1]
		if v.Kind == yaml.MappingNode {
			var ops map[string]string
			if err := v.Decode(&ops); err != nil {
				return fmt.Errorf("filters.%s: %w", title, err)
			}
			if w.FilterColumnOps == nil {
				w.FilterColumnOps = map[string]map[string]string{}
			}
			w.FilterColumnOps[title] = ops
			continue
		}
		var dest string
		if err := v.Decode(&dest); err != nil {
			return fmt.Errorf("filters.%s: %w", title, err)
		}
		if w.Filters == nil {
			w.Filters = map[string]string{}
		}
		w.Filters[title] = dest
	}
	return nil
}
