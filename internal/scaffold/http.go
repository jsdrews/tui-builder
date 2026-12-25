package scaffold

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	neturl "net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/jsdrews/tui-builder/internal/apinames"
	"github.com/jsdrews/tui-builder/internal/config"
	"github.com/jsdrews/tui-builder/internal/datasource"
)

// HTTPOptions is what `tui-builder add http` was asked for.
type HTTPOptions struct {
	// ExecOptions holds the flags shared with add exec. Argv is unused;
	// Window.Marks is unused (Roles names the window's parameters).
	ExecOptions
	Request Request
	// Roles is --window ROLE=PARAM: page, offset, limit, search or sort,
	// each mapped to a query parameter.
	Roles []WindowRole
	// NoPaging is --no-paging: one page, and no paginate: or window:.
	NoPaging bool
	// MaxPages is --max-pages for a walk; zero writes none.
	MaxPages int
	// Environ is the environment, NAME=value, a credential's value is
	// matched against: one equal to a set variable is written as it.
	Environ []string
}

// WindowRole is one --window ROLE=PARAM for add http.
type WindowRole struct{ Role, Param string }

// windowRoles are the roles --window takes on add http.
var windowRoles = []string{"page", "offset", "limit", "search", "sort"}

// ParseWindowRole reads --window ROLE=PARAM.
func ParseWindowRole(s string) (WindowRole, error) {
	role, param, ok := strings.Cut(s, "=")
	if !ok || param == "" || !slices.Contains(windowRoles, role) {
		return WindowRole{}, fmt.Errorf("--window %s: want ROLE=PARAM, ROLE one of %s", s, strings.Join(windowRoles, ", "))
	}
	return WindowRole{role, param}, nil
}

// envVar is an app.env entry the config needs.
type envVar struct{ name, description string }

// httpPlan is what's been decided about the request, beside the plan.
type httpPlan struct {
	opts  HTTPOptions
	url   *neturl.URL
	query []queryItem
	// written are the source's request fields, in order.
	headers  *yaml.Node
	auth     *yaml.Node
	body     *yaml.Node // json:, form: or body:, with its key
	bodyKey  string
	method   string
	jsonBody any    // the body decoded, when it's JSON
	rpc      string // the JSON-RPC method, when it's a JSON-RPC call
	base     string // the URL without its query, --param values templated
	name     string
	envs     []envVar
	// minted are env vars named here (not already set): name, value.
	minted    [][2]string
	lastRef   string
	errorPath string
	// preset is the --into preset the source extends, with the path
	// past its url, and whether its auth is the one the request sent.
	preset, presetPath string
	presetAuth         bool
}

type queryItem struct {
	key, value string // value as written: a literal, ${params.X} or ${env.X}
}

// HTTPProbeSource is the source the sample request is made with: the
// request exactly as given, credentials and all, with any ${env.X} in it
// filled from the environment.
func HTTPProbeSource(r Request) (*config.Source, error) {
	expand := func(s string) (string, error) {
		var missing string
		out := envRef.ReplaceAllStringFunc(s, func(m string) string {
			name := envRef.FindStringSubmatch(m)[1]
			v, ok := os.LookupEnv(name)
			if !ok && missing == "" {
				missing = name
			}
			return v
		})
		if missing != "" {
			return "", fmt.Errorf("%s isn't set, and the request uses ${env.%s}", missing, missing)
		}
		return out, nil
	}
	url, err := expand(r.URL)
	if err != nil {
		return nil, err
	}
	src := &config.Source{Type: "http", URL: url, Method: r.Method, Headers: map[string]string{}}
	for _, h := range r.Headers {
		v, err := expand(h[1])
		if err != nil {
			return nil, err
		}
		src.Headers[h[0]] = v
	}
	if r.User != "" {
		u, err := expand(r.User)
		if err != nil {
			return nil, err
		}
		src.Headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(u))
	}
	if r.Body != "" {
		src.Body = r.Body
		if r.JSON && r.Header("Content-Type") == "" {
			src.Headers["Content-Type"] = "application/json"
		}
	}
	if r.Timeout > 0 {
		src.Timeout = r.Timeout.String()
	}
	return src, nil
}

var envRef = regexp.MustCompile(`\$\{env\.([A-Za-z_][A-Za-z0-9_]*)\}`)

