package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseCurl(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "body.json")
	if err := os.WriteFile(file, []byte("{\"a\":\n1}"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		argv []string
		want Request
	}{
		{[]string{"curl", "-sSL", "https://x.test/a"}, Request{URL: "https://x.test/a"}},
		{[]string{"curl", "x.test/a"}, Request{URL: "http://x.test/a"}},
		{[]string{"curl", "-XPATCH", "-H", "A: b", "--header", "C:d", "https://x.test"},
			Request{Method: "PATCH", URL: "https://x.test", Headers: [][2]string{{"A", "b"}, {"C", "d"}}}},
		{[]string{"curl", "-d", "a=1", "--data-urlencode", "q=b c", "https://x.test"},
			Request{Method: "POST", URL: "https://x.test", Body: "a=1&q=b+c"}},
		{[]string{"curl", "-G", "-d", "a=1", "-d", "b=2", "https://x.test?z=0"},
			Request{Method: "GET", URL: "https://x.test?z=0&a=1&b=2"}},
		{[]string{"curl", "--json", "@" + file, "https://x.test"},
			Request{Method: "POST", URL: "https://x.test", Body: "{\"a\":\n1}", JSON: true,
				Headers: [][2]string{{"Content-Type", "application/json"}, {"Accept", "application/json"}}}},
		{[]string{"curl", "-d", "@" + file, "-H", "Content-Type: application/json", "https://x.test"},
			Request{Method: "POST", URL: "https://x.test", Body: "{\"a\":1}", JSON: true,
				Headers: [][2]string{{"Content-Type", "application/json"}}}},
		{[]string{"curl", "-u", "me:pw", "-b", "s=1", "--oauth2-bearer", "t", "-m", "5", "--url", "https://x.test"},
			Request{URL: "https://x.test", User: "me:pw", Timeout: 5e9,
				Headers: [][2]string{{"Cookie", "s=1"}, {"Authorization", "Bearer t"}}}},
	} {
		got, err := ParseCurl(tc.argv)
		if err != nil {
			t.Errorf("%q: %v", tc.argv, err)
			continue
		}
		got.Curl = nil
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q:\n got %+v\nwant %+v", tc.argv, got, tc.want)
		}
	}
}

func TestParseCurlRefuses(t *testing.T) {
	for argv, want := range map[string]string{
		"curl -k https://x.test":             "-k: an http source always checks certificates",
		"curl -F a=b https://x.test":         "-F: a multipart upload",
		"curl --wat https://x.test":          "--wat: add http doesn't translate this flag",
		"curl -sz https://x.test":            "-z: add http doesn't translate",
		"curl https://a.test https://b.test": "two URLs",
		"curl -s":                            "no URL",
		"curl -H":                            "-H: needs a value",
		"curl -o out.json https://x.test":    "drop -o",
		"curl ftp://x.test":                  "http and https",
		"wget https://x.test":                "takes a curl command",
		"curl -b cookies.txt https://x.test": "cookies from a file",
	} {
		_, err := ParseCurl(strings.Fields(argv))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want it to contain %q", argv, err, want)
		}
	}
}

func TestRedactCurl(t *testing.T) {
	got := ShellJoin(RedactCurl([]string{"curl", "-u", "a:b", "-H", "Authorization: Bearer x", "-H", "X-Api-Key: k", "-H", "Accept: y", "https://x.test/p?api_key=s&n=1"}))
	want := "curl -u '…' -H 'Authorization: …' -H 'X-Api-Key: …' -H 'Accept: y' 'https://x.test/p?api_key=…&n=1'"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
