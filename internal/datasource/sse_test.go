package datasource

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

func followLines(t *testing.T, contentType, body string) []string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	s, err := newHTTP(&cfg.Source{Type: "http", URL: srv.URL, Follow: true})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := s.(StreamingSource).Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for ev := range ch {
		if ev.Err != nil {
			t.Fatal(ev.Err)
		}
		lines = append(lines, ev.Line)
	}
	return lines
}

// An SSE stream gives one line per event, its data and nothing else.
func TestFollowReadsServerSentEvents(t *testing.T) {
	got := followLines(t, "text/event-stream; charset=utf-8", ": a comment\n"+
		"event: tick\nid: 1\ndata: {\"a\":1}\n\n"+
		"data:{\"a\":2}\n\n"+
		"retry: 100\n\n"+
		"data: one\ndata: two\n\n"+
		"data: unfinished\n")
	want := []string{`{"a":1}`, `{"a":2}`, "one\ntwo", "unfinished"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Any other stream keeps its lines as they came.
func TestFollowKeepsOtherLines(t *testing.T) {
	got := followLines(t, "application/x-ndjson", "data: kept\n\n{\"a\":1}\n")
	want := []string{"data: kept", "", `{"a":1}`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