// HTTPConfig infers an http source, and the component that shows it,
// from the request and one answer to it.
func HTTPConfig(opts HTTPOptions, got datasource.Probed) (Result, error) {
	p, h, err := newHTTPPlan(opts)
	if err != nil {
		return Result{}, err
	}
	if got.Status/100 != 2 {
		line := strings.TrimSpace(strings.SplitN(string(got.Body), "\n", 2)[0])
		if len(line) > 200 {
			line = line[:200] + "…"
		}
		msg := fmt.Sprintf("the request answered %d", got.Status)
		if line != "" {
			msg += ": " + line
		}
		if got.Status == 401 || got.Status == 403 {
			msg += "\n  it needs a credential: pass --header 'Authorization: Bearer …' or --user (or -H / -u to curl)"
		}
		return Result{}, fmt.Errorf("%s", msg)
	}
	if got.Stream {
		if len(opts.Roles) > 0 || opts.Window.TotalPath != "" {
			return Result{}, fmt.Errorf("the response streams, and a stream isn't paged: drop --window, or pass --no-follow if it ends")
		}
		out := Output{Stdout: []byte(strings.Join(got.Lines, "\n") + "\n"), Stream: true, Detected: opts.Follow != FollowYes}
		if err := p.stream(out); err != nil {
			return Result{}, err
		}
		return h.finish(p)
	}
	media, _, _ := mime.ParseMediaType(got.Header.Get("Content-Type"))
	if len(bytes.TrimSpace(got.Body)) == 0 {
		return Result{}, fmt.Errorf("the request answered %d with no body: nothing to show", got.Status)
	}
	if !json.Valid(bytes.TrimSpace(got.Body)) {
		if strings.HasPrefix(media, "text/") {
			p.text = true
			p.kind = "logview"
			p.comp = mapping("type", scalar("logview"), "title", scalar(p.title()), "source", scalar(p.name), "searchable", yes())
			p.note("component", "logview: the response is "+media, "")
			return h.finish(p)
		}
		return Result{}, fmt.Errorf("the response is %s, not JSON or text", orUnknown(media))
	}
	values, err := decodeSample(Output{Stdout: got.Body})
	if err != nil || len(values) == 0 {
		return Result{}, fmt.Errorf("parse the response: %v", err)
	}
	doc := values[0]
	prefix := ""
	if h.rpc != "" {
		if prefix, doc, err = h.rpcResult(p, doc); err != nil {
			return Result{}, err
		}
		if _, ok := doc.(string); ok {
			// A tool that answers in text: show it whole.
			p.root = prefix
			p.note("rows", "the tool answers in text, at "+prefix, "")
			if err := p.component("inspector", nil); err != nil {
				return Result{}, err
			}
			return h.finish(p)
		}
	}
	if opts.Component == "inspector" && opts.Root == "" && len(opts.Roles) == 0 {
		p.root = prefix
		if err := p.component("inspector", nil); err != nil {
			return Result{}, err
		}
		return h.finish(p)
	}
	sh, err := findRows([]any{doc}, opts.Root)
	if err != nil {
		return Result{}, err
	}
	p.root = joinPath(prefix, sh.root)
	if sh.inner != "" {
		p.note("rows", fmt.Sprintf("the whole object, not its %s list: pass --root %s for a table of them", sh.inner, sh.inner), "")
	}
	if p.root != "" {
		p.note("rows", "root: "+p.root, flagIf(opts.Root != "", "--root"))
	}
	if sh.single == nil && !opts.NoPaging && h.rpc == "" {
		done, err := h.paging(p, doc, sh, got)
		if err != nil {
			return Result{}, err
		}
		if done {
			return h.finish(p)
		}
	}
	rows := sh.rows
	kind := opts.Component
	if kind == "" {
		kind = "table"
		if sh.single != nil && len(opts.Columns) == 0 {
			kind = "inspector"
		}
	}
	if sh.single != nil {
		rows = []*object{sh.single}
	}
	if err := p.component(kind, rows); err != nil {
		return Result{}, err
	}
	return h.finish(p)
}

// HTTPConfigNoRun is --no-run: the source, unsampled, shown by an auto
// inspector (or a table of --columns).
func HTTPConfigNoRun(opts HTTPOptions) (Result, error) {
	p, h, err := newHTTPPlan(opts)
	if err != nil {
		return Result{}, err
	}
	if len(opts.Roles) > 0 {
		return Result{}, fmt.Errorf("--no-run: a window's total comes from a sample, so make the request once")
	}
	p.root = opts.Root
	if h.rpc != "" && p.root == "" {
		p.root = "result.structuredContent"
		p.note("rows", "root: result.structuredContent, unsampled: a tool that answers in text puts its JSON at result.content.0.text", "")
	}
	if opts.Follow == FollowYes {
		p.follow = true
		p.note("stream", "follow: true", "--follow")
		p.kind = "logview"
		p.comp = mapping("type", scalar("logview"), "title", scalar(p.title()), "source", scalar(p.name), "searchable", yes())
		return h.finish(p)
	}
	kind := opts.Component
	switch {
	case kind == "" && len(opts.Columns) > 0:
		kind = "table"
	case kind == "":
		kind = "inspector"
	case (kind == "table" || kind == "list") && len(opts.Columns) == 0:
		return Result{}, fmt.Errorf("--component %s with --no-run needs --columns: there's no sample to take them from", kind)
	}
	if err := p.component(kind, nil); err != nil {
		return Result{}, err
	}
	if kind == "inspector" {
		p.comp.HeadComment = "Not sampled (--no-run), so no columns: an auto inspector shows whatever\n" +
			"the request returns. Swap it for a table once you know the fields."
	}
	return h.finish(p)
}

