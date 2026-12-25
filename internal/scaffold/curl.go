package scaffold

import (
	"fmt"
	neturl "net/url"
	"os"
	"strings"
	"time"
)

// Request is the one request `add http` samples: from a URL and its
// flags, or read from a curl command.
type Request struct {
	Method string // "" is GET, or POST with a body
	URL    string // absolute, with its query
	// Headers are in the order given, names as written.
	Headers [][2]string
	// Body is sent as written. JSON says it's JSON (--json, or a JSON
	// Content-Type).
	Body string
	JSON bool
	// User is basic auth: user:pass.
	User string
	// Timeout is curl's --max-time.
	Timeout time.Duration
	// Curl is the curl command as given, for the config's comment.
	Curl []string
}

// Header is the request's last value for a header, by any case.
func (r *Request) Header(name string) string {
	v := ""
	for _, h := range r.Headers {
		if strings.EqualFold(h[0], name) {
			v = h[1]
		}
	}
	return v
}

// curl flags that take a value, by every spelling.
var curlValue = map[string]string{
	"-X": "request", "--request": "request",
	"-H": "header", "--header": "header",
	"-d": "data", "--data": "data", "--data-ascii": "data",
	"--data-raw": "data-raw", "--data-binary": "data-binary",
	"--data-urlencode": "data-urlencode",
	"--json":           "json",
	"-u":               "user", "--user": "user",
	"-b": "cookie", "--cookie": "cookie",
	"-A": "user-agent", "--user-agent": "user-agent",
	"-e": "referer", "--referer": "referer",
	"--oauth2-bearer": "bearer",
	"--url":           "url",
	"-m":              "max-time", "--max-time": "max-time",
	"-o": "output", "--output": "output",
	"--connect-timeout": "ignore-value",
	"-w":                "ignore-value", "--write-out": "ignore-value",
}

// curl flags that take none: what they do to the request, or nothing.
var curlBool = map[string]string{
	"-G": "get", "--get": "get",
	"-L": "ignore", "--location": "ignore",
	"-s": "ignore", "--silent": "ignore",
	"-S": "ignore", "--show-error": "ignore",
	"-f": "ignore", "--fail": "ignore", "--fail-with-body": "ignore",
	"-v": "ignore", "--verbose": "ignore",
	"-i": "ignore", "--include": "ignore",
	"-N": "ignore", "--no-buffer": "ignore",
	"--compressed": "ignore", "--no-progress-meter": "ignore",
	"-#": "ignore", "--progress-bar": "ignore",
}

// curlRefused are flags with a reason they can't be translated.
var curlRefused = map[string]string{
	"-F": "a multipart upload, which an http source doesn't send", "--form": "a multipart upload, which an http source doesn't send",
	"-k": "an http source always checks certificates", "--insecure": "an http source always checks certificates",
	"-T": "an upload, which an http source doesn't send", "--upload-file": "an upload, which an http source doesn't send",
	"-I": "a HEAD request has no body to sample", "--head": "a HEAD request has no body to sample",
	"--cert": "an http source doesn't send client certificates", "-E": "an http source doesn't send client certificates",
	"-x": "an http source uses the environment's proxy (HTTPS_PROXY)", "--proxy": "an http source uses the environment's proxy (HTTPS_PROXY)",
	"--unix-socket": "an http source doesn't connect over a unix socket",
	"-K":            "a config file of flags; put them on the command line", "--config": "a config file of flags; put them on the command line",
}

