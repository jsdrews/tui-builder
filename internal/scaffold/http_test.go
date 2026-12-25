package scaffold

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jsdrews/tui-builder/internal/datasource"
)

// addHTTP samples argv (a curl command) against handler, as add http does.
func addHTTP(t *testing.T, handler http.HandlerFunc, argv string, edit func(*HTTPOptions)) (Result, error) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	req, err := ParseCurl(strings.Fields(strings.ReplaceAll(argv, "SRV", srv.URL)))
	if err != nil {
		t.Fatal(err)
	}
	opts := HTTPOptions{Request: req}
	if edit != nil {
		edit(&opts)
	}
	probe, err := HTTPProbeSource(req)
	if err != nil {
		t.Fatal(err)
	}
	got, err := datasource.Probe(context.Background(), probe, StreamWindow, StreamLines)
	if err != nil {
		t.Fatal(err)
	}
	return HTTPConfig(opts, got)
}

func jsonHandler(body string, headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}
}

func wantIn(t *testing.T, cfg []byte, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(string(cfg), p) {
			t.Errorf("config lacks %q:\n%s", p, cfg)
		}
	}
}

const rows = `[{"id":1,"name":"a","status":"open"},{"id":2,"name":"b","status":"closed"}]`

func TestAddHTTPWindow(t *testing.T) {
	res, err := addHTTP(t, jsonHandler(`{"total":230,"entries":`+rows+`}`),
		"curl SRV/tickets?page=1&per_page=50&q=&order_by=-name&status=open", nil)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, res.Config, "url: http://127.0.0.1", "root: entries", "query:\n        status: open",
		"page_param: page", "limit_param: per_page", "page_size: 50", "total_path: total",
		"search_param: q", "sort_param: order_by", "sort_fields: [name]", "sort_desc_prefix: '-'")
	if strings.Contains(string(res.Config), "per_page: \"50\"") {
		t.Errorf("the page size stayed in query:\n%s", res.Config)
	}
}

func TestAddHTTPWalks(t *testing.T) {
	for name, tc := range map[string]struct {
		h    http.HandlerFunc
		url  string
		want string
	}{
		"link":   {jsonHandler(rows, "Link", `<http://x/?page=2>; rel="next"`), "SRV/r?per_page=2", "paginate: {strategy: link, next_path: 'link:next'}"},
		"next":   {jsonHandler(`{"next":"http://x/?page=2","results":` + rows + `}`), "SRV/r", "paginate: {strategy: link, next_path: next}"},
		"cursor": {jsonHandler(`{"ok":true,"channels":` + rows + `,"response_metadata":{"next_cursor":"c2"}}`), "SRV/r?limit=2&cursor=", "paginate: {strategy: cursor, cursor_path: response_metadata.next_cursor, cursor_param: cursor, limit_param: limit, page_size: 2}"},
	} {
		res, err := addHTTP(t, tc.h, "curl "+tc.url, func(o *HTTPOptions) { o.Root = map[string]string{"cursor": "channels"}[name] })
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		wantIn(t, res.Config, tc.want)
	}
}