func orUnknown(s string) string {
	if s == "" {
		return "of no content type"
	}
	return s
}

func joinPath(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	return a + "." + b
}

func newHTTPPlan(opts HTTPOptions) (*plan, *httpPlan, error) {
	if opts.Request.URL == "" {
		return nil, nil, fmt.Errorf("no URL")
	}
	u, err := neturl.Parse(opts.Request.URL)
	if err != nil {
		return nil, nil, err
	}
	h := &httpPlan{opts: opts, url: u}
	p := &plan{opts: opts.ExecOptions}
	p.http = h
	if strings.TrimSpace(opts.Request.Body) != "" && (opts.Request.JSON || json.Valid([]byte(opts.Request.Body))) {
		dec := json.NewDecoder(strings.NewReader(opts.Request.Body))
		dec.UseNumber()
		if v, err := decodeValue(dec); err == nil {
			h.jsonBody = v
			if valueAt(v, "jsonrpc") != nil {
				h.rpc, _ = valueAt(v, "method").(string)
			}
		}
	}
	p.name = opts.Name
	if p.name == "" {
		p.name = h.defaultName()
		p.note("name", p.name, "")
	} else {
		if !nameText.MatchString(p.name) {
			return nil, nil, fmt.Errorf("--name %q: use letters, digits, _ and -, starting with a letter", p.name)
		}
		p.note("name", p.name, "--name")
	}
	h.name = p.name
	if err := h.request(p); err != nil {
		return nil, nil, err
	}
	return p, h, nil
}

var idLike = regexp.MustCompile(`^([0-9]+|[0-9a-fA-F-]{16,}|[A-Za-z0-9_-]{24,})$`)

// defaultName names the source from the request: an MCP tool's name,
// a JSON-RPC method, or the URL's last path segment that isn't an id.
func (h *httpPlan) defaultName() string {
	if h.rpc == "tools/call" {
		if n, ok := valueAt(valueAt(h.jsonBody, "params"), "name").(string); ok && identifier(n) != "" {
			return identifier(n)
		}
	}
	if h.rpc != "" {
		parts := strings.Split(h.rpc, "/")
		if n := identifier(strings.Join(parts, "_")); n != "" {
			return n
		}
	}
	segs := strings.Split(strings.Trim(h.url.Path, "/"), "/")
	for i := len(segs) - 1; i >= 0; i-- {
		s := segs[i]
		// An id: all digits, hex, long, or holding a number under a
		// segment that names what it is (/hosts/host-003).
		if s == "" || idLike.MatchString(s) || i > 0 && strings.ContainsAny(s, "0123456789") && !strings.HasPrefix(s, "v") {
			continue
		}
		s = strings.TrimSuffix(s, ".json")
		if n := identifier(s); n != "" {
			return n
		}
	}
	if n := identifier(strings.Split(h.url.Hostname(), ".")[0]); n != "" {
		return n
	}
	return "api"
}

