package imdb

import (
	"encoding/json"
	"fmt"
	"strings"
)

// extractJSONLD finds the first <script type="application/ld+json"> block whose
// @type field matches targetType and returns it as a parsed map.
func extractJSONLD(body []byte, targetType string) (map[string]any, error) {
	const open = `<script type="application/ld+json">`
	const close = `</script>`

	s := string(body)
	start := 0
	for {
		i := strings.Index(s[start:], open)
		if i < 0 {
			break
		}
		i += start + len(open)

		j := strings.Index(s[i:], close)
		if j < 0 {
			break
		}
		raw := s[i : i+j]
		start = i + j + len(close)

		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			continue
		}
		t, _ := m["@type"].(string)
		if t == targetType {
			return m, nil
		}
	}
	return nil, fmt.Errorf("JSON-LD type %q not found", targetType)
}

// extractNextData finds <script id="__NEXT_DATA__"> and returns parsed JSON.
func extractNextData(body []byte) (map[string]any, error) {
	const open = `id="__NEXT_DATA__"`
	const close = `</script>`

	s := string(body)
	i := strings.Index(s, open)
	if i < 0 {
		return nil, fmt.Errorf("__NEXT_DATA__ not found")
	}
	// find the '>' that ends the opening script tag
	j := strings.IndexByte(s[i:], '>')
	if j < 0 {
		return nil, fmt.Errorf("__NEXT_DATA__ tag not closed")
	}
	start := i + j + 1

	k := strings.Index(s[start:], close)
	if k < 0 {
		return nil, fmt.Errorf("__NEXT_DATA__ closing tag not found")
	}
	raw := s[start : start+k]

	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("__NEXT_DATA__ JSON: %w", err)
	}
	return m, nil
}

// extractID returns the bare IMDB title ID from either a bare id or a URL.
func extractID(raw string) string {
	// bare id: "tt0111161"
	if strings.HasPrefix(raw, "tt") {
		// strip any trailing slash or path
		raw = strings.TrimRight(raw, "/")
		if i := strings.IndexByte(raw, '/'); i >= 0 {
			raw = raw[:i]
		}
		return raw
	}
	// URL: "https://www.imdb.com/title/tt0111161/"
	const pfx = "/title/"
	if i := strings.Index(raw, pfx); i >= 0 {
		rest := raw[i+len(pfx):]
		if j := strings.IndexByte(rest, '/'); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	return raw
}

// strField returns a string field from a map or "".
func strField(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

// floatField returns a float64 field from a map or 0.
func floatField(m map[string]any, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

// anySlice returns a []any from a map or nil.
func anySlice(m map[string]any, key string) []any {
	v, _ := m[key].([]any)
	return v
}

// joinGenres returns the first n genres from an []any, joined with "/".
func joinGenres(genres []any, n int) string {
	var parts []string
	for _, g := range genres {
		s, ok := g.(string)
		if !ok {
			continue
		}
		parts = append(parts, s)
		if len(parts) >= n {
			break
		}
	}
	return strings.Join(parts, "/")
}

// namesFromSlice extracts {"name": "..."} entries from a []any.
func namesFromSlice(items []any, max int) []string {
	var out []string
	for _, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name != "" {
			out = append(out, name)
		}
		if max > 0 && len(out) >= max {
			break
		}
	}
	return out
}
