package build

import (
	"strings"
	"testing"

	"github.com/jsdrews/tuilib/pkg/geom"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// A required select has nothing highlighted until it's reached, then its
// first option: nothing for the arrow keys to find first.
func TestRequiredSelectHighlightsWhenReached(t *testing.T) {
	f := FormField("part", "Part", cfg.Parameter{Required: true, Options: []string{"request", "response"}}, "")
	if got := f.Value(); got != "" {
		t.Errorf("before it's reached: %q", got)
	}
	f.Focus()
	if got := f.Value(); got != "request" {
		t.Errorf("once reached: %q", got)
	}
}

func TestFieldShowsItsDescription(t *testing.T) {
	p := cfg.Parameter{Description: "which message of the entry to return"}
	v := FormField("id", "Id", p, "").View(geom.New(0, 0, 40, 10), false)
	if !strings.Contains(v, "which message") {
		t.Errorf("no description in:\n%s", v)
	}
	if got := FieldRows(p); got != 4 {
		t.Errorf("FieldRows = %d", got)
	}
}