// request works out the source's request fields: the URL and query,
// method, headers, auth and body, with --param values templated and
// every credential moved into the environment.
func (h *httpPlan) request(p *plan) error {
	r := h.opts.Request
	params := h.opts.Params
	used := map[string]bool{}
	sub := func(v string) string {
		for _, pa := range params {
			if v == pa.Value {
				used[pa.Name] = true
				return "${params." + pa.Name + "}"
			}
		}
		return v
	}
	// The path: a --param value may span segments (cli/cli).
	path := h.url.EscapedPath()
	for _, pa := range params {
		esc := (&neturl.URL{Path: pa.Value}).EscapedPath()
		if esc == "" {
			continue
		}
		re := regexp.MustCompile(`(^|/)` + regexp.QuoteMeta(esc) + `(/|$)`)
		if re.MatchString(path) {
			path = re.ReplaceAllString(path, "${1}${params."+pa.Name+"}${2}")
			used[pa.Name] = true
		}
	}
	h.url.RawPath, h.url.Path = "", ""
	base := h.url.Scheme + "://" + h.url.Host + path

	// The query, in the order written; a credential becomes auth.
	for _, kv := range strings.Split(h.url.RawQuery, "&") {
		if kv == "" {
			continue
		}
		k, v, _ := strings.Cut(kv, "=")
		k, _ = neturl.QueryUnescape(k)
		v, _ = neturl.QueryUnescape(v)
		if isQueryKey(k) && h.auth == nil && !strings.Contains(v, "${params.") {
			ref := h.secret(v, "API_KEY", "API key for "+p.title()+".")
			h.auth = flow(mapping("api_key", flow(mapping("in", scalar("query"), "name", scalar(k), "value", scalar(ref)))))
			p.note("auth", "api_key in the query ("+k+"), from "+envName(ref), "")
			continue
		}
		h.query = append(h.query, queryItem{k, sub(v)})
	}
	h.headers = &yaml.Node{Kind: yaml.MappingNode}
	if r.User != "" {
		user, pass, _ := strings.Cut(r.User, ":")
		h.auth = flow(mapping("basic", flow(mapping(
			"user", scalar(h.secret(user, "USER", "User name for "+p.title()+".")),
			"pass", scalar(h.secret(pass, "PASS", "Password for "+p.title()+"."))))))
		p.note("auth", "basic, from the environment", "")
	}
	for _, hd := range r.Headers {
		name, value := hd[0], hd[1]
		switch lower := strings.ToLower(name); {
		case lower == "accept" && value == "application/json":
		case lower == "user-agent" && strings.HasPrefix(value, "curl/"):
		case lower == "content-type" && r.JSON && strings.HasPrefix(value, "application/json"):
		case lower == "content-type" && !r.JSON && strings.HasPrefix(value, "application/x-www-form-urlencoded") && formBody(r.Body):
		case lower == "authorization":
			h.authorization(p, value)
		case lower == "mcp-session-id":
			add(h.headers, name, scalar(value))
			p.res.Warnings = append(p.res.Warnings, "the request sends an Mcp-Session-Id, written as it is: a session expires, and the source doesn't open one, so expect to replace it")
		case lower == "cookie":
			add(h.headers, name, scalar(h.secret(value, "COOKIE", "The Cookie header for "+p.title()+".")))
			p.note("cookie", "from the environment", "")
		case secretHeader(lower):
			ref := h.secret(value, "API_KEY", "API key for "+p.title()+".")
			if h.auth == nil {
				h.auth = flow(mapping("api_key", flow(mapping("in", scalar("header"), "name", scalar(name), "value", scalar(ref)))))
				p.note("auth", "api_key in the "+name+" header, from "+envName(ref), "")
			} else {
				add(h.headers, name, scalar(ref))
			}
		default:
			if len(value) > 20 && !strings.ContainsAny(value, " ,;") && !strings.Contains(value, "${") && !strings.Contains(value, "/") {
				p.res.Warnings = append(p.res.Warnings, fmt.Sprintf("the %s header looks like it could be a credential, and is written as it is: if it is, use ${env.NAME} in its place", name))
			}
			add(h.headers, name, scalar(sub(value)))
		}
	}
	// The body: JSON as json:, URL-encoded as form:, else body:.
	switch {
	case h.jsonBody != nil:
		n := jsonNode(h.jsonBody, params, used)
		h.body, h.bodyKey = n, "json"
		if h.rpc != "" {
			p.note("request", "JSON-RPC "+h.rpc, "")
		}
	case r.Body != "" && formBody(r.Body):
		f := &yaml.Node{Kind: yaml.MappingNode}
		for _, kv := range strings.Split(r.Body, "&") {
			k, v, _ := strings.Cut(kv, "=")
			k, _ = neturl.QueryUnescape(k)
			v, _ = neturl.QueryUnescape(v)
			add(f, k, scalar(sub(v)))
		}
		h.body, h.bodyKey = f, "form"
	case r.Body != "":
		h.body, h.bodyKey = scalar(r.Body), "body"
	}
	method := r.Method
	if method == "" {
		method = "GET"
		if r.Body != "" {
			method = "POST"
		}
	}
	if def := map[bool]string{true: "POST", false: "GET"}[r.Body != ""]; method != def {
		h.method = method
	}
	for _, pa := range params {
		if !used[pa.Name] {
			return fmt.Errorf("--param %s=%s: no part of the request (path, query, header or body) is %q", pa.Name, pa.Value, pa.Value)
		}
	}
	h.url, _ = neturl.Parse(base)
	if h.url == nil {
		h.url = &neturl.URL{Path: base}
	}
	h.base = base
	return nil
}

// isQueryKey is a query parameter that carries a credential.
func isQueryKey(k string) bool {
	switch strings.ToLower(k) {
	case "api_key", "apikey", "api-key", "key", "token", "access_token", "auth", "auth_token":
		return true
	}
	return false
}

