package build

import (
	"context"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jsdrews/tuilib/pkg/palette"
	"github.com/jsdrews/tuilib/pkg/remote"
	"github.com/jsdrews/tuilib/pkg/table"
	"github.com/jsdrews/tuilib/pkg/theme"
	"github.com/muesli/termenv"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// A theme swap rebuilds every component (tuilib rule 4). Data a source
// delivered has to come through it: a one-shot source never fetches again
// on its own, so anything dropped here stays blank until the user thinks
// to press r.
func TestFetchedDataSurvivesThemeRebuild(t *testing.T) {
	th := theme.New(palette.Nord())

	tbl := markableTable(t)
	ApplyData(tbl, pods(
		[3]string{"u1", "web", "Running"},
		[3]string{"u2", "api", "Pending"},
	), th)
	tbl.Table.SetValue("api")
	tbl.Table.SetCursor(0)
	tbl.Table.ToggleMark()

	lst, err := NewComponent(&cfg.Component{Type: "list", Source: "pods", Item: "name"}, th)
	if err != nil {
		t.Fatal(err)
	}
	ApplyData(lst, pods([3]string{"u1", "web", ""}, [3]string{"u2", "api", ""}), th)
	lst.List.SetCursor(1)

	ins, err := NewComponent(&cfg.Component{Type: "inspector", Source: "pod", Auto: true}, th)
	if err != nil {
		t.Fatal(err)
	}
	ApplyData(ins, map[string]any{"name": "web", "phase": "Running"}, th)

	txt, err := NewComponent(&cfg.Component{Type: "textview", Source: "doc"}, th)
	if err != nil {
		t.Fatal(err)
	}
	ApplyData(txt, "line one\nline two", th)

	for _, c := range []*Component{tbl, lst, ins, txt} {
		c.Rebuild(theme.New(palette.Dark()))
	}

	if got := len(tbl.Table.Rows()); got != 2 {
		t.Errorf("table holds %d rows after rebuild, want 2", got)
	}
	if got := len(tbl.Table.Visible()); got != 1 {
		t.Errorf("table shows %d rows after rebuild, want the 1 matching its filter", got)
	}
	if got := tbl.Table.Value(); got != "api" {
		t.Errorf("table filter = %q after rebuild, want %q", got, "api")
	}
	if sels := MarkedSelections(tbl); len(sels) != 1 || sels[0].String != "api" {
		t.Errorf("table marks after rebuild = %+v, want the api row", sels)
	}
	if got := len(lst.List.Items()); got != 2 {
		t.Errorf("list holds %d items after rebuild, want 2", got)
	}
	if got := lst.List.Cursor(); got != 1 {
		t.Errorf("list cursor = %d after rebuild, want 1", got)
	}
	if f, ok := ins.Inspector.Selected(); !ok || f.Label == "" {
		t.Error("inspector lost its fields across rebuild")
	}
	if got := txt.Textview.Content(); got != "line one\nline two" {
		t.Errorf("textview content = %q after rebuild", got)
	}
}

// A windowed table holds one page of a larger set, and nothing re-delivers
// it after a rebuild: the source only refetches on a scroll or a filter.
func TestWindowSurvivesThemeRebuild(t *testing.T) {
	th := theme.New(palette.Nord())
	c, err := NewComponent(&cfg.Component{
		Type:     "table",
		Source:   "books",
		Windowed: true,
		Columns:  []cfg.Column{{Title: "Title", Value: cfg.Path{"title"}}},
	}, th)
	if err != nil {
		t.Fatal(err)
	}
	NewRemoteTable(c, th, remote.Seekable[table.KeyedRow]{
		Page: func(context.Context, remote.Window) ([]table.KeyedRow, int, error) {
			return nil, 0, nil
		},
	})
	// Stand in for a delivered page: the remote table installs windows
	// through its embedded table's SetWindow.
	items := []any{map[string]any{"title": "Dune"}, map[string]any{"title": "Emma"}}
	answered := table.Answer{Raw: "author:herbert"}
	c.Table.SetWindow(TableRows(c, items, th), 40, 900, answered)

	c.Rebuild(theme.New(palette.Dark()))

	if c.Table != &c.Remote.Model {
		t.Fatal("after rebuild, Table no longer points at the remote table's model")
	}

	off, n, total := c.Table.Window()
	if off != 40 || n != 2 || total != 900 {
		t.Errorf("window after rebuild = (%d, %d, %d), want (40, 2, 900)", off, n, total)
	}
	if got, ok := c.Table.Answered(); !ok || got.Raw != answered.Raw {
		t.Errorf("answered query after rebuild = %+v, %v; want %q", got, ok, answered.Raw)
	}
}

// tuilib reads a zero SortDebounce as its default, so the config's "0"
// (sort on every change) has to reach it as a negative duration.
func TestSortDebounceReachesTableOptions(t *testing.T) {
	for in, want := range map[string]time.Duration{"": 0, "300ms": 300 * time.Millisecond, "0": -1} {
		opts := tableOptions(&cfg.Component{Type: "table", SortDebounce: in}, theme.New(palette.Nord()))
		if opts.SortDebounce != want {
			t.Errorf("sort_debounce %q → %v, want %v", in, opts.SortDebounce, want)
		}
	}
}

// A `theme:` token in a color rule has to follow a theme swap. Restore
// brings back cells as they were rendered, so without a re-render a
// static or one-shot component would keep the old palette forever.
func TestColorRulesFollowThemeRebuild(t *testing.T) {
	// The default surface resolves accents to hex, which only colors
	// under a profile that has color.
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	old, next := theme.New(palette.Nord()), theme.New(palette.Dark())
	rules := []cfg.ColorRule{{When: "Running", Color: "theme:accent"}}
	if applyColorRules("Running", rules, old) == applyColorRules("Running", rules, next) {
		t.Fatal("fixture themes share an accent; pick two that differ")
	}
	want := applyColorRules("Running", rules, next)

	fetched, err := NewComponent(&cfg.Component{
		Type: "table", Source: "pods", Filterable: true,
		Columns: []cfg.Column{{Title: "Phase", Value: cfg.Path{"phase"}, ColorRules: rules}},
	}, old)
	if err != nil {
		t.Fatal(err)
	}
	ApplyData(fetched, []any{
		map[string]any{"phase": "Running"},
		map[string]any{"phase": "Pending"},
	}, old)
	fetched.Table.SetValue("run")

	static, err := NewComponent(&cfg.Component{
		Type: "list", Items: []string{"Running", "Pending"}, ColorRules: rules,
	}, old)
	if err != nil {
		t.Fatal(err)
	}

	streamed, err := NewComponent(&cfg.Component{
		Type: "table", Source: "feed",
		Columns: []cfg.Column{{Title: "Phase", Value: cfg.Path{"phase"}, ColorRules: rules}},
	}, old)
	if err != nil {
		t.Fatal(err)
	}
	ApplyStreamLine(streamed, `{"phase":"Running"}`, old)

	inspected, err := NewComponent(&cfg.Component{
		Type:   "inspector",
		Fields: []cfg.InspectorField{{Label: "Phase", Value: "Running", ColorRules: rules}},
	}, old)
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []*Component{fetched, static, streamed, inspected} {
		c.Rebuild(next)
	}

	if got := fetched.Table.Rows()[0][0]; got != want {
		t.Errorf("fetched table cell = %q, want it recolored to %q", got, want)
	}
	if got := fetched.Table.Value(); got != "run" {
		t.Errorf("fetched table filter = %q after recolor, want it kept", got)
	}
	if got := static.List.Items()[0]; got != want {
		t.Errorf("static list item = %q, want it recolored to %q", got, want)
	}
	if got := streamed.Table.Rows()[0][0]; got != want {
		t.Errorf("streamed table cell = %q, want it recolored to %q", got, want)
	}
	if f, ok := inspected.Inspector.Selected(); !ok || f.Value != want {
		got := f.Value
		t.Errorf("inspector value = %q, want it recolored to %q", got, want)
	}
}

// An empty answer says so on the title, beside "reads failing" when
// both hold; rows clear it, and a theme rebuild keeps the notes.
func TestEmptyAnswerNotesTheTitle(t *testing.T) {
	th := theme.New(palette.Nord())
	tbl, err := NewComponent(&cfg.Component{Type: "table", Title: "Orgs", Source: "orgs", Columns: []cfg.Column{{Title: "Login", Value: cfg.Path{"login"}}}}, th)
	if err != nil {
		t.Fatal(err)
	}
	ApplyData(tbl, []any{}, th)
	if got := tbl.Table.Title(); got != "Orgs · no rows" {
		t.Errorf("empty: title %q", got)
	}
	SetReadsFailing(tbl, true)
	tbl.Rebuild(th)
	if got := tbl.Table.Title(); got != "Orgs · no rows · reads failing" {
		t.Errorf("empty and failing, after a rebuild: title %q", got)
	}
	SetReadsFailing(tbl, false)
	ApplyData(tbl, []any{map[string]any{"login": "acme"}}, th)
	if got := tbl.Table.Title(); got != "Orgs" {
		t.Errorf("with rows: title %q", got)
	}
	// An inspector with nothing to show says so too; a textview doesn't.
	ins, _ := NewComponent(&cfg.Component{Type: "inspector", Title: "Org", Source: "org", Auto: true}, th)
	ApplyData(ins, nil, th)
	if !ins.empty {
		t.Error("an empty inspector isn't marked")
	}
}
