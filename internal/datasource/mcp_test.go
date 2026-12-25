package datasource

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// An MCP server answers a tools/call over a short event stream, with the
// rows as JSON in a text item. root: reads through the event and the
// string to the rows.
func TestFetchReadsAToolCallOverAnEventStream(t *testing.T) {
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent = r.Method + " " + string(b)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\n"+
			"event: message\r\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"{\\\"items\\\":[{\\\"id\\\":1},{\\\"id\\\":2}]}\"}]}}\r\n\r\n")
	}))
	defer srv.Close()
	s, err := newHTTP(&cfg.Source{Type: "http", URL: srv.URL, Body: `{"jsonrpc":"2.0","id":1,"method":"tools/call"}`,
		Root: "result.content.0.text.items"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"id": float64(1)}, map[string]any{"id": float64(2)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !strings.HasPrefix(sent, "POST ") {
		t.Errorf("sent %q, want a POST", sent)
	}
}

func TestLastEventPrefersJSON(t *testing.T) {
	for raw, want := range map[string]string{
		"data: {\"a\":1}\n\ndata: done\n\n": `{"a":1}`,
		"data: one\n\ndata: two":            "two",
		"":                                  "",
	} {
		if got := string(lastEvent([]byte(raw))); got != want {
			t.Errorf("lastEvent(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestPathsReadThroughJSONStrings(t *testing.T) {
	v := map[string]any{"text": `{"items":[{"id":7}]}`, "plain": "a.b", "list": `[1,2]`}
	if got := Get(v, "text.items.0.id"); got != float64(7) {
		t.Errorf("Get through a string = %v, want 7", got)
	}
	if got := Get(v, "plain.x"); got != nil {
		t.Errorf("Get through text = %v, want nil", got)
	}
	if got := applyRoot(v, "list"); !reflect.DeepEqual(got, []any{float64(1), float64(2)}) {
		t.Errorf("applyRoot on a JSON string = %v, want the list", got)
	}
	if got := applyRoot(v, "plain"); got != "a.b" {
		t.Errorf("applyRoot on text = %v, want it unchanged", got)
	}
}
