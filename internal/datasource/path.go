package datasource

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Get resolves a dot-path into a parsed JSON value. Supported syntax:
//
//	"a.b.c"        nested object keys
//	"a[0].b"       array index, optionally chained
//	"a.0.b"        array index expressed as a dotted segment
//	""             return v unchanged
//
// A segment that meets a string holding a JSON object or array reads
// into that JSON, so "result.content.0.text.items" reaches the rows an
// MCP tool returns as text.
// Missing keys / out-of-range indices return nil. Type-mismatches (e.g.
// indexing a non-array) also return nil — callers render nil as the empty
// string. The function never panics.
func Get(v any, path string) any {
	if path == "" {
		return v
	}
	cur := v
	for _, seg := range splitPath(path) {
		if cur == nil {
			return nil
		}
		if s, ok := cur.(string); ok {
			cur = decodedJSON(s)
		}
		switch c := cur.(type) {
		case map[string]any:
			cur = c[seg]
		case []any:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= len(c) {
				return nil
			}
			cur = c[i]
		default:
			return nil
		}
	}
	return cur
}

// FirstString tries each path in order against v and returns the first
// non-empty rendered string. Empty when every path resolves to "" /
// nil. Used by table column / inspector field bindings that accept a
// fallback chain — `kubectl`-style computed fields where the
// authoritative value lives under different keys depending on state.
func FirstString(v any, paths []string) string {
	for _, p := range paths {
		if s := String(v, p); s != "" {
			return s
		}
	}
	return ""
}

// String resolves a path and renders the result as a display string.
// Strings pass through, numbers / booleans format predictably, a list of
// scalars is joined with ", ", other nested values fall back to
// fmt.Sprint.
func String(v any, path string) string {
	return scalarString(Get(v, path))
}

func scalarString(r any) string {
	if r == nil {
		return ""
	}
	switch x := r.(type) {
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			switch e.(type) {
			case map[string]any, []any:
				return fmt.Sprint(r)
			}
			parts[i] = scalarString(e)
		}
		return strings.Join(parts, ", ")
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		// JSON numbers parse as float64; render integers without ".0".
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return fmt.Sprint(r)
}

// splitPath splits "a.b[0].c" into ["a", "b", "0", "c"]. Bracketed
// segments are recognised but they otherwise behave like dotted ones.
func splitPath(p string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch c {
		case '.':
			flush()
		case '[':
			flush()
		case ']':
			flush()
		default:
			b.WriteByte(c)
		}
	}
	flush()
	return out
}

// applyRoot slices v by the dot-path root, returning v unchanged when
// root is empty. Sources call this at the end of Fetch so the value
// they hand back is already "useful" — bindings (and merge composers)
// can consume it without a second slicing step. A root that ends on a
// string holding a JSON object or array gives that JSON.
func applyRoot(v any, root string) any {
	if root == "" {
		return v
	}
	out := Get(v, root)
	if s, ok := out.(string); ok {
		return decodedJSON(s)
	}
	return out
}

// decodedJSON is s parsed, when s holds a JSON object or array, and s
// unchanged otherwise.
func decodedJSON(s string) any {
	t := strings.TrimSpace(s)
	if t == "" || t[0] != '{' && t[0] != '[' {
		return s
	}
	var v any
	if err := json.Unmarshal([]byte(t), &v); err != nil {
		return s
	}
	return v
}

// Iter returns v as a slice when v is a JSON array, or wraps a single
// object in a 1-element slice. Used by list/table bindings that walk an
// iterable root.
func Iter(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case nil:
		return nil
	default:
		return []any{v}
	}
}
