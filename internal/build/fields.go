package build

import (
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/jsdrews/tuilib/pkg/form"
	"github.com/jsdrews/tuilib/pkg/geom"

	cfg "github.com/jsdrews/tui-builder/internal/config"
	"github.com/jsdrews/tui-builder/internal/expr"
)

// FieldValidator is the form's per-field check for an action input or a
// boot prompt: the declared type's format check, then the field's own
// `validate:` expression. nil when there is nothing to check — the form
// treats a nil Validate as "always acceptable".
//
// An empty answer is left to Required: this runs after it, so a blank
// optional field stays blank rather than failing a check it was never
// obliged to satisfy. A yes/no answer is never empty, so it's always
// checked.
func FieldValidator(p cfg.Parameter) func(any) error {
	typeCheck := typeValidator(p.Type)
	var prog *expr.Program
	if p.Validate != "" {
		prog, _ = expr.Compile(p.Validate) // validated at load
	}
	if typeCheck == nil && prog == nil {
		return nil
	}
	invalid := p.Invalid
	if invalid == "" {
		invalid = "not accepted"
	}
	return func(v any) error {
		if s, ok := v.(string); ok && s == "" {
			return nil
		}
		if typeCheck != nil {
			if err := typeCheck(v); err != nil {
				return err
			}
		}
		if prog != nil {
			if ok, err := expr.EvalBool(prog, map[string]any{"value": v}); err != nil || !ok {
				return fmt.Errorf("%s", invalid)
			}
		}
		return nil
	}
}

// typeValidator is the format check for a declared data type, or nil.
func typeValidator(typ string) func(any) error {
	switch typ {
	case "int":
		return func(v any) error {
			s, _ := v.(string)
			if _, err := strconv.Atoi(s); err != nil {
				return fmt.Errorf("must be a whole number")
			}
			return nil
		}
	case "duration":
		return func(v any) error {
			s, _ := v.(string)
			if _, err := time.ParseDuration(s); err != nil {
				return fmt.Errorf("must be a duration, e.g. 30s or 5m")
			}
			return nil
		}
	}
	return nil
}

// FormField builds the form field that collects p, for an action input
// or a boot prompt. The data type picks the widget: options make a
// select, bool a yes/no toggle, mask a masked input, anything else a
// text input. initial is the text field's starting value (a prompt
// pre-fills from the environment); selects and toggles start from
// p.Default.
//
// Required and the field's check are the form's own enforcement: submit
// refuses, the label gains a "*", and the offending field's border tints
// with the reason. A select always has a highlighted option, so required
// there means "picked on purpose": it starts with nothing highlighted, and
// highlights its first option when it's reached. Under the field goes its
// description, if it has one.
func FormField(key, label string, p cfg.Parameter, initial string) form.Field {
	f := bareField(key, label, p, initial)
	pick := p.Required && len(p.Options) > 0
	if p.Description == "" && !pick {
		return f
	}
	return &guidedField{Field: f, note: p.Description, pick: pick}
}

func bareField(key, label string, p cfg.Parameter, initial string) form.Field {
	check := FieldValidator(p)
	switch {
	case len(p.Options) > 0:
		return form.Select(form.SelectOptions{
			Key:         key,
			Label:       label,
			Options:     append([]string(nil), p.Options...),
			Initial:     indexOf(p.Options, p.Default),
			RequirePick: p.Required,
			Validate:    check,
		})
	case p.Type == "bool":
		return form.Confirm(form.ConfirmOptions{
			Key:      key,
			Label:    label,
			Initial:  p.Default == "true",
			Validate: check,
		})
	case p.Mask:
		// Display-only: the value is still the real string everywhere
		// else.
		return form.Password(form.PasswordOptions{
			Key:         key,
			Label:       label,
			Placeholder: p.Placeholder,
			Initial:     initial,
			Required:    p.Required,
			Validate:    check,
			MaskChar:    MaskChar(),
		})
	}
	return form.Text(form.TextOptions{
		Key:         key,
		Label:       label,
		Placeholder: p.Placeholder,
		Initial:     initial,
		Required:    p.Required,
		Validate:    check,
	})
}

// indexOf finds want in opts, or 0: a select's default is written as the
// option itself, the same way as every other input's.
func indexOf(opts []string, want string) int {
	for i, o := range opts {
		if o == want {
			return i
		}
	}
	return 0
}

// noteWidth is what a description wraps to in a form modal.
const noteWidth = 54

// guidedField is a form field with its description under it, and, on a
// required select, a highlight once the field is reached: tuilib leaves
// one with nothing highlighted until the first arrow key.
type guidedField struct {
	form.Field
	note  string
	pick  bool
	style lipgloss.Style
}

func (g *guidedField) Update(msg tea.Msg) (form.Field, tea.Cmd) {
	next, cmd := g.Field.Update(msg)
	g.Field = next
	return g, cmd
}

func (g *guidedField) Focus() tea.Cmd {
	cmd := g.Field.Focus()
	if g.pick && g.Field.Value() == "" {
		g.Field, _ = g.Field.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	return cmd
}

func (g *guidedField) SetStyles(s *form.Styles) {
	g.Field.SetStyles(s)
	if s != nil {
		g.style = s.Placeholder
	}
}

func (g *guidedField) View(r geom.Rect, focused bool) string {
	v := g.Field.View(r, focused)
	if g.note == "" {
		return v
	}
	return v + "\n" + g.style.PaddingLeft(1).Render(ansi.Wordwrap(g.note, max(r.W-1, noteWidth), ""))
}

// FieldRows is how many rows FormField's field takes in a form modal.
func FieldRows(p cfg.Parameter) int {
	rows := 3
	if n := len(p.Options); n > 0 {
		rows = min(n+2, 6)
	}
	if p.Description != "" {
		rows += lipgloss.Height(ansi.Wordwrap(p.Description, noteWidth, ""))
	}
	return rows
}