// secretHeader is a header whose name says it carries a credential.
func secretHeader(lower string) bool {
	for _, w := range []string{"key", "token", "secret", "password", "auth"} {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

func formBody(b string) bool {
	if b == "" || strings.ContainsAny(b, " \n{[") {
		return false
	}
	for _, kv := range strings.Split(b, "&") {
		if k, _, ok := strings.Cut(kv, "="); !ok || k == "" {
			return false
		}
	}
	return true
}

// authorization maps an Authorization header to auth: or a header.
func (h *httpPlan) authorization(p *plan, value string) {
	scheme, cred, ok := strings.Cut(value, " ")
	if !ok || strings.TrimSpace(cred) == "" {
		// A bare credential, no scheme.
		add(h.headers, "Authorization", scalar(h.secret(value, "TOKEN", "The Authorization header for "+p.title()+".")))
		p.note("auth", "the Authorization header, from "+envName(h.lastRef), "")
		return
	}
	switch strings.ToLower(scheme) {
	case "bearer":
		h.auth = flow(mapping("bearer", scalar(h.secret(strings.TrimSpace(cred), "TOKEN", "Bearer token for "+p.title()+"."))))
		p.note("auth", "bearer, from "+envName(h.lastRef), "")
	case "basic":
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(cred))
		user, pass, ok := strings.Cut(string(raw), ":")
		if err != nil || !ok {
			add(h.headers, "Authorization", scalar("Basic "+h.secret(strings.TrimSpace(cred), "TOKEN", "Basic credentials for "+p.title()+".")))
			return
		}
		h.auth = flow(mapping("basic", flow(mapping(
			"user", scalar(h.secret(user, "USER", "User name for "+p.title()+".")),
			"pass", scalar(h.secret(pass, "PASS", "Password for "+p.title()+"."))))))
		p.note("auth", "basic, from the environment", "")
	default:
		// token, Bot, …: kept as a header.
		add(h.headers, "Authorization", scalar(scheme+" "+h.secret(strings.TrimSpace(cred), "TOKEN", "Token for "+p.title()+".")))
		p.note("auth", "the Authorization header, its credential from "+envName(h.lastRef), "")
	}
}

func envName(ref string) string {
	if m := envRef.FindStringSubmatch(ref); m != nil {
		return m[1]
	}
	return ref
}

// secret is how a credential is written: ${env.NAME}. A value already
// ${env.X} stays; one equal to a set variable is written as that
// variable; otherwise NAME is the source's name and suffix. Each is
// declared in app.env.
func (h *httpPlan) secret(value, suffix, description string) string {
	name := ""
	switch {
	case envRef.MatchString(value):
		name = envRef.FindStringSubmatch(value)[1]
		if strings.TrimSpace(value) != "${env."+name+"}" {
			h.declare(name, description)
			h.lastRef = value
			return value
		}
	case value != "":
		name = matchEnv(h.opts.Environ, value)
	}
	if name == "" {
		name = strings.ToUpper(strings.ReplaceAll(h.sourceName(), "-", "_")) + "_" + suffix
		h.minted = append(h.minted, [2]string{name, value})
	}
	h.declare(name, description)
	h.lastRef = "${env." + name + "}"
	return h.lastRef
}

func (h *httpPlan) declare(name, description string) {
	for _, e := range h.envs {
		if e.name == name {
			return
		}
	}
	h.envs = append(h.envs, envVar{name, description})
}

// matchEnv is the variable whose value is v, preferring one named like
// a credential. Short values (under 8) are never matched.
func matchEnv(environ []string, v string) string {
	if len(v) < 8 {
		return ""
	}
	var names []string
	for _, kv := range environ {
		k, val, ok := strings.Cut(kv, "=")
		if ok && val == v && k != "" {
			names = append(names, k)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	for _, n := range names {
		u := strings.ToUpper(n)
		for _, w := range []string{"TOKEN", "KEY", "SECRET", "PASS", "AUTH"} {
			if strings.Contains(u, w) {
				return n
			}
		}
	}
	return names[0]
}

// jsonNode writes a decoded JSON body as YAML, templating --param values
// in it: a string equal to one becomes ${params.NAME}, as does a number
// for a parameter typed int or number.
func jsonNode(v any, params []Param, used map[string]bool) *yaml.Node {
	switch x := v.(type) {
	case *object:
		m := &yaml.Node{Kind: yaml.MappingNode}
		for _, k := range x.keys {
			add(m, k, jsonNode(x.vals[k], params, used))
		}
		return m
	case []any:
		s := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
		for _, e := range x {
			s.Content = append(s.Content, jsonNode(e, params, used))
		}
		if len(x) == 0 || !allScalars(x) {
			s.Style = 0
		}
		return s
	case string:
		for _, pa := range params {
			if x == pa.Value {
				used[pa.Name] = true
				return scalar("${params." + pa.Name + "}")
			}
		}
		return scalar(x)
	case json.Number:
		for _, pa := range params {
			if x.String() == pa.Value {
				used[pa.Name] = true
				return scalar("${params." + pa.Name + "}")
			}
		}
		tag := "!!int"
		if strings.ContainsAny(x.String(), ".eE") {
			tag = "!!float"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: x.String()}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(x)}
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	}
	return scalar(fmt.Sprint(v))
}

// valueAt is an object's value for k, or nil.
func valueAt(v any, k string) any {
	if o, ok := v.(*object); ok && o != nil {
		return o.vals[k]
	}
	return nil
}

func (h *httpPlan) sourceName() string { return h.name }

// rpcResult reads a JSON-RPC answer: an error fails, and an MCP tool's
// rows are found in structuredContent or the JSON in its text. It
// returns the path to what's shown, and the value there.
func (h *httpPlan) rpcResult(p *plan, doc any) (string, any, error) {
	if _, ok := doc.(*object); !ok {
		return "", doc, nil
	}
	h.errorPath = "error.message"
	if e := valueAt(doc, "error"); e != nil {
		return "", nil, fmt.Errorf("the server answered a JSON-RPC error: %v", valueAt(e, "message"))
	}
	res := valueAt(doc, "result")
	if _, ok := res.(*object); !ok {
		return "", doc, nil
	}
	if h.rpc != "tools/call" {
		return "result", res, nil
	}
	content, _ := valueAt(res, "content").([]any)
	text := ""
	if len(content) > 0 {
		text, _ = valueAt(content[0], "text").(string)
	}
	if valueAt(res, "isError") == true {
		return "", nil, fmt.Errorf("the tool answered with an error: %s", strings.TrimSpace(text))
	}
	if sc := valueAt(res, "structuredContent"); sc != nil {
		p.note("rows", "the tool's structuredContent", "")
		return "result.structuredContent", sc, nil
	}
	if len(content) > 0 {
		if vs, err := decodeSample(Output{Stdout: []byte(text)}); err == nil && len(vs) == 1 {
			p.note("rows", "the JSON in the tool's text", "")
			return "result.content.0.text", vs[0], nil
		}
		return "result.content.0.text", text, nil
	}
	return "result", res, nil
}

// paging reads the response for paging, the first rule that matches:
// a seekable window, a Link header, a next URL, a cursor. It reports
// whether it planned the component too (a window does).
func (h *httpPlan) paging(p *plan, doc any, sh shape, got datasource.Probed) (bool, error) {
	q := map[string]string{}
	for _, it := range h.query {
		q[it.key] = it.value
	}
	role := map[string]string{}
	for _, r := range h.opts.Roles {
		if _, ok := q[r.Param]; !ok && r.Role != "search" && r.Role != "sort" {
			p.res.Warnings = append(p.res.Warnings, fmt.Sprintf("--window %s=%s: the request has no %s parameter, so it's written but wasn't seen", r.Role, r.Param, r.Param))
		}
		role[r.Role] = r.Param
	}
	firstIn := func(names []string, numeric bool) string {
		for _, n := range names {
			if v, ok := q[n]; ok {
				if _, err := strconv.Atoi(v); !numeric || err == nil {
					return n
				}
			}
		}
		return ""
	}
	if len(h.opts.Roles) == 0 {
		role["page"] = firstIn(apinames.Page, true)
		role["offset"] = firstIn(apinames.Offset, true)
		role["limit"] = firstIn(apinames.Size, true)
		role["search"] = firstIn(apinames.Search, false)
		role["sort"] = firstIn(apinames.Sort, false)
	}
	total := h.opts.Window.TotalPath
	how := flagIf(total != "", "--total-path")
	if total == "" {
		total = findTotal(doc, sh.root)
		if total == "" {
			for _, name := range []string{"X-Total-Count", "X-Total", "Total-Count"} {
				if got.Header.Get(name) != "" {
					total = "header:" + name
				}
			}
		}
	} else if _, ok := asNumber(doc, total); !ok && !strings.HasPrefix(total, "header:") {
		return false, fmt.Errorf("--total-path %s: the response has no number at %s", total, total)
	}

	// 1. A seekable window.
	if total != "" && role["limit"] != "" && (role["page"] != "" || role["offset"] != "" || len(h.opts.Roles) == 0) {
		win := &yaml.Node{Kind: yaml.MappingNode}
		switch {
		case role["offset"] != "":
			add(win, "offset_param", scalar(role["offset"]))
		case role["page"] != "":
			add(win, "page_param", scalar(role["page"]))
			if q[role["page"]] == "0" {
				add(win, "page_start", intNode(0))
			}
		default:
			add(win, "page_param", scalar("page"))
			p.res.Warnings = append(p.res.Warnings, "the response has a total and the request a page size, but no page or offset parameter: page_param: page is a guess; check it, or name it with --window page=PARAM")
		}
		add(win, "limit_param", scalar(role["limit"]))
		if n, err := strconv.Atoi(q[role["limit"]]); err == nil && n > 0 {
			add(win, "page_size", intNode(n))
		}
		add(win, "total_path", scalar(total))
		if role["search"] != "" {
			add(win, "search_param", scalar(role["search"]))
		}
		sorted := false
		if role["sort"] != "" {
			add(win, "sort_param", scalar(role["sort"]))
			// One sampled sort value names one field; it's the column
			// that sorts until the rest are listed.
			if v := strings.TrimPrefix(q[role["sort"]], "-"); v != "" && !strings.Contains(v, "${") {
				add(win, "sort_fields", flow(flowSeq([]string{v})))
				if strings.HasPrefix(q[role["sort"]], "-") {
					add(win, "sort_desc_prefix", scalar("-"))
				}
				p.note("sort", "by "+v+", the field the request sorted by; list the others the API takes in sort_fields", "")
				sorted = true
			}
		}
		h.dropQuery(role["offset"], role["page"], role["limit"], role["search"], role["sort"])
		p.note("window", "seekable, total at "+total, how)
		return true, h.windowTable(p, win, sh, role["search"] != "", sorted)
	}
	if total != "" && how != "" {
		return false, fmt.Errorf("--total-path: a window needs a page size parameter (and a page or offset one) in the request; name them with --window")
	}
	walk := func(w *yaml.Node, what string, drop ...string) (bool, error) {
		if h.opts.MaxPages > 0 {
			add(w, "max_pages", intNode(h.opts.MaxPages))
		}
		w.Style = yaml.FlowStyle
		p.paginate = w
		h.dropQuery(drop...)
		cap := "up to 20 pages"
		if h.opts.MaxPages > 0 {
			cap = fmt.Sprintf("up to %d pages (--max-pages)", h.opts.MaxPages)
		}
		p.note("paging", what+", walking every page, "+cap, "")
		return false, nil
	}
	// 2. A Link header.
	if strings.Contains(got.Header.Get("Link"), `rel="next"`) {
		return walk(mapping("strategy", scalar("link"), "next_path", scalar("link:next")), "the Link header", role["page"])
	}
	env, _ := doc.(*object)
	// 3. A next URL in the body.
	for _, n := range apinames.Next {
		if s, ok := valueAt(env, n).(string); ok && (strings.Contains(s, "://") || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "?")) {
			return walk(mapping("strategy", scalar("link"), "next_path", scalar(n)), "a next URL at "+n)
		}
	}
	// 4. A cursor in the body, at the top or one level down.
	if path := cursorPath(env); path != "" {
		param := firstIn(apinames.CursorIn, false)
		if param == "" {
			param = "cursor"
			p.res.Warnings = append(p.res.Warnings, "the response has a cursor at "+path+", and the request no parameter to send it back in: cursor_param: cursor is a guess; check it")
		}
		w := mapping("strategy", scalar("cursor"), "cursor_path", scalar(path), "cursor_param", scalar(param))
		if role["limit"] != "" {
			add(w, "limit_param", scalar(role["limit"]))
			if n, err := strconv.Atoi(q[role["limit"]]); err == nil {
				add(w, "page_size", intNode(n))
			}
		}
		return walk(w, "a cursor at "+path, param, role["limit"])
	}
	return false, nil
}

// cursorPath finds a next-page cursor in a body's envelope: a non-empty
// string named like one, at the top or one object down.
func cursorPath(env *object) string {
	find := func(m any) string {
		for _, n := range apinames.CursorOut {
			if s, ok := valueAt(m, n).(string); ok && s != "" {
				return n
			}
		}
		return ""
	}
	if env == nil {
		return ""
	}
	if n := find(env); n != "" {
		return n
	}
	for _, k := range env.keys {
		if m, ok := env.vals[k].(*object); ok {
			if n := find(m); n != "" {
				return k + "." + n
			}
		}
	}
	return ""
}

func (h *httpPlan) dropQuery(keys ...string) {
	h.query = slices.DeleteFunc(h.query, func(it queryItem) bool { return it.key != "" && slices.Contains(keys, it.key) })
}

// windowTable plans the table (or eventlog) over a seekable window.
func (h *httpPlan) windowTable(p *plan, win *yaml.Node, sh shape, search, sorted bool) error {
	if p.opts.Refresh > 0 {
		return fmt.Errorf("--refresh: a window refetches as you scroll, filter and sort, so it isn't polled")
	}
	comp := p.opts.Component
	if comp == "" {
		comp = "table"
	}
	rows := sh.rows
	fs := fields(rows)
	switch comp {
	case "table":
		// A window sorts on the server: by sort_fields, when there are any.
		p.unsorted = true
		_ = sorted
		cols, _, err := p.columns(rows)
		if err != nil {
			return err
		}
		p.kind = comp
		p.comp, p.more = p.table(p.title(), cols, "")
		if !search {
			dropKeys(p.comp, "filterable")
		}
	case "eventlog":
		key := markKey(fs, len(rows))
		text := eventTextField(fs)
		if key == "" || text == "" {
			return fmt.Errorf("--component eventlog needs a key unique in every row and a text field, and the sample has %s", map[bool]string{true: "no key", false: "no text"}[key == ""])
		}
		p.kind = comp
		ev := mapping("type", scalar("eventlog"), "title", scalar(p.title()), "source", scalar(p.name), "key", scalar(key), "text", scalar(text), "searchable", yes())
		if search {
			add(ev, "filterable", yes())
		}
		p.comp = ev
	default:
		return fmt.Errorf("--component %s: a window is paged by a table or an eventlog", comp)
	}
	p.window = win
	p.note("component", comp, flagIf(p.opts.Component != "", "--component"))
	return nil
}

// source writes the http source's request fields.
func (h *httpPlan) source() *yaml.Node {
	src := mapping("type", scalar("http"))
	if h.preset != "" {
		src = mapping("extends", scalar(h.preset), "url", scalar(h.presetPath))
	} else {
		add(src, "url", scalar(h.base))
	}
	if h.method != "" {
		add(src, "method", scalar(h.method))
	}
	if len(h.query) > 0 {
		q := &yaml.Node{Kind: yaml.MappingNode}
		for _, it := range h.query {
			add(q, it.key, scalar(it.value))
		}
		add(src, "query", q)
	}
	if len(h.headers.Content) > 0 {
		add(src, "headers", h.headers)
	}
	if h.auth != nil && !h.presetAuth {
		add(src, "auth", h.auth)
	}
	if h.body != nil {
		add(src, h.bodyKey, h.body)
	}
	if h.errorPath != "" {
		add(src, "error_path", scalar(h.errorPath))
	}
	return src
}

// finish writes the config, as add exec's does, with the app.env the
// credentials need.
func (h *httpPlan) finish(p *plan) (Result, error) {
	p.origin = "add http " + h.originText()
	for _, e := range h.envs {
		p.envs = append(p.envs, e)
	}
	res, err := p.finish()
	if err != nil {
		return res, err
	}
	for _, m := range h.minted {
		res.Exports = append(res.Exports, m[0])
	}
	return res, nil
}

// originText is how the request was given, for the config's comment:
// the URL, or the curl command with its credentials left out.
func (h *httpPlan) originText() string {
	r := h.opts.Request
	if len(r.Curl) == 0 {
		return r.URL
	}
	return "-- " + ShellJoin(RedactCurl(r.Curl))
}

// RedactCurl replaces credentials in a curl command with "…".
func RedactCurl(argv []string) []string {
	out := slices.Clone(argv)
	for i := 1; i < len(out); i++ {
		switch out[i] {
		case "-u", "--user", "--oauth2-bearer", "-b", "--cookie":
			if i+1 < len(out) {
				out[i+1] = "…"
			}
		case "-H", "--header":
			if i+1 < len(out) {
				name, _, _ := strings.Cut(out[i+1], ":")
				l := strings.ToLower(strings.TrimSpace(name))
				if l == "authorization" || l == "cookie" || secretHeader(l) {
					out[i+1] = name + ": …"
				}
			}
		}
	}
	if u, err := neturl.Parse(out[len(out)-1]); err == nil && u.RawQuery != "" {
		parts := strings.Split(u.RawQuery, "&")
		for i, kv := range parts {
			k, _, _ := strings.Cut(kv, "=")
			if name, err := neturl.QueryUnescape(k); err == nil && isQueryKey(name) {
				parts[i] = k + "=…"
			}
		}
		u.RawQuery = ""
		out[len(out)-1] = u.String() + "?" + strings.Join(parts, "&")
	}
	return out
}

// flow sets a node to flow style and returns it.
func flow(n *yaml.Node) *yaml.Node {
	n.Style = yaml.FlowStyle
	return n
}
