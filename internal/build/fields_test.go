package build

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jsdrews/tuilib/pkg/form"
	"github.com/jsdrews/tuilib/pkg/geom"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

func TestFieldValidator(t *testing.T) {
	name := FieldValidator(cfg.Parameter{Validate: "value matches '^[a-z-]+$'", Invalid: "lowercase only"})
	if err := name("web-1x"); err == nil || err.Error() != "lowercase only" {
		t.Errorf("bad name: got %v, want the invalid message", err)
	}
	if err := name("web"); err != nil {
		t.Errorf("good name: %v", err)
	}
	if err := name(""); err != nil {
		t.Errorf("an empty optional answer isn't checked, got %v", err)
	}

	// The type's format check runs first, then the expression.
	replicas := FieldValidator(cfg.Parameter{Type: "int", Validate: "int(value) <= 10"})
	if err := replicas("ten"); err == nil || err.Error() != "must be a whole number" {
		t.Errorf("non-number: got %v", err)
	}
	if err := replicas("12"); err == nil || err.Error() != "not accepted" {
		t.Errorf("over the limit: got %v, want the default message", err)
	}
	if err := replicas("3"); err != nil {
		t.Errorf("in range: %v", err)
	}

	// A yes/no answer is a bool and is always checked.
	accept := FieldValidator(cfg.Parameter{Type: "bool", Validate: "value == true", Invalid: "must accept"})
	if err := accept(false); err == nil {
		t.Error("false should fail value == true")
	}
	if err := accept(true); err != nil {
		t.Errorf("true: %v", err)
	}

	if FieldValidator(cfg.Parameter{}) != nil {
		t.Error("nothing to check should give a nil validator")
	}
}

func TestFormFieldEnforcesRequiredOnEveryKind(t *testing.T) {
	for name, p := range map[string]cfg.Parameter{
		"text":   {Required: true},
		"masked": {Required: true, Mask: true},
	} {
		if submits(FormField("k", "K", p, "")) {
			t.Errorf("%s: an unanswered required field should fail", name)
		}
	}
	// A required select counts as picked once the user reaches it, and
	// a lone field is reached as the form opens.
	if !submits(FormField("k", "K", cfg.Parameter{Required: true, Options: []string{"eu", "us"}}, "")) {
		t.Error("required select: a reached select should submit its initial option")
	}
	// An optional select starts on its default and passes.
	if !submits(FormField("k", "K", cfg.Parameter{Options: []string{"eu", "us"}, Default: "us"}, "")) {
		t.Error("optional select should submit")
	}
	// A select's validate sees the picked option.
	if submits(FormField("k", "K", cfg.Parameter{Options: []string{"eu", "us"}, Default: "us", Validate: "value == 'eu'"}, "")) {
		t.Error("select validate should reject us")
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