func TestAddHTTPCredentials(t *testing.T) {
	var got http.Header
	h := func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		jsonHandler(rows)(w, r)
	}
	res, err := addHTTP(t, h, "curl -u me:secret-pass -H X-Api-Key:abcdefgh123 SRV/issues", func(o *HTTPOptions) {
		o.Environ = []string{"MY_KEY=abcdefgh123", "OTHER=abcdefgh123"}
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("X-Api-Key") != "abcdefgh123" || !strings.HasPrefix(got.Get("Authorization"), "Basic ") {
		t.Errorf("the sample didn't send the credentials: %v", got)
	}
	wantIn(t, res.Config, "auth: {basic: {user: '${env.ISSUES_USER}', pass: '${env.ISSUES_PASS}'}}",
		"X-Api-Key: ${env.MY_KEY}", "- name: MY_KEY", "- name: ISSUES_PASS")
	if strings.Contains(string(res.Config), "secret-pass") || strings.Contains(string(res.Config), "abcdefgh123") {
		t.Errorf("a credential reached the config:\n%s", res.Config)
	}
	if strings.Join(res.Exports, " ") != "ISSUES_USER ISSUES_PASS" {
		t.Errorf("exports %v, want the two named here", res.Exports)
	}
}

func TestAddHTTPParams(t *testing.T) {
	var body string
	h := func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		jsonHandler(rows)(w, r)
	}
	res, err := addHTTP(t, h, `curl --json {"repo":"cli/cli","n":5} SRV/repos/cli/cli/issues?state=open`, func(o *HTTPOptions) {
		o.Params = []Param{{Name: "repo", Value: "cli/cli"}, {Name: "state", Value: "open"}, {Name: "n", Value: "5", Type: "int"}}
	})
	if err != nil {
		t.Fatal(err)
	}
	if body != `{"repo":"cli/cli","n":5}` {
		t.Errorf("sent %q", body)
	}
	wantIn(t, res.Config, "/repos/${params.repo}/issues", "state: ${params.state}",
		"json:\n        repo: ${params.repo}\n        n: ${params.n}", "repo: {default: cli/cli}")

	_, err = addHTTP(t, h, "curl SRV/a", func(o *HTTPOptions) { o.Params = []Param{{Name: "x", Value: "nope"}} })
	if err == nil || !strings.Contains(err.Error(), `no part of the request (path, query, header or body) is "nope"`) {
		t.Errorf("an unmatched --param: %v", err)
	}
}

func TestAddHTTPMCP(t *testing.T) {
	sse := func(result string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":%s}\n\n", result)
		}
	}
	call := `curl -H Accept:application/json,text/event-stream --json {"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_issues","arguments":{}}} SRV/mcp`
	res, err := addHTTP(t, sse(`{"content":[{"type":"text","text":"{\"issues\":`+strings.ReplaceAll(rows, `"`, `\"`)+`}"}]}`), call, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, res.Config, "list_issues:\n      type: http", "root: result.content.0.text.issues", "error_path: error.message",
		"method: tools/call", "Accept: application/json,text/event-stream", "type: table")

	res, err = addHTTP(t, sse(`{"content":[],"structuredContent":{"days":`+rows+`}}`), call, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, res.Config, "root: result.structuredContent.days")

	_, err = addHTTP(t, sse(`{"isError":true,"content":[{"type":"text","text":"upstream down"}]}`), call, nil)
	if err == nil || !strings.Contains(err.Error(), "the tool answered with an error: upstream down") {
		t.Errorf("isError: %v", err)
	}
}

func TestAddHTTPRefusesAFailure(t *testing.T) {
	h := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"message":"bad credentials"}`)
	}
	_, err := addHTTP(t, h, "curl SRV/a", nil)
	if err == nil || !strings.Contains(err.Error(), `answered 401: {"message":"bad credentials"}`) || !strings.Contains(err.Error(), "--header") {
		t.Errorf("got %v", err)
	}
}

func TestAddHTTPIntoAPreset(t *testing.T) {
	srvURL := ""
	res, err := addHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		srvURL = "http://" + r.Host
		jsonHandler(rows)(w, r)
	}, "curl --oauth2-bearer tok-123456789 SRV/v1/things", nil)
	if err != nil {
		t.Fatal(err)
	}
	old := []byte(`app:
  title: API
  env:
    - name: API_URL
      default: ` + srvURL + `/v1
    - name: API_TOKEN
      required: true
data:
  presets:
    api:
      type: http
      url: ${env.API_URL}
      auth: {bearer: '${env.API_TOKEN}'}
  sources:
    other:
      extends: api
      url: /other
tui:
  components:
    other:
      type: inspector
      source: other
      auto: true
  screen:
    layout:
      component: other
`)
	t.Setenv("API_TOKEN", "x")
	sp, err := SpliceInto(old, res, "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, sp.New, "    things:\n      extends: api\n      url: /things\n")
	if strings.Contains(string(sp.New), "THINGS_TOKEN") || len(sp.Exports) != 0 {
		t.Errorf("the preset's auth wasn't used: exports %v\n%s", sp.Exports, sp.New)
	}
}
