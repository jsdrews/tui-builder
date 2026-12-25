package config

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/jsdrews/tui-builder/internal/expr"
)

// Load reads a YAML file at path, or stdin when path is "-", and returns
// a validated Config. A config from stdin resolves an app.env `from:`
// file against the working directory. Load-time
// warnings (an env var referenced but unset and undeclared) go to stderr,
// which is right before a TUI has the screen and wrong after: see LoadTo.
func Load(path string) (*Config, error) { return LoadTo(path, stderr) }

// LoadTo is Load with its warnings written to warn instead of stderr —
// for a caller that loads while a TUI owns the terminal, where a stray
// stderr line paints over the screen. The example launcher is one.
func LoadTo(path string, warn io.Writer) (*Config, error) {
	b, err := read(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	dir := filepath.Dir(path)
	if path == "-" {
		path, dir = "stdin", "."
	}
	var root yaml.Node
	if err := yaml.Unmarshal(b, &root); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	var c Config
	if len(root.Content) > 0 {
		if err := root.Decode(&c); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	// Presets decode strictly: an unknown key there is an error, not
	// silently dropped. Then fold them into the sources that extend
	// them, before anything below looks at a source.
	if err := checkStrict(&root); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	if err := resolvePresets(&c.Data); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	// Desugar `pipe:` chains before validation runs.
	if err := ExpandSourcesPipe(c.Data.Sources); err != nil {
		return nil, fmt.Errorf("expand %s: %w", path, err)
	}
	// Hoist inline action declarations into the top-level registry, so
	// validation (and everything after it) sees exactly one shape.
	if err := hoistInlineActions(&c); err != nil {
		return nil, fmt.Errorf("expand %s: %w", path, err)
	}
	if err := resolveActionPresets(&c); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	c.titleRoot()
	// Keep each auth secret's template as written, so a run-time "is
	// empty" error can name the env var behind it.
	for _, s := range c.Data.Sources {
		if s != nil && s.Auth != nil {
			s.Auth.captureTemplates()
		}
	}
	for _, a := range c.Actions {
		if a != nil && a.Auth != nil {
			a.Auth.captureTemplates()
		}
	}
	// Env-var check runs after Validate so schema errors surface
	// first. Applies defaults, errors on missing required vars,
	// warns on undeclared-and-unset references.
	if err := checkEnvTo(&c, warn); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.dir = dir
	if abs, err := filepath.Abs(c.dir); err == nil {
		c.dir = abs
	}
	return &c, nil
}

// titleRoot gives an untitled first screen app.title, so the breadcrumb
// above it isn't blank.
func (c *Config) titleRoot() {
	root := &c.TUI.Screen
	if len(c.TUI.Screens) > 0 {
		root = c.TUI.Screens[c.TUI.Initial]
	}
	if root != nil && root.Title == "" {
		root.Title = c.App.Title
	}
}

// stdin is what Load reads for the path "-". Overridable in tests.
var stdin io.Reader = os.Stdin

// read is the config's bytes: the file at path, or stdin for "-". Stdin
// is used up once it's read, so an app.env `from:` command, which would
// otherwise read it for a password prompt, reads the terminal instead.
func read(path string) ([]byte, error) {
	if path != "-" {
		return os.ReadFile(path)
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		return nil, err
	}
	if tty, err := os.Open("/dev/tty"); err == nil {
		envStdin = tty
	} else {
		envStdin = strings.NewReader("")
	}
	return b, nil
}

// Validate walks the config and returns the first structural error found.
// Per-entry checks delegate to each Source's Validate method; cross-
// entry checks (upstream resolution, cycle detection, join-lookup
// constraints, component bindings) walk the unified Sources map.
func (c *Config) Validate() error {
	// 0. Boot-time prompts. Same shape as an action's, and until now the
	//    only list of prompts nothing checked.
	if err := validatePrompts(c.App.Prompts, "app.prompts"); err != nil {
		return err
	}
	// 0b. App chrome. Presentation only, but both halves fail quietly
	//     when they're wrong — see validateChrome.
	if err := validateShell(&c.App); err != nil {
		return err
	}
	if err := validateChrome(&c.App); err != nil {
		return err
	}
	// 1. Per-entry structural validation.
	for name, s := range c.Data.Sources {
		if s == nil {
			return fmt.Errorf("data.sources.%s: empty entry", name)
		}
		if err := s.Validate("data.sources." + name); err != nil {
			return err
		}
		if err := checkParamTokens(s, "data.sources."+name); err != nil {
			return err
		}
	}
	// 2. Upstream resolution + cycle detection across the source graph.
	if err := validateSourceUpstreams(c.Data.Sources); err != nil {
		return err
	}
	// 3. Join lookups must reference leaf entries that declare parameters
	//    (so per-row BindParams has something to bind to).
	if err := validateJoinLookups(c.Data.Sources); err != nil {
		return err
	}
	// 4. Action definitions (post-hoist, so inline declarations are
	//    covered too).
	if err := validateActionDefs(c.Actions); err != nil {
		return err
	}
	// 5. Component bindings: `source:` must name an entry.
	for name, comp := range c.TUI.Components {
		if comp == nil {
			return fmt.Errorf("tui.components.%s: empty definition", name)
		}
		if err := comp.validate("tui.components." + name); err != nil {
			return err
		}
		if ref := comp.Source; ref != "" {
			entry, ok := c.Data.Sources[ref]
			if !ok {
				return fmt.Errorf("tui.components.%s: source %q not defined in data.sources%s", name, ref, presetHint(c.Data.Presets, ref))
			}
			if err := bindWindowed(name, comp, ref, entry); err != nil {
				return err
			}
		}
		// An Anchored source says where it starts with window.anchor;
		// a second, conflicting knob on the component would only confuse.
		if comp.Type == "eventlog" && comp.Start != "" && isAnchored(c.Data.Sources[comp.Source]) {
			return fmt.Errorf("tui.components.%s: `start:` doesn't apply to an Anchored source — set `window.anchor: newest|oldest` on %q instead", name, comp.Source)
		}
		// An eventlog has no whole-set mode: it exists to page through
		// what's too big to hold.
		if comp.Type == "eventlog" && !comp.Windowed {
			return fmt.Errorf("tui.components.%s: an eventlog binds only to a source that declares `window:` (a stream or a whole response belongs in a logview)", name)
		}
		// max_items caps what's resident, which only an eventlog or a
		// span table holds a bounded run of.
		if comp.MaxItems != 0 && comp.Type != "eventlog" && !comp.Spanned {
			return fmt.Errorf("tui.components.%s: `max_items:` applies to an eventlog or a table over an Anchored source", name)
		}
		// A local sort is instant, so there's nothing to debounce: the
		// setting would read as working and do nothing.
		if comp.SortDebounce != "" && !comp.Windowed {
			return fmt.Errorf("tui.components.%s: `sort_debounce:` only applies to a table bound to a windowed source — a local sort is instant", name)
		}
		// A local filter recomputes its suggestions from the rows it
		// holds, which would overwrite these on the next change.
		for i, col := range comp.Columns {
			if col.Distinct == nil {
				continue
			}
			if !comp.Windowed {
				return fmt.Errorf("tui.components.%s.columns[%d].distinct: only applies to a table bound to a windowed source — a local filter suggests values from the rows it holds", name, i)
			}
			if ref := col.Distinct.Source; ref != "" {
				src, ok := c.Data.Sources[ref]
				if !ok {
					return fmt.Errorf("tui.components.%s.columns[%d].distinct.source: %q not defined in data.sources", name, i, ref)
				}
				if src != nil && src.Window != nil {
					return fmt.Errorf("tui.components.%s.columns[%d].distinct.source: %q is windowed — it answers one page, not the whole list of values", name, i, ref)
				}
			}
		}
		if ref := comp.Source; ref != "" {
			if err := validateActivityBinding(name, comp, c.Data.Sources[ref]); err != nil {
				return err
			}
		}
		// After bindWindowed: the windowed check below needs the flag
		// it sets.
		if err := validateMarkable(comp, "tui.components."+name); err != nil {
			return err
		}
	}
	// 5. Windowed sources can't be fed through operators — see
	//    validateWindowedUpstreams.
	if err := validateWindowedUpstreams(c.Data.Sources); err != nil {
		return err
	}

	if err := validateGrowing(c.Data.Sources); err != nil {
		return err
	}
	if err := c.validateActionInputRefs(); err != nil {
		return err
	}

	// Mode check: exactly one of screen / screens.
	hasSingle := c.TUI.Screen.HasContent()
	hasMulti := len(c.TUI.Screens) > 0
	switch {
	case hasSingle && hasMulti:
		return fmt.Errorf("config: set either `tui.screen:` (single) or `tui.screens:` (multi) — not both")
	case !hasSingle && !hasMulti:
		return fmt.Errorf("config: must set `tui.screen:` (single) or `tui.screens:` + `tui.initial:` (multi)")
	}
	if err := c.validatePushTargets(); err != nil {
		return err
	}
	if err := c.validateMenuTargets(); err != nil {
		return err
	}
	if err := validateActionGroups(c); err != nil {
		return err
	}
	if err := validateFilterRules(c.Data.Sources); err != nil {
		return err
	}

	if hasSingle {
		return c.validateScreen("tui.screen", &c.TUI.Screen)
	}

	// Multi-screen.
	if c.TUI.Initial == "" {
		return fmt.Errorf("config: `tui.initial:` is required when `tui.screens:` is set")
	}
	if _, ok := c.TUI.Screens[c.TUI.Initial]; !ok {
		return fmt.Errorf("config: initial screen %q not defined in tui.screens map", c.TUI.Initial)
	}
	for name, s := range c.TUI.Screens {
		if s == nil {
			return fmt.Errorf("tui.screens.%s: empty definition", name)
		}
		if err := c.validateScreen("tui.screens."+name, s); err != nil {
			return err
		}
	}
	return nil
}

// validateMenuTargets checks that every menu item opens a screen in
// tui.screens, with the same messages as a push action.
func (c *Config) validateMenuTargets() error {
	for _, name := range sortedKeys(c.TUI.Components) {
		comp := c.TUI.Components[name]
		if comp == nil || comp.Type != "menu" {
			continue
		}
		for i, it := range comp.MenuItems {
			if _, ok := c.TUI.Screens[it.Screen]; ok {
				continue
			}
			path := fmt.Sprintf("tui.components.%s.items[%d]", name, i)
			if len(c.TUI.Screens) == 0 {
				return fmt.Errorf("%s: screen %q, but this config has a single `tui.screen:` — a menu needs `tui.screens:` to open", path, it.Screen)
			}
			return fmt.Errorf("%s: screen %q not defined in tui.screens (have: %s)", path, it.Screen, strings.Join(sortedKeys(c.TUI.Screens), ", "))
		}
	}
	return nil
}

// validatePushTargets checks that every push action names a screen in
// tui.screens, bound or not, so a typo is caught at load rather than
// the first time someone presses the key.
func (c *Config) validatePushTargets() error {
	for _, name := range sortedKeys(c.Actions) {
		a := c.Actions[name]
		if a == nil || a.Kind() != "push" || a.Push == "" {
			continue
		}
		if _, ok := c.TUI.Screens[a.Push]; ok {
			continue
		}
		if len(c.TUI.Screens) == 0 {
			return fmt.Errorf("actions.%s: push: %q, but this config has a single `tui.screen:` — a push needs `tui.screens:` to open", name, a.Push)
		}
		return fmt.Errorf("actions.%s: push: screen %q not defined in tui.screens (have: %s)", name, a.Push, strings.Join(sortedKeys(c.TUI.Screens), ", "))
	}
	return nil
}

// validateScreen checks one screen: its layout and bindings, or, for a
// tabbed screen, the strip settings and each tab as a screen of its own.
func (c *Config) validateScreen(path string, s *Screen) error {
	if len(s.Tabs) == 0 {
		for field, set := range map[string]bool{
			"strip_pos": s.StripPos != "", "initial": s.Initial != "",
			"prev_key": s.PrevKey != "", "next_key": s.NextKey != "", "number_keys": s.NumberKeys != nil,
		} {
			if set {
				return fmt.Errorf("%s: `%s:` only applies to a screen with `tabs:`", path, field)
			}
		}
		return c.validatePane(path, &s.Layout, s.Actions)
	}
	if s.Layout.set() > 0 {
		return fmt.Errorf("%s: set `layout:` or `tabs:`, not both — each tab has its own layout", path)
	}
	if len(s.Actions) > 0 {
		return fmt.Errorf("%s: a tabbed screen has no `actions:` of its own — declare them on each tab (the top-level actions: registry and YAML anchors cover repetition)", path)
	}
	switch s.StripPos {
	case "", "top", "bottom":
	default:
		return fmt.Errorf("%s.strip_pos: %q (want top|bottom)", path, s.StripPos)
	}
	shell := c.App.shellKeys()
	for field, k := range map[string]string{"prev_key": s.PrevKey, "next_key": s.NextKey} {
		if k == "" || k == "-" {
			continue
		}
		if why, bad := reservedKeys[k]; bad {
			return fmt.Errorf("%s.%s: key %q is reserved — it %s", path, field, k, why)
		}
		for _, sk := range shell {
			if k == sk.key {
				return fmt.Errorf("%s.%s: key %q %s — %s", path, field, k, sk.does, sk.fix)
			}
		}
	}
	labels := map[string]int{}
	for i, t := range s.Tabs {
		tp := fmt.Sprintf("%s.tabs[%d]", path, i)
		if t.Label == "" {
			return fmt.Errorf("%s: `label:` is required", tp)
		}
		if prev, dup := labels[t.Label]; dup {
			return fmt.Errorf("%s: label %q is already used by tabs[%d]", tp, t.Label, prev)
		}
		labels[t.Label] = i
		// Each tab builds its own components, so the same component may
		// appear in two tabs; within a tab the usual rules apply.
		if err := c.validatePane(tp, &t.Layout, t.Actions); err != nil {
			return err
		}
	}
	if _, ok := labels[s.Initial]; s.Initial != "" && !ok {
		return fmt.Errorf("%s.initial: %q is not a tab label", path, s.Initial)
	}
	return nil
}

// validatePane checks a layout and the bindings that act on it: a whole
// screen, or one tab.
func (c *Config) validatePane(path string, layout *Node, actions []ActionBinding) error {
	refs := map[string]int{}
	if err := layout.validate(path+".layout", c.TUI.Components, refs); err != nil {
		return err
	}
	for name, n := range refs {
		if n > 1 {
			return fmt.Errorf("%s: components.%s placed %d times — each component may be placed only once per screen", path, name, n)
		}
	}
	if err := validateActionBindings(actions, refs, c.TUI.Components, c.Actions, path, &c.App); err != nil {
		return err
	}
	if err := validateOnCursor(refs, c.TUI.Components, path); err != nil {
		return err
	}
	if err := c.validateOnInput(refs, path); err != nil {
		return err
	}
	return c.validateInputRefs(refs, actions, path)
}

// inputRefRe matches ${input.NAME}: the committed value of an input on
// the same screen.
var inputRefRe = regexp.MustCompile(`\$\{input\.([A-Za-z0-9_]+)\}`)

// InputRefs lists the input names s references.
func InputRefs(s string) []string {
	var out []string
	for _, m := range inputRefRe.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// validateActionInputRefs checks ${input.NAME} in action definitions.
// An action is shared by every screen that binds it, so the most that
// can be said here is that NAME is an input somewhere; on a
// screen without it, the token resolves to "".
func (c *Config) validateActionInputRefs() error {
	// A templated window anchor is the same: a source can be bound on
	// any screen.
	for name, src := range c.Data.Sources {
		if src == nil || src.Window == nil {
			continue
		}
		for _, ref := range InputRefs(src.Window.Anchor) {
			comp := c.TUI.Components[ref]
			if comp == nil || !slices.Contains(InputKinds, comp.Type) {
				return fmt.Errorf("data.sources.%s.window.anchor: ${input.%s} needs an input component named %q", name, ref, ref)
			}
		}
	}
	for name, a := range c.Actions {
		if a == nil {
			continue
		}
		for _, tmpl := range a.Templates() {
			for _, ref := range InputRefs(tmpl) {
				comp := c.TUI.Components[ref]
				if comp == nil || !slices.Contains(InputKinds, comp.Type) {
					return fmt.Errorf("actions.%s: ${input.%s} needs an input component named %q", name, ref, ref)
				}
			}
		}
	}
	return nil
}

// validateOnInput checks each placed component's `on_input:`: it needs
// a source to rebind, binds only declared parameters, and doesn't bind
// a parameter on_cursor already does.
func (c *Config) validateOnInput(refs map[string]int, path string) error {
	for name, comp := range c.TUI.Components {
		if comp == nil || comp.OnInput == nil || refs[name] == 0 {
			continue
		}
		p := fmt.Sprintf("%s.components.%s.on_input", path, name)
		if len(comp.OnInput.Bind) == 0 {
			return fmt.Errorf("%s: `bind:` is required", p)
		}
		if comp.Source == "" {
			return fmt.Errorf("%s: the component has no `source:` — nothing to rebind", p)
		}
		src := c.Data.Sources[comp.Source]
		for param := range comp.OnInput.Bind {
			if src != nil && src.Parameters != nil {
				if _, ok := src.Parameters[param]; !ok {
					return fmt.Errorf("%s.bind.%s: source %q declares no parameter %q", p, param, comp.Source, param)
				}
			}
			if comp.OnCursor != nil {
				if _, dup := comp.OnCursor.Bind[param]; dup {
					return fmt.Errorf("%s.bind.%s: on_cursor binds it too — bind each parameter once (${input.*} works inside on_cursor.bind)", p, param)
				}
			}
		}
	}
	return nil
}

// validateInputRefs checks every ${input.NAME} a screen's bindings read
// names an input placed on that screen.
func (c *Config) validateInputRefs(refs map[string]int, actions []ActionBinding, path string) error {
	check := func(where, tmpl string) error {
		for _, name := range InputRefs(tmpl) {
			comp := c.TUI.Components[name]
			if refs[name] == 0 || comp == nil || !slices.Contains(InputKinds, comp.Type) {
				return fmt.Errorf("%s: ${input.%s} needs an input named %q on this screen", where, name, name)
			}
		}
		return nil
	}
	for name, comp := range c.TUI.Components {
		if comp == nil || refs[name] == 0 {
			continue
		}
		var binds map[string]string
		if comp.OnCursor != nil {
			binds = comp.OnCursor.Bind
		}
		for k, v := range binds {
			if err := check(fmt.Sprintf("%s.components.%s.on_cursor.bind.%s", path, name, k), v); err != nil {
				return err
			}
		}
		if comp.OnInput != nil {
			for k, v := range comp.OnInput.Bind {
				if err := check(fmt.Sprintf("%s.components.%s.on_input.bind.%s", path, name, k), v); err != nil {
					return err
				}
			}
		}
	}
	for i, b := range actions {
		bp := fmt.Sprintf("%s.actions[%d]", path, i)
		for k, v := range b.Bind {
			if err := check(bp+".bind."+k, v); err != nil {
				return err
			}
		}
		if err := check(bp+".confirm", b.Confirm.Message); err != nil {
			return err
		}
		if err := check(bp+".notice", b.Notice); err != nil {
			return err
		}
	}
	return nil
}

// validateOnCursor checks every layout-participating component's
// OnCursor binding. Rules:
//   - Source names another component in the same screen's layout.
//   - Driver must be a table, list, or tree (the three tuilib
//     components that emit focus-change messages: RowFocusedMsg from
//     v0.16.0 for table; SelectedChangedMsg from v0.17.0 for list
//     and tree).
//   - Target component must itself be source-bound: the bind: block's
//     job is to feed the target's source's parameters, and a
//     component with no source has nowhere for those params to land.
//   - Target's source must declare `parameters:` covering every bind
//     key; extraneous bind entries error so users notice typos.
func validateOnCursor(refs map[string]int, components map[string]*Component, path string) error {
	for name, comp := range components {
		if comp == nil || comp.OnCursor == nil {
			continue
		}
		if refs[name] == 0 {
			// Component defined but not in this screen's layout —
			// on_cursor doesn't apply here. Skip; each layout-relevant
			// screen validates its own participants.
			continue
		}
		oc := comp.OnCursor
		if oc.Source == "" {
			return fmt.Errorf("%s.components.%s.on_cursor: `source:` is required", path, name)
		}
		if refs[oc.Source] == 0 {
			return fmt.Errorf("%s.components.%s.on_cursor: source %q not used in this screen's layout", path, name, oc.Source)
		}
		driver := components[oc.Source]
		switch driver.Type {
		case "table", "list", "tree":
			// ok — all three emit tuilib focus-change messages
		default:
			return fmt.Errorf("%s.components.%s.on_cursor: source %q must be a table, list, or tree (got %s)", path, name, oc.Source, driver.Type)
		}
		if comp.Source == "" {
			return fmt.Errorf("%s.components.%s.on_cursor: target component has no `source:` — nothing to rebind on cursor moves", path, name)
		}
	}
	return nil
}

// validateMarkable checks `markable:` and `mark_key:`.
//
// Every rule here exists because the alternative is an affordance that
// renders and silently does nothing — a mark gutter you can move a
// cursor through, press x on, and watch not respond. tuilib holds marks
// by key, so a component that can't supply keys can't mark, and the
// only honest place to say so is load time.
//
// Runs after bindWindowed, which is what sets Windowed.
func validateMarkable(c *Component, path string) error {
	if !c.Markable {
		if len(c.MarkKey) > 0 && !c.Spanned && c.Activity == nil {
			return fmt.Errorf("%s: `mark_key:` set without `markable: true` — it does nothing on its own", path)
		}
		return nil
	}
	switch c.Type {
	case "list", "table", "tree":
	default:
		return fmt.Errorf("%s: `markable: true` is not supported on %s (want list|table|tree) — no verb acts on a set of its rows and tuilib draws no mark gutter there", path, c.Type)
	}
	if c.Type != "table" {
		if len(c.MarkKey) > 0 {
			return fmt.Errorf("%s: `mark_key:` is not accepted on %s — a list keys on its item string and a tree on a node's path", path, c.Type)
		}
		return nil
	}
	// Tables from here down.
	if c.Windowed && !c.Spanned {
		return fmt.Errorf("%s: `markable: true` and a windowed source are mutually exclusive — a window holds one page of rows without keys, so marking there is inert", path)
	}
	if c.Source == "" {
		if len(c.MarkKey) > 0 {
			return fmt.Errorf("%s: `mark_key:` is not accepted on a table with static `rows:` — the rows are fixed at load, so their position is their identity", path)
		}
		return nil
	}
	if len(c.MarkKey) == 0 || c.MarkKey[0] == "" {
		return fmt.Errorf("%s: `markable: true` on a source-bound table needs `mark_key:` (dot-path to a stable per-row identity, e.g. metadata.uid). It is not defaulted to the first column on purpose: a non-unique one collapses two rows onto one mark, and a volatile one (AGE, STATUS) loses the marks on the next poll", path)
	}
	return nil
}

// validateChrome checks app.glyphs and app.borders.
//
// Both are pure presentation, and both fail *quietly* when they're
// wrong, which is why they're load errors rather than best-effort. An
// unrecognised border name would keep the default shape, so the config
// change simply appears not to have worked. An over-long glyph renders
// fine on its own but shifts every row it's drawn on, so it reads as a
// layout bug somewhere else entirely.
func validateChrome(a *App) error {
	for _, g := range []struct{ field, value string }{
		{"cursor", a.Glyphs.Cursor},
		{"mark", a.Glyphs.Mark},
		{"expand_open", a.Glyphs.ExpandOpen},
		{"expand_closed", a.Glyphs.ExpandClosed},
		{"rule", a.Glyphs.Rule},
		{"scroll_thumb", a.Glyphs.ScrollThumb},
		{"scroll_track", a.Glyphs.ScrollTrack},
		{"h_scroll_thumb", a.Glyphs.HScrollThumb},
		{"h_scroll_track", a.Glyphs.HScrollTrack},
		{"sort_asc", a.Glyphs.SortAsc},
		{"sort_desc", a.Glyphs.SortDesc},
		{"column_sep", a.Glyphs.ColumnSep},
		{"placeholder", a.Glyphs.Placeholder},
		{"mask", a.Glyphs.Mask},
		{"activity_ok", a.Glyphs.ActivityOK},
		{"activity_fail", a.Glyphs.ActivityFail},
		{"activity_changed", a.Glyphs.ActivityChanged},
	} {
		// Empty means "keep the default", not "draw nothing".
		if g.value == "" {
			continue
		}
		if utf8.RuneCountInString(g.value) != 1 {
			return fmt.Errorf("app.glyphs.%s: %q must be a single character (it is drawn in a one-cell slot)", g.field, g.value)
		}
	}
	if a.Borders.Inactive != "" {
		return fmt.Errorf("app.borders.inactive: no longer supported — every pane is drawn with the same lines, and focus is shown by colour. Set app.borders.active for the shape of every pane")
	}
	for _, b := range []struct{ field, value string }{
		{"active", a.Borders.Active},
		{"overlay", a.Borders.Overlay},
	} {
		if b.value == "" {
			continue
		}
		if !slices.Contains(BorderShapeNames, b.value) {
			return fmt.Errorf("app.borders.%s: unknown border %q (want %s)", b.field, b.value, strings.Join(BorderShapeNames, "|"))
		}
	}
	if v := a.Borders.SlotBrackets; v != "" && !slices.Contains(SlotBracketNames, v) {
		return fmt.Errorf("app.borders.slot_brackets: unknown style %q (want %s)", v, strings.Join(SlotBracketNames, "|"))
	}
	return nil
}

// validatePrompts checks the boot-time form (`app.prompts:`).
//
// A prompt is a Key plus an inlined Parameter, so the rules are
// Parameter's: the type is the DATA type and the widget follows from it
// (bool renders a toggle, Options a select, everything else a text
// input). An unknown type is an error rather than a fall-through,
// because the fall-through is a plain text box — which for a `mask:`
// field would put a token on screen in the clear, the one thing that
// field exists to prevent.
func validatePrompts(prompts []Prompt, path string) error {
	for i, p := range prompts {
		if p.Key == "" {
			return fmt.Errorf("%s[%d]: key is required", path, i)
		}
		switch p.Type {
		case "", "string", "int", "bool", "duration":
		default:
			return fmt.Errorf("%s[%d]: unknown type %q (want string|int|bool|duration — the data type, not the widget: `options:` makes it a select and `mask: true` masks it)", path, i, p.Type)
		}
		if p.Required && p.Default != "" {
			return fmt.Errorf("%s[%d]: `required: true` and `default:` are mutually exclusive — defaults imply optional", path, i)
		}
		if p.Mask && len(p.Options) > 0 {
			return fmt.Errorf("%s[%d]: `mask: true` and `options:` conflict — a select shows every choice on screen, so there is nothing to mask", path, i)
		}
		if err := p.Parameter.validateCheck(fmt.Sprintf("%s[%d]", path, i)); err != nil {
			return err
		}
	}
	return nil
}

// validateCheck checks a form field's `validate:` / `invalid:`.
func (p *Parameter) validateCheck(path string) error {
	if p.Invalid != "" && p.Validate == "" {
		return fmt.Errorf("%s: `invalid:` needs `validate:` — it's the message shown when that check fails", path)
	}
	if p.Validate != "" {
		if _, err := expr.Compile(p.Validate); err != nil {
			return fmt.Errorf("%s.validate: %v", path, err)
		}
	}
	return nil
}

// set returns the number of tagged-union fields set on a Node — used by
// the validator to detect empty / over-set nodes.
func (n *Node) set() int {
	set := 0
	if n.VStack != nil {
		set++
	}
	if n.HStack != nil {
		set++
	}
	if n.ZStack != nil {
		set++
	}
	if n.Component != "" {
		set++
	}
	return set
}

// validate checks a stack item's sizing before its node. Setting both
// flex and fixed is an error rather than letting fixed silently win: the
// author asked for two sizes and would only ever see one.
func (it *Item) validate(path string, components map[string]*Component, refs map[string]int) error {
	if it.Flex > 0 && it.Fixed > 0 {
		return fmt.Errorf("%s: set one of `flex:` / `fixed:`, not both (fixed would win and flex would be ignored)", path)
	}

	return it.Node.validate(path, components, refs)
}

func (n *Node) validate(path string, components map[string]*Component, refs map[string]int) error {
	switch n.set() {
	case 0:
		return fmt.Errorf("%s: layout node must set one of vstack/hstack/zstack/component", path)
	case 1:
	default:
		return fmt.Errorf("%s: layout node must set exactly one of vstack/hstack/zstack/component", path)
	}

	switch {
	case n.VStack != nil:
		for i, it := range n.VStack {
			ip := fmt.Sprintf("%s.vstack[%d]", path, i)
			// An input is a bordered one-line field: three
			// rows, always. (In an hstack, flex and fixed set its width.)
			if c := components[it.Component]; c != nil && slices.Contains(InputKinds, c.Type) {
				if it.Flex > 0 || (it.Fixed != 0 && it.Fixed != InputHeight) {
					return fmt.Errorf("%s: an %s is %d rows tall — leave `flex:` / `fixed:` unset (or `fixed: %d`)", ip, c.Type, InputHeight, InputHeight)
				}
			}
			if err := it.validate(ip, components, refs); err != nil {
				return err
			}
		}
	case n.HStack != nil:
		for i, it := range n.HStack {
			if err := it.validate(fmt.Sprintf("%s.hstack[%d]", path, i), components, refs); err != nil {
				return err
			}
		}
	case n.ZStack != nil:
		if err := n.ZStack.Base.validate(path+".zstack.base", components, refs); err != nil {
			return err
		}
		if err := n.ZStack.Overlay.validate(path+".zstack.overlay", components, refs); err != nil {
			return err
		}
	case n.Component != "":
		if _, ok := components[n.Component]; !ok {
			return fmt.Errorf("%s: component %q not defined in components map", path, n.Component)
		}
		refs[n.Component]++
	}
	return nil
}

// ComponentKinds is every `type:` a component may have, in the order the
// reference documents them. The docs coverage test reads it too.
var ComponentKinds = []string{"list", "table", "logview", "tree", "inspector", "textview", "eventlog", "input", "menu"}

func (c *Component) validate(path string) error {
	switch {
	case c.Type == "":
		return fmt.Errorf("%s: missing type", path)
	case !slices.Contains(ComponentKinds, c.Type):
		return fmt.Errorf("%s: unknown component type %q (want %s)", path, c.Type, strings.Join(ComponentKinds, "|"))
	}
	// A row's paths read inside each item, so a response-level locator
	// (header:, link:, last:) means nothing there.
	if len(c.MarkKey) > 0 {
		if err := validateItemPath(path+".mark_key", c.MarkKey[0]); err != nil {
			return err
		}
	}
	for i, col := range c.Columns {
		if len(col.Value) > 0 {
			if err := validateItemPath(fmt.Sprintf("%s.columns[%d].value", path, i), col.Value[0]); err != nil {
				return err
			}
		}
	}
	if err := c.validateEventlog(path); err != nil {
		return err
	}
	if err := c.validateActivity(path); err != nil {
		return err
	}
	if err := c.validateKindOptions(path); err != nil {
		return err
	}
	if c.Type == "menu" {
		if err := c.validateMenu(path); err != nil {
			return err
		}
	}
	if c.Type == "table" {
		if len(c.Columns) == 0 {
			return fmt.Errorf("%s: table needs columns", path)
		}
		for i, col := range c.Columns {
			switch col.Sort {
			case "", "string", "number", "si":
			default:
				return fmt.Errorf("%s.columns[%d]: unknown sort %q (want string|number|si)", path, i, col.Sort)
			}
			for j, r := range col.ColorRules {
				if r.Color == "" {
					return fmt.Errorf("%s.columns[%d].color_rules[%d]: color is required", path, i, j)
				}
			}
			if col.Metric != nil {
				if err := col.validateMetric(fmt.Sprintf("%s.columns[%d]", path, i), c.Source); err != nil {
					return err
				}
			}
		}
	}
	if c.Type == "inspector" {
		if err := validateFieldMetrics(c.Fields, path+".fields", c.Source); err != nil {
			return err
		}
	}
	if c.SortDebounce != "" {
		if c.Type != "table" {
			return fmt.Errorf("%s: `sort_debounce:` is only valid on a table bound to a windowed source", path)
		}
		if d, err := time.ParseDuration(c.SortDebounce); err != nil || d < 0 {
			return fmt.Errorf("%s: invalid sort_debounce %q (want a duration such as 300ms, or 0 to sort on every change)", path, c.SortDebounce)
		}
	}
	if c.Type == "tree" && c.Root == nil && c.Source == "" {
		return fmt.Errorf("%s: tree needs root", path)
	}
	if err := c.validateRulePaths(path); err != nil {
		return err
	}
	if c.Auto {
		if c.Type != "inspector" {
			return fmt.Errorf("%s: `auto: true` is only valid on inspector components (got %q)", path, c.Type)
		}
		if c.Source == "" {
			return fmt.Errorf("%s: inspector `auto: true` needs a `source:` — nothing to derive fields from otherwise", path)
		}
	}
	// Data-source-bound components: enforce per-shape mapping fields.
	if c.Source != "" {
		switch c.Type {
		case "list":
			if c.Item == "" {
				return fmt.Errorf("%s: list bound to source %q needs `item:` (dot-path to display string)", path, c.Source)
			}
		case "table":
			for i, col := range c.Columns {
				if col.Metric != nil {
					continue // reads its own paths
				}
				if len(col.Value) == 0 || col.Value[0] == "" {
					return fmt.Errorf("%s.columns[%d]: table bound to source %q needs `value:` (dot-path) on every column", path, i, c.Source)
				}
			}
		case "inspector":
			// Path fields validated lazily — empty path keeps the static Value.
			// Auto and Fields are mutex: user is either declaring the record
			// shape or asking for auto-derive from whatever comes back.
			if c.Auto && len(c.Fields) > 0 {
				return fmt.Errorf("%s: inspector `auto: true` and declared `fields:` are mutually exclusive — pick one", path)
			}
		case "logview":
			// logview takes whatever the source returns: format:text bodies
			// are split on \n; JSON []string is used as-is. No per-line
			// mapping field needed.
		case "textview":
			// textview takes whatever the source returns as a single string.
			// format:text bodies pass through verbatim; JSON values fall
			// back to a formatted string representation. No mapping field.
		case "tree":
			if len(c.Label) == 0 || c.Label[0] == "" {
				return fmt.Errorf("%s: tree bound to source %q needs `label:` (dot-path to each leaf's display label)", path, c.Source)
			}
			if len(c.Children) > 0 && len(c.GroupBy) > 0 {
				return fmt.Errorf("%s: tree `children:` (recursive walk) and `group_by:` (flat + bucket) are mutually exclusive", path)
			}
		}
	}
	return nil
}

func isAnchored(s *Source) bool { return s != nil && s.Window != nil && s.Window.Cursor != "" }

// validateEventlog checks the eventlog-only fields, and rejects them on
// every other kind, where they would read as working and do nothing.
// validateMetric checks a column's `metric:` and what it can't share a
// column with.
func (col *Column) validateMetric(path, source string) error {
	mp := path + ".metric"
	if err := col.Metric.validate(mp); err != nil {
		return err
	}
	if source == "" {
		return fmt.Errorf("%s: needs a table bound to a `source:` — a metric reads paths from each row's item", mp)
	}
	switch {
	case len(col.Value) > 0:
		return fmt.Errorf("%s: not with `value:` — the metric reads its own paths", mp)
	case len(col.ColorRules) > 0:
		return fmt.Errorf("%s: not with `color_rules:` — the metric colors the cell itself", mp)
	case col.IsSortable():
		return fmt.Errorf("%s: not with `sortable: true` — drawn glyphs don't sort meaningfully", mp)
	case col.Bold:
		return fmt.Errorf("%s: not with `bold: true` — drawn glyphs don't take text styles", mp)
	}
	return nil
}

// validateFieldMetrics checks `metric:` on inspector fields, at any depth.
func validateFieldMetrics(fields []InspectorField, path, source string) error {
	for i, f := range fields {
		fp := fmt.Sprintf("%s[%d]", path, i)
		if f.Metric != nil {
			mp := fp + ".metric"
			if err := f.Metric.validate(mp); err != nil {
				return err
			}
			if source == "" {
				return fmt.Errorf("%s: needs an inspector bound to a `source:` — a metric reads paths from its data", mp)
			}
			switch {
			case f.Value != "" || f.Path != "":
				return fmt.Errorf("%s: not with `value:` / `path:` — the metric reads its own paths", mp)
			case len(f.ColorRules) > 0:
				return fmt.Errorf("%s: not with `color_rules:` — the metric colors the value itself", mp)
			}
		}
		if err := validateFieldMetrics(f.Children, fp+".children", source); err != nil {
			return err
		}
	}
	return nil
}

// validateRulePaths allows a color rule's `path:` only on an `auto:
// true` inspector's own rules: columns and declared fields already say
// where they apply.
func (c *Component) validateRulePaths(path string) error {
	const msg = "%s.color_rules[%d].path: only applies on an auto: true inspector — columns and fields already say where"
	if !(c.Type == "inspector" && c.Auto) {
		for j, r := range c.ColorRules {
			if r.Path != "" {
				return fmt.Errorf(msg, path, j)
			}
		}
	}
	for i, col := range c.Columns {
		for j, r := range col.ColorRules {
			if r.Path != "" {
				return fmt.Errorf(msg, fmt.Sprintf("%s.columns[%d]", path, i), j)
			}
		}
	}
	var fields func(fs []InspectorField, p string) error
	fields = func(fs []InspectorField, p string) error {
		for i, f := range fs {
			fp := fmt.Sprintf("%s.fields[%d]", p, i)
			for j, r := range f.ColorRules {
				if r.Path != "" {
					return fmt.Errorf(msg, fp, j)
				}
			}
			if err := fields(f.Children, fp); err != nil {
				return err
			}
		}
		return nil
	}
	return fields(c.Fields, path)
}

// validateKindOptions rejects options set on a kind that would ignore
// them, and checks their values.
// menuBindRe matches a token in a menu item's bind: value. Only ${env.*}
// is allowed: a menu has no selection, input or row for anything else to
// read.
var menuBindRe = regexp.MustCompile(`\$\{([a-z_]+)[.}]`)

// validateMenu checks a menu's own shape. That its screens exist is a
// config-level check (validateMenuTargets), since it needs tui.screens.
func (c *Component) validateMenu(path string) error {
	if c.Source != "" {
		return fmt.Errorf("%s: a menu lists screens to open from `items:`; it doesn't display a source", path)
	}
	if len(c.MenuItems) == 0 {
		return fmt.Errorf("%s: a menu needs `items:` — each a {label, screen}", path)
	}
	for i, it := range c.MenuItems {
		ip := fmt.Sprintf("%s.items[%d]", path, i)
		if it.Label == "" {
			return fmt.Errorf("%s: `label:` is required", ip)
		}
		if it.Screen == "" {
			return fmt.Errorf("%s: `screen:` is required — the screen in tui.screens it opens", ip)
		}
		for k, v := range it.Bind {
			for _, m := range menuBindRe.FindAllStringSubmatch(v, -1) {
				if m[1] != "env" {
					return fmt.Errorf("%s.bind.%s: ${%s…} isn't available in a menu — use a literal or ${env.*}; there's no selection to read", ip, k, m[1])
				}
			}
		}
	}
	return nil
}

func (c *Component) validateKindOptions(path string) error {
	onlyOn := []struct {
		field string
		set   bool
		kinds []string
	}{
		{"initial", c.Initial != "", InputKinds},
		{"placeholder", c.Placeholder != "", []string{"input"}},
		{"char_limit", c.CharLimit != 0, []string{"input"}},
		{"mask", c.Mask, []string{"input"}},
		{"loading_label", c.LoadingLabel != "", []string{"list", "table", "tree"}},
		{"line_numbers", c.LineNumbers, []string{"logview"}},
		{"gutter", c.Gutter != nil, []string{"eventlog"}},
		{"new_for", c.NewFor != "", []string{"eventlog"}},
	}
	for _, o := range onlyOn {
		if o.set && !slices.Contains(o.kinds, c.Type) {
			return fmt.Errorf("%s: `%s:` is only valid on %s", path, o.field, strings.Join(o.kinds, ", "))
		}
	}
	if slices.Contains(InputKinds, c.Type) {
		if c.Source != "" {
			return fmt.Errorf("%s: an %s holds a value, it doesn't display a source — other components read it as ${input.NAME}", path, c.Type)
		}
		if c.CharLimit < 0 {
			return fmt.Errorf("%s.char_limit: can't be negative", path)
		}
	}
	if c.NewFor != "" && c.NewFor != "-" {
		if d, err := time.ParseDuration(c.NewFor); err != nil || d <= 0 {
			return fmt.Errorf("%s.new_for: %q is not a positive duration (or \"-\" to never mark new items)", path, c.NewFor)
		}
	}
	for i, col := range c.Columns {
		d := col.Distinct
		if d == nil {
			continue
		}
		cp := fmt.Sprintf("%s.columns[%d].distinct", path, i)
		switch {
		case len(d.Values) > 0 && d.Source != "":
			return fmt.Errorf("%s: give a list of values or `{source:}`, not both", cp)
		case len(d.Values) == 0 && d.Source == "":
			return fmt.Errorf("%s: needs values or `{source:}`", cp)
		}
	}
	return nil
}

func (c *Component) validateEventlog(path string) error {
	if c.MaxItems < 0 {
		return fmt.Errorf("%s: max_items must be >= 0 (0 = tuilib's default)", path)
	}
	if c.Type != "eventlog" {
		for field, set := range map[string]bool{
			"key": len(c.Key) > 0, "text": len(c.Text) > 0, "mark": len(c.Mark) > 0,
			"start": c.Start != "",
		} {
			if set {
				return fmt.Errorf("%s: `%s:` is only valid on an eventlog", path, field)
			}
		}
		return nil
	}
	if c.Source == "" {
		return fmt.Errorf("%s: an eventlog needs `source:` — a source that declares `window:`", path)
	}
	if len(c.Key) == 0 || c.Key[0] == "" {
		return fmt.Errorf("%s: an eventlog needs `key:` (dot-path to each item's identity, e.g. id)", path)
	}
	if len(c.Text) == 0 || c.Text[0] == "" {
		return fmt.Errorf("%s: an eventlog needs `text:` (dot-path to the text each item draws as, e.g. stdout)", path)
	}
	switch c.Start {
	case "", "oldest", "newest":
	default:
		return fmt.Errorf("%s: unknown start %q (want oldest|newest)", path, c.Start)
	}
	if c.MaxItems < 0 {
		return fmt.Errorf("%s: max_items must be >= 0 (0 = tuilib's default)", path)
	}
	return nil
}

// validateActivity checks an `activity:` block on its own; the checks
// that need the bound source run in validateActivityBinding.
func (c *Component) validateActivity(path string) error {
	a := c.Activity
	if a == nil {
		return nil
	}
	path += ".activity"
	switch c.Type {
	case "table", "list", "tree":
	default:
		return fmt.Errorf("%s: only a table, list or tree shows row activity (got %s)", path, c.Type)
	}
	if c.Source == "" {
		return fmt.Errorf("%s: needs `source:` — activity is read from the data each fetch returns", path)
	}
	if len(a.Status) == 0 || a.Status[0] == "" {
		return fmt.Errorf("%s: `status:` is required (dot-path to the field that says what a row is doing, e.g. status.phase)", path)
	}
	switch {
	case len(a.Busy) > 0 && a.BusyWhen != "":
		return fmt.Errorf("%s: set `busy:` or `busy_when:`, not both", path)
	case len(a.Busy) == 0 && a.BusyWhen == "":
		return fmt.Errorf("%s: set `busy:` (the status values that mean busy) or `busy_when:` (an expression)", path)
	}
	if a.BusyWhen != "" {
		if _, err := expr.Compile(a.BusyWhen); err != nil {
			return fmt.Errorf("%s.busy_when: %w", path, err)
		}
	}
	if c.Type != "table" {
		if a.Column != "" {
			return fmt.Errorf("%s: `column:` is table-only — a %s draws the spinner beside the row", path, c.Type)
		}
		return nil
	}
	if len(c.MarkKey) == 0 || c.MarkKey[0] == "" {
		return fmt.Errorf("%s: a table with `activity:` needs `mark_key:` — activity is tracked per row, by a stable identity", strings.TrimSuffix(path, ".activity"))
	}
	if ActivityColumn(c) == "" {
		if a.Column != "" {
			return fmt.Errorf("%s.column: %q isn't one of the table's column titles", path, a.Column)
		}
		return fmt.Errorf("%s: no column shows %q, so set `column:` to the one the spinner should replace", path, strings.Join(a.Status, ", "))
	}
	return nil
}

// ActivityColumn is the title of the column a table's activity spinner
// draws in: `column:` when it names a column, else the first column whose
// `value:` is the activity's status path. "" when neither resolves.
func ActivityColumn(c *Component) string {
	a := c.Activity
	if a == nil {
		return ""
	}
	for _, col := range c.Columns {
		if a.Column != "" {
			if col.Title == a.Column {
				return col.Title
			}
			continue
		}
		if len(col.Value) > 0 && len(a.Status) > 0 && col.Value[0] == a.Status[0] {
			return col.Title
		}
	}
	return ""
}

// validateActivityBinding rejects activity on sources it can't work over:
// a stream (one event isn't a whole observation of the rows) or a window
// (its rows carry no keys).
func validateActivityBinding(name string, comp *Component, entry *Source) error {
	if comp.Activity == nil || entry == nil {
		return nil
	}
	if comp.Windowed {
		return fmt.Errorf("tui.components.%s.activity: not available on a windowed source — a window holds rows without keys to track", name)
	}
	if entry.Type == "websocket" || entry.Follow {
		return fmt.Errorf("tui.components.%s.activity: not available on a streaming source — one event isn't a whole read of the rows, so it can't say a row has stopped being busy", name)
	}
	return nil
}

// applyFilterRule works out where each comparison on each of a bound
// table's columns is sent (WindowConfig.FilterParams): a `filters:`
// string entry is that column's `contains` param, a map entry its params
// per comparison, and the rule (`filter_ops`) fills in every other
// visible column whose value is one plain key, minus filter_except. A
// `contains` param also lands in Filters, which the exec tokens, the
// edge and find paths, and the placeholder already read.
func applyFilterRule(name string, comp *Component, w *WindowConfig) error {
	if w.FilterParams == nil {
		w.FilterParams = map[string]map[string]string{}
	}
	for title, param := range w.Filters {
		if _, ok := w.FilterParams[title]; !ok {
			w.FilterParams[title] = map[string]string{"contains": param}
		}
	}
	for title, ops := range w.FilterColumnOps {
		w.FilterParams[title] = maps.Clone(ops)
		if p, ok := ops["contains"]; ok {
			if w.Filters == nil {
				w.Filters = map[string]string{}
			}
			w.Filters[title] = p
		}
	}
	if len(w.FilterOps) == 0 || comp.Type != "table" {
		return nil
	}
	if w.ruleKeys == nil {
		w.ruleKeys, w.ruleSeen = map[string]string{}, map[string]bool{}
	}
	for i, col := range comp.Columns {
		w.ruleSeen[col.Title] = true
		if col.Hidden || slices.Contains(w.FilterExcept, col.Title) {
			continue
		}
		if _, explicit := w.FilterColumnOps[col.Title]; explicit {
			continue
		}
		if _, ruled := w.ruleKeys[col.Title]; !ruled {
			if _, explicit := w.Filters[col.Title]; explicit {
				continue
			}
		}
		if len(col.Value) != 1 || col.Value[0] == "" || strings.Contains(col.Value[0], ".") {
			continue
		}
		key := col.Value[0]
		if prev, ok := w.ruleKeys[col.Title]; ok && prev != key {
			return fmt.Errorf("tui.components.%s: columns[%d] (%q) reads %q, but another table bound to the same source reads %q under that title — the filter rule can't send both. Rename one column, or add the title to filter_except", name, i, col.Title, key, prev)
		}
		w.ruleKeys[col.Title] = key
		params := make(map[string]string, len(w.FilterOps))
		for op, tpl := range w.FilterOps {
			params[op] = strings.ReplaceAll(tpl, "${column.value}", key)
		}
		w.FilterParams[col.Title] = params
		if p, ok := params["contains"]; ok {
			if w.Filters == nil {
				w.Filters = map[string]string{}
			}
			w.Filters[col.Title] = p
		}
	}
	return nil
}

// validateFilterRules checks each windowed source's rule against the
// tables bound to it, once every table has been seen: filter_except names
// only columns they have, and the rule covers at least one column.
func validateFilterRules(sources map[string]*Source) error {
	for _, name := range sortedKeys(sources) {
		s := sources[name]
		if s == nil || s.Window == nil || len(s.Window.FilterOps) == 0 || s.Window.ruleSeen == nil {
			continue
		}
		w, path := s.Window, "data.sources."+name+".window"
		for _, title := range w.FilterExcept {
			if !w.ruleSeen[title] {
				return fmt.Errorf("%s.filter_except: no bound table has a column titled %q", path, title)
			}
		}
		if len(w.ruleKeys) == 0 {
			return fmt.Errorf("%s.filter_ops: covers no column — the rule applies to visible columns whose `value:` is one plain key (not nested, not a fallback list), not in filter_except or `filters:`", path)
		}
	}
	return nil
}

// applySortFields makes the columns a windowed source's `sort_fields:`
// lists sortable. A column matches by its `sorts:` entry, or else its
// plain one-key `value:`; a match the column hasn't opted out of becomes
// sortable and, on http, sends the listed field. `sortable: true` on a
// column the list doesn't match is a sort the API won't answer.
func applySortFields(name string, comp *Component, w *WindowConfig) error {
	if comp.Type != "table" || len(w.SortFields) == 0 {
		return nil
	}
	listed := map[string]bool{}
	for _, f := range w.SortFields {
		listed[f] = true
	}
	for i := range comp.Columns {
		col := &comp.Columns[i]
		field, mapped := w.Sorts[col.Title]
		if !mapped && len(col.Value) == 1 && !strings.Contains(col.Value[0], ".") {
			field = col.Value[0]
		}
		match := field != "" && listed[field]
		switch {
		case match && (col.Sortable == nil || *col.Sortable):
			on := true
			col.Sortable = &on
			if !mapped && w.SortParam != "" {
				if w.Sorts == nil {
					w.Sorts = map[string]string{}
				}
				w.Sorts[col.Title] = field
			}
		case col.IsSortable() && !match:
			return fmt.Errorf("tui.components.%s: columns[%d] (%q) is sortable, but the source's window.sort_fields doesn't list its field (%s) — the API won't sort by it. Drop `sortable: true`, or map the column with window.sorts", name, i, col.Title, strings.Join(w.SortFields, ", "))
		}
	}
	return nil
}

// bindWindowed marks a component as windowed when the entry it binds to
// declares `window:`, rejecting the bindings that can't hold a sparse
// window. Only tuilib's table has SetWindow — a list or inspector fed a
// window would silently show page 1 and call it the whole set, which is
// worse than refusing at load.
func bindWindowed(name string, comp *Component, ref string, entry *Source) error {
	if entry == nil || entry.Window == nil {
		return nil
	}
	if comp.Type != "table" && comp.Type != "eventlog" {
		return fmt.Errorf("tui.components.%s: source %q declares `window:` but this is a %s component — only a table or an eventlog can hold a windowed source (they render a slice of a larger set)", name, ref, comp.Type)
	}
	if comp.Type == "table" && entry.Window.Cursor != "" {
		// A span table: rows walked from an edge, keyed by cursor plus
		// mark_key, in the walk's order.
		if len(comp.MarkKey) == 0 || comp.MarkKey[0] == "" {
			return fmt.Errorf("tui.components.%s: a table over an Anchored source (`window.cursor:`) needs `mark_key:` — each row's identity, held with its cursor so rows that share a cursor stay apart", name)
		}
		for i, col := range comp.Columns {
			if col.IsSortable() {
				return fmt.Errorf("tui.components.%s: columns[%d] (%q) is sortable, but a table over an Anchored source shows rows in the order it walks them", name, i, col.Title)
			}
		}
		if comp.InitialSort != nil {
			return fmt.Errorf("tui.components.%s: `initial_sort:` doesn't apply to a table over an Anchored source — rows are in the order it walks them", name)
		}
		if comp.SortDebounce != "" {
			return fmt.Errorf("tui.components.%s: `sort_debounce:` doesn't apply to a table over an Anchored source — there's no sort to debounce", name)
		}
		comp.Spanned = true
	}
	if comp.Type == "table" && entry.Window.Growing != nil {
		return fmt.Errorf("tui.components.%s: source %q declares `window.growing:`, which only an eventlog can follow", name, ref)
	}
	if err := applySortFields(name, comp, entry.Window); err != nil {
		return err
	}
	if err := applyFilterRule(name, comp, entry.Window); err != nil {
		return err
	}
	// Sorting is answered by the server under a window, so a sortable
	// column the source can't carry is a control that can't do anything.
	if ok, why := entry.windowSorts(); !ok {
		for i, col := range comp.Columns {
			if col.IsSortable() {
				return fmt.Errorf("tui.components.%s: columns[%d] (%q) is sortable but source %q%s", name, i, col.Title, ref, why)
			}
		}
	}
	// A filterable windowed table filters remotely, so the filter needs
	// somewhere to land. A table without a filter bar needs nothing.
	// A rule that covers nothing is reported by validateFilterRules, which
	// says why; this message would only say "nowhere to go".
	if comp.Filterable && !entry.WindowSearches() && len(entry.Window.FilterParams) == 0 && len(entry.Window.FilterOps) == 0 {
		return fmt.Errorf("tui.components.%s: filterable: true, but source %q gives the filter nowhere to go — set window.search_param or window.filters (exec: reference ${window.search}), or drop filterable", name, ref)
	}
	// With only column filters, a bare term goes nowhere; say what does.
	if comp.Filterable && comp.FilterPlaceholder == "" && !entry.WindowSearches() {
		comp.FilterPlaceholder = ScopedFilterSyntax(entry.Window.FilterParams, " ")
	}
	comp.Windowed = true
	return nil
}

// validateGrowing checks each `window.growing:` condition names a defined
// source and compiles, so a typo fails at load rather than leaving the
// eventlog following forever.
func validateGrowing(sources map[string]*Source) error {
	for name, s := range sources {
		if s == nil || s.Window == nil || s.Window.Growing == nil {
			continue
		}
		g := s.Window.Growing
		path := "data.sources." + name + ".window.growing"
		if g.Always {
			continue
		}
		if g.Source == "" || g.While == "" {
			return fmt.Errorf("%s: set `true`, or both `source:` and `while:`", path)
		}
		if _, ok := sources[g.Source]; !ok {
			return fmt.Errorf("%s: source %q not defined in data.sources", path, g.Source)
		}
		if _, err := expr.Compile(g.While); err != nil {
			return fmt.Errorf("%s.while: %w", path, err)
		}
	}
	return nil
}

// validateWindowedUpstreams rejects an operator whose upstream declares
// `window:`. Operators consume a source through Fetch, which for a
// windowed source yields only its first page — so `filter` over a
// windowed source would filter 100 rows and present the result as if it
// had filtered all 30,000. Failing at load beats shipping that answer.
//
// The fix for a user hitting this is to push the work into the request:
// `window.filters:` scopes on the server, which is the whole point.
func validateWindowedUpstreams(sources map[string]*Source) error {
	for name, s := range sources {
		if s == nil || s.Window != nil {
			continue
		}
		for _, up := range s.Upstreams() {
			u, ok := sources[up]
			if !ok || u == nil || u.Window == nil {
				continue
			}
			return fmt.Errorf("data.sources.%s: upstream %q declares `window:` — a windowed source can only be bound directly to a table, not consumed by the %q operator (an operator sees one page and would present the result as if it had seen every row). Push the work into the request via `window.filters:` / `window.sort_param:`, or drop `window:` and use `paginate:` if you need the whole set in memory", name, up, s.Type)
		}
	}
	return nil
}

// validateSourceUpstreams walks every source's Upstreams() and
// checks each reference resolves to a defined entry, then runs a DFS
// cycle detector across the unified graph. Join lookup references
// count as edges too — they don't form a build-time dep (joinSource
// re-fetches per row), but they DO form a name-resolution dep, and
// since lookups must be leaves (validateJoinLookups enforces) the
// cycle walk terminates correctly without false positives.
func validateSourceUpstreams(sources map[string]*Source) error {
	for name, s := range sources {
		for _, up := range s.Upstreams() {
			if _, ok := sources[up]; !ok {
				return fmt.Errorf("data.sources.%s: upstream %q not defined in data.sources", name, up)
			}
		}
	}
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(sources))
	var dfs func(name string, stack []string) error
	dfs = func(name string, stack []string) error {
		switch color[name] {
		case gray:
			return fmt.Errorf("data.sources: cyclic reference: %v -> %s", stack, name)
		case black:
			return nil
		}
		color[name] = gray
		stack = append(stack, name)
		if s := sources[name]; s != nil {
			for _, up := range s.Upstreams() {
				if err := dfs(up, stack); err != nil {
					return err
				}
			}
		}
		color[name] = black
		return nil
	}
	for name := range sources {
		if err := dfs(name, nil); err != nil {
			return err
		}
	}
	return nil
}

// validateJoinLookups enforces the constraint that every join's
// lookup references a leaf entry with declared parameters. Joins
// re-invoke lookups per driver row via BindParams; that pattern only
// works against leaf sources (operators don't carry templated
// fields) and requires the lookup to declare what params it accepts.
func validateJoinLookups(sources map[string]*Source) error {
	for name, s := range sources {
		if s.Type != "join" {
			continue
		}
		for lname, look := range s.Lookups {
			target, ok := sources[look.From]
			if !ok {
				return fmt.Errorf("data.sources.%s.join.lookups.%s: `from: %q` is not a defined entry", name, lname, look.From)
			}
			if !target.IsLeaf() {
				return fmt.Errorf("data.sources.%s.join.lookups.%s: `from: %q` is not a leaf source (pipelines aren't supported as lookups yet)", name, lname, look.From)
			}
			if len(target.Parameters) == 0 {
				return fmt.Errorf("data.sources.%s.join.lookups.%s: source %q must declare `parameters:` so the join can bind per-row values to it", name, lname, look.From)
			}
			for paramName := range look.On {
				if _, ok := target.Parameters[paramName]; !ok {
					return fmt.Errorf("data.sources.%s.join.lookups.%s.on.%s: source %q has no parameter %q", name, lname, paramName, look.From, paramName)
				}
			}
		}
	}
	return nil
}

// validateParametersMap is the shared schema validator for any
// parameter declaration block (DataSource, Pipeline). Mutual
// exclusion rules (required + default) and the type whitelist are
// the same for every consumer; extracting the body keeps the rules
// in one place.
func validateParametersMap(params map[string]*Parameter, path string) error {
	for name, p := range params {
		if p == nil {
			return fmt.Errorf("%s.parameters.%s: empty definition", path, name)
		}
		switch p.Type {
		case "", "string", "int", "bool", "duration":
		default:
			return fmt.Errorf("%s.parameters.%s: unknown type %q (want string|int|bool|duration)", path, name, p.Type)
		}
		if p.Required && p.Default != "" {
			return fmt.Errorf("%s.parameters.%s: `required: true` and `default:` are mutually exclusive — defaults imply optional", path, name)
		}
		// A source parameter is bound by on_cursor, a push or wrangl
		// --param, never typed into a form, so there's nothing to check.
		if p.Validate != "" || p.Invalid != "" {
			return fmt.Errorf("%s.parameters.%s: `validate:` / `invalid:` only apply where a form collects the value (action inputs and app.prompts)", path, name)
		}
	}
	return nil
}

// ResolveParams applies the standard resolution rules — declared
// default → caller value → error if required — and returns a
// resolved name → value map. Extra keys in `supplied` that aren't in
// `declared` are rejected so silent typos don't hide bugs.
//
// Used by cfg.BindLeafParams (which then substitutes ${params.X}
// into leaf-source URL/Command/etc. templates) and the pipeline
// layer (which makes the resolved values available as `params.X` in
// operator
// expressions). One resolver, two consumers.
func ResolveParams(declared map[string]*Parameter, supplied map[string]string) (map[string]string, error) {
	for k := range supplied {
		if _, ok := declared[k]; !ok {
			return nil, fmt.Errorf("parameter %q not declared", k)
		}
	}
	resolved := make(map[string]string, len(declared))
	for name, spec := range declared {
		if v, ok := supplied[name]; ok {
			resolved[name] = v
			continue
		}
		if spec.Default != "" {
			resolved[name] = spec.Default
			continue
		}
		if spec.Required {
			return nil, fmt.Errorf("required parameter %q not provided", name)
		}
		resolved[name] = ""
	}
	return resolved, nil
}

// BindParams resolves caller-supplied parameter values against the
// source's declared parameter schema (via ResolveParams) and
// substitutes ${params.<name>} tokens in every templated string
// field (URL, Body, Headers, Command, Env, Path, InitialMessages).
//
// Mutates the receiver in place; callers that want to reuse the
// undecorated source should pass a copy.

// substituteParams replaces ${params.NAME} tokens with their resolved
// values. Tokens for params not in the map are left as-is so the
// source author can spot the typo at fetch time (404 / connection
// failure) rather than silently turning into an empty string.
func substituteParams(s string, params map[string]string) string {
	for name, val := range params {
		s = replaceAll(s, "${params."+name+"}", val)
	}
	return s
}

// replaceAll is a tiny strings.ReplaceAll alias kept local so the
// package's dependency surface stays narrow. (strings is already
// imported via fmt; keeping this here avoids a one-shot import.)
func replaceAll(s, old, new string) string {
	for {
		i := indexOf(s, old)
		if i < 0 {
			return s
		}
		s = s[:i] + new + s[i+len(old):]
	}
}

func indexOf(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func paramKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

var paramToken = regexp.MustCompile(`\$\{params\.([A-Za-z0-9_]+)\}`)

// checkParamTokens reports a ${params.X} in a leaf's templated fields
// that names no declared parameter — a typo, or a preset's token whose
// parameter nothing declares. Left alone it would resolve to "".
func checkParamTokens(s *Source, path string) error {
	if !s.IsLeaf() {
		return nil
	}
	var missing string
	s.Clone().SubstituteStrings(func(v string) string {
		for _, m := range paramToken.FindAllStringSubmatch(v, -1) {
			if _, ok := s.Parameters[m[1]]; !ok && missing == "" {
				missing = m[1]
			}
		}
		return v
	})
	if missing != "" {
		return fmt.Errorf("%s: ${params.%s} names no parameter declared under parameters:", path, missing)
	}
	return nil
}