// ParseCurl reads a curl command (argv[0] is curl) into a Request. It
// doesn't run it.
func ParseCurl(argv []string) (Request, error) {
	if len(argv) == 0 || !strings.HasSuffix(argv[0], "curl") {
		return Request{}, fmt.Errorf("after -- add http takes a curl command: tui-builder add http -- curl -s https://…")
	}
	r := Request{Curl: argv}
	var data []string
	get := false
	var url string
	seturl := func(u string) error {
		if url != "" {
			return fmt.Errorf("curl: two URLs (%s and %s); add http samples one request", url, u)
		}
		url = u
		return nil
	}
	apply := func(what, flag, v string) error {
		switch what {
		case "request":
			r.Method = strings.ToUpper(v)
		case "header":
			name, value, ok := strings.Cut(v, ":")
			if !ok {
				if strings.HasPrefix(v, "@") {
					return fmt.Errorf("curl %s %s: headers from a file; put each on the command line", flag, v)
				}
				return fmt.Errorf("curl %s %q: want 'Name: value'", flag, v)
			}
			r.Headers = append(r.Headers, [2]string{strings.TrimSpace(name), strings.TrimSpace(value)})
		case "data", "data-binary", "data-raw":
			if what != "data-raw" && strings.HasPrefix(v, "@") {
				b, err := readData(v[1:])
				if err != nil {
					return fmt.Errorf("curl %s %s: %w", flag, v, err)
				}
				v = string(b)
				if what == "data" {
					v = strings.NewReplacer("\r", "", "\n", "").Replace(v)
				}
			}
			data = append(data, v)
		case "data-urlencode":
			enc, err := urlencodeData(v)
			if err != nil {
				return fmt.Errorf("curl %s %s: %w", flag, v, err)
			}
			data = append(data, enc)
		case "json":
			if strings.HasPrefix(v, "@") {
				b, err := readData(v[1:])
				if err != nil {
					return fmt.Errorf("curl %s %s: %w", flag, v, err)
				}
				v = string(b)
			}
			data = append(data, v)
			r.JSON = true
		case "user":
			r.User = v
		case "cookie":
			if !strings.Contains(v, "=") {
				return fmt.Errorf("curl %s %s: cookies from a file; pass them as 'name=value'", flag, v)
			}
			r.Headers = append(r.Headers, [2]string{"Cookie", v})
		case "user-agent":
			r.Headers = append(r.Headers, [2]string{"User-Agent", v})
		case "referer":
			r.Headers = append(r.Headers, [2]string{"Referer", v})
		case "bearer":
			r.Headers = append(r.Headers, [2]string{"Authorization", "Bearer " + v})
		case "url":
			return seturl(v)
		case "max-time":
			d, err := time.ParseDuration(v + "s")
			if err != nil {
				return fmt.Errorf("curl %s %s: want seconds", flag, v)
			}
			r.Timeout = d
		case "output":
			if v != "-" && v != "/dev/null" {
				return fmt.Errorf("curl %s %s: add http reads the response itself; drop -o", flag, v)
			}
		case "get":
			get = true
		}
		return nil
	}
	args := argv[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		next := func(flag string) (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("curl %s: needs a value", flag)
			}
			i++
			return args[i], nil
		}
		switch {
		case a == "--":
			for _, u := range args[i+1:] {
				if err := seturl(u); err != nil {
					return Request{}, err
				}
			}
			i = len(args)
		case strings.HasPrefix(a, "--"):
			if why, ok := curlRefused[a]; ok {
				return Request{}, fmt.Errorf("curl %s: %s", a, why)
			}
			if what, ok := curlBool[a]; ok {
				if err := apply(what, a, ""); err != nil {
					return Request{}, err
				}
				continue
			}
			what, ok := curlValue[a]
			if !ok {
				return Request{}, fmt.Errorf("curl %s: add http doesn't translate this flag; drop it, or say what it's for in an issue", a)
			}
			v, err := next(a)
			if err != nil {
				return Request{}, err
			}
			if err := apply(what, a, v); err != nil {
				return Request{}, err
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			// A cluster of short flags (-sSL), the last of which may take a
			// value, attached (-XPOST) or as the next argument.
			for j := 1; j < len(a); j++ {
				f := "-" + string(a[j])
				if why, ok := curlRefused[f]; ok {
					return Request{}, fmt.Errorf("curl %s: %s", f, why)
				}
				if what, ok := curlBool[f]; ok {
					if err := apply(what, f, ""); err != nil {
						return Request{}, err
					}
					continue
				}
				what, ok := curlValue[f]
				if !ok {
					return Request{}, fmt.Errorf("curl %s: add http doesn't translate this flag; drop it, or say what it's for in an issue", f)
				}
				v := a[j+1:]
				if v == "" {
					var err error
					if v, err = next(f); err != nil {
						return Request{}, err
					}
				}
				if err := apply(what, f, v); err != nil {
					return Request{}, err
				}
				break
			}
		default:
			if err := seturl(a); err != nil {
				return Request{}, err
			}
		}
	}
	if url == "" {
		return Request{}, fmt.Errorf("curl: no URL")
	}
	if !strings.Contains(url, "://") {
		url = "http://" + url // as curl does
	}
	u, err := neturl.Parse(url)
	if err != nil || u.Host == "" {
		return Request{}, fmt.Errorf("curl: %q isn't a URL", url)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return Request{}, fmt.Errorf("curl: %s: add http takes http and https URLs", url)
	}
	body := strings.Join(data, "&")
	if r.JSON {
		body = strings.Join(data, "")
		if r.Header("Content-Type") == "" {
			r.Headers = append(r.Headers, [2]string{"Content-Type", "application/json"})
		}
		if r.Header("Accept") == "" {
			r.Headers = append(r.Headers, [2]string{"Accept", "application/json"})
		}
	}
	switch {
	case get && len(data) > 0:
		// -G: the data is the query.
		if u.RawQuery != "" {
			u.RawQuery += "&"
		}
		u.RawQuery += body
		if r.Method == "" {
			r.Method = "GET"
		}
	case len(data) > 0:
		r.Body = body
		if r.Method == "" {
			r.Method = "POST"
		}
		if !r.JSON && strings.Contains(strings.ToLower(r.Header("Content-Type")), "json") {
			r.JSON = true
		}
	}
	r.URL = u.String()
	return r, nil
}

// URLRequest is the request for add http's URL form.
func URLRequest(raw string) (Request, error) {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw // as curl does
	}
	u, err := neturl.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return Request{}, fmt.Errorf("%q: want an http or https URL, or a curl command after --", raw)
	}
	return Request{URL: u.String()}, nil
}

func readData(path string) ([]byte, error) {
	if path == "-" {
		return nil, fmt.Errorf("a body from stdin; put it in a file and use @file")
	}
	return os.ReadFile(path)
}

// urlencodeData is curl's --data-urlencode: content, =content,
// name=content, @file or name@file.
func urlencodeData(v string) (string, error) {
	if i := strings.IndexAny(v, "=@"); i >= 0 {
		name, rest := v[:i], v[i+1:]
		if v[i] == '@' {
			b, err := readData(rest)
			if err != nil {
				return "", err
			}
			rest = string(b)
		}
		if name == "" {
			return neturl.QueryEscape(rest), nil
		}
		return name + "=" + neturl.QueryEscape(rest), nil
	}
	return neturl.QueryEscape(v), nil
}
