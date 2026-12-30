package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jsdrews/tuilib/pkg/form"
	"github.com/jsdrews/tuilib/pkg/geom"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// `required: true` on a boot prompt used to pass load and then let an
// empty value through, because the form never heard about it.
func TestPromptFieldsEnforceRequiredAndType(t *testing.T) {
	t.Setenv("GH_USER", "")
	t.Setenv("GH_TOKEN", "")
	t.Setenv("LIMIT", "abc")
	t.Setenv("NOTE", "")
	prompts := []cfg.Prompt{
		{Key: "GH_USER", Parameter: cfg.Parameter{Required: true}},
		{Key: "GH_TOKEN", Parameter: cfg.Parameter{Required: true, Mask: true}},
		{Key: "LIMIT", Parameter: cfg.Parameter{Type: "int"}},
		{Key: "NOTE"},
	}
	fields := promptFields(prompts)
	for i, wantOK := range []bool{false, false, false, true} {
		if got := submits(fields[i]); got != wantOK {
			t.Errorf("%s: submitted = %v, want %v", prompts[i].Key, got, wantOK)
		}
	}
}

// submits reports whether a form holding only f accepts enter. The
// form owns the required and validate checks, so this is the only way
// to see them.
func submits(f form.Field) bool {
	m := form.New(form.Options{Fields: []form.Field{f}})
	m.SetRect(geom.New(0, 0, 80, 40))
	m.View()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return submitted(cmd)
}

func submitted(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	switch msg := cmd().(type) {
	case form.SubmittedMsg:
		return true
	case tea.BatchMsg:
		for _, c := range msg {
			if submitted(c) {
				return true
			}
		}
	}
	return false
}
