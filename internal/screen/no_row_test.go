package screen

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	taction "github.com/jsdrews/tuilib/pkg/action"
	"github.com/jsdrews/tuilib/pkg/app"
	"github.com/jsdrews/tuilib/pkg/form"
	"github.com/jsdrews/tuilib/pkg/palette"
	"github.com/jsdrews/tuilib/pkg/runner"
	"github.com/jsdrews/tuilib/pkg/theme"

	"github.com/jsdrews/tui-builder/internal/build"
	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// An action that reads the row doesn't run without one: the token would
// reach the request as written.
func TestNoRowNoAction(t *testing.T) {
	m := menuModel(t,
		[]cfg.ActionBinding{
			{Key: "enter", Action: "open", Label: "open", From: "pods", Bind: map[string]string{"id": "${selection.Id}"}},
			{Key: "d", Action: "drop", Label: "drop", From: "pods", Bind: map[string]string{"id": "${selection.Id}"}},
			{Key: "n", Action: "add", Label: "add"},
		},
		map[string]*cfg.Action{
			"open": {Push: "detail"},
			"drop": {Run: []string{"echo", "${inputs.id}"}, Inputs: map[string]*cfg.Parameter{"id": {}}},
			"add":  {Run: []string{"echo", "new"}},
		})

	for _, label := range []string{"open", "drop"} {
		if a, _ := find(m.Actions(), label); a.Disabled != noRowSelected {
			t.Errorf("%s: Disabled = %q", label, a.Disabled)
		}
	}
	if a, _ := find(m.Actions(), "add"); a.Disabled != "" {
		t.Errorf("add reads no row but is disabled: %q", a.Disabled)
	}
	cmd, handled := m.activate()
	if !handled || cmd == nil {
		t.Fatal("enter with no row should say so")
	}
	if got, want := cmd(), app.Info(noRowSelected)(); !reflect.DeepEqual(got, want) {
		t.Errorf("enter: %#v, want %#v", got, want)
	}
}

func oneRowModel(t *testing.T, a *cfg.Action) (*Model, taction.Action) {
	t.Helper()
	m := menuModel(t,
		[]cfg.ActionBinding{{Key: "d", Action: "drop", Label: "drop", From: "pods"}},
		map[string]*cfg.Action{"drop": a})
	build.ApplyData(m.tree.All()[0], []any{map[string]any{"name": "web"}}, theme.New(palette.Nord()))
	act, ok := find(m.Actions(), "drop")
	if !ok || act.Run == nil {
		t.Fatalf("drop should be a Run action: %+v", act)
	}
	return m, act
}

// A run the shell launches keeps the action's message:, and one with no
// message: leaves the shell's receipt alone.
func TestShellRunSaysItsMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	m, a := oneRowModel(t, &cfg.Action{Type: "http", Method: "DELETE", URL: srv.URL, Message: "deleted"})
	if err := a.Run(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}
	_, cmd := m.Update(runner.Captured{Tag: taction.RunKey(a, "web")})
	if cmd == nil {
		t.Fatal("the message wasn't reported")
	}
	if got, want := cmd(), app.Info("deleted")(); !reflect.DeepEqual(got, want) {
		t.Errorf("%#v, want %#v", got, want)
	}

	m, a = oneRowModel(t, &cfg.Action{Type: "http", Method: "DELETE", URL: srv.URL})
	if err := a.Run(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, cmd := m.Update(runner.Captured{Tag: taction.RunKey(a, "web")}); cmd != nil {
		t.Errorf("no message: should leave the shell's receipt: %#v", cmd())
	}
}

// A null answer is an answer: what was on screen goes.
func TestNullAnswerClearsTheRows(t *testing.T) {
	m := menuModel(t, nil, nil)
	c := m.tree.All()[0]
	build.ApplyData(c, []any{map[string]any{"name": "web"}}, theme.New(palette.Nord()))
	if selectionFrom(c).String == "" {
		t.Fatal("no row to clear")
	}
	m.handleFetch(fetchMsg{source: "items"})
	if got := selectionFrom(c).String; got != "" {
		t.Errorf("the row stayed: %q", got)
	}
}

// A screen whose source requires a value nothing gave it asks for it
// first, and opens with the answer.
func TestPushAsksForWhatTheScreenNeeds(t *testing.T) {
	multi := &Multi{
		Screens: map[string]*cfg.Screen{
			"home":  {Title: "Home", Layout: cfg.Node{Component: "items"}},
			"entry": {Title: "Entry", Layout: cfg.Node{Component: "entry"}},
		},
		Components: map[string]*cfg.Component{
			"items": {Type: "list", Source: "items", Item: "name"},
			"entry": {Type: "inspector", Source: "entry", Auto: true},
		},
		Sources: map[string]*cfg.Source{
			"items": cfg.NewEntry(&cfg.Source{Type: "static", Data: []any{}}),
			"entry": cfg.NewEntry(&cfg.Source{Type: "http", URL: "http://x/${params.id}", Parameters: map[string]*cfg.Parameter{
				"id":   {Required: true, Label: "Id"},
				"kept": {Default: "x"},
			}}),
		},
	}
	m, err := NewMulti("home", multi, build.Selection{}, nil, theme.New(palette.Nord()))
	if err != nil {
		t.Fatal(err)
	}
	m.pushScreen("entry", build.Selection{}, nil)
	if m.formModal == nil || m.pendingPush == nil || m.pendingPush.screen != "entry" {
		t.Fatalf("no form for the required value: %+v", m.pendingPush)
	}
	if m.covered {
		t.Error("the screen was pushed before the form was answered")
	}
	m.update(form.CancelledMsg{})
	if m.formModal != nil || m.pendingPush != nil || m.covered {
		t.Error("esc should leave the screen where it was")
	}

	m.pushScreen("entry", build.Selection{}, map[string]string{"id": "7"})
	if m.formModal != nil || !m.covered {
		t.Error("a value that's given isn't asked for")
	}
}
