// Package route matches URL paths against segment patterns and builds paths
// from them.
//
// A pattern is a slash-separated path. A segment that starts with ":" captures
// one non-empty segment and may end with "?" to make it optional. A final
// segment that starts with "*" captures the rest of the path, slashes
// included. The matching and building rules are shared by the server and the
// generated client JavaScript.
//
// Params takes a decoded path such as r.URL.Path. Generated clients decode each
// location path segment before dispatching LocationChanged. Build returns a
// percent-encoded path.
//
//	params := route.Params("/todos/:id", r.URL.Path)
//	if params != nil {
//		id := params["id"]
//	}
//
//	href, err := route.Build("/todos/:id", "id", "42")
package route

import (
	"fmt"
	"net/url"
	"strings"
)

// Params matches decoded path against pattern and returns the captured
// segments. It returns nil when the paths do not match.
func Params(pattern, path string) map[string]string {
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")
	params := map[string]string{}
	pi := 0
	for i, part := range patternParts {
		if strings.HasPrefix(part, "*") {
			name := part[1:]
			if name == "" || i != len(patternParts)-1 {
				return nil
			}
			params[name] = strings.Join(pathParts[pi:], "/")
			pi = len(pathParts)
			continue
		}
		if strings.HasPrefix(part, ":") {
			name := part[1:]
			optional := strings.HasSuffix(name, "?")
			name = strings.TrimSuffix(name, "?")
			if name == "" {
				return nil
			}
			if optional && !allOptional(patternParts[i:]) {
				return nil
			}
			if pi >= len(pathParts) || pathParts[pi] == "" {
				if optional {
					continue
				}
				return nil
			}
			params[name] = pathParts[pi]
			pi++
			continue
		}
		if pi >= len(pathParts) || part != pathParts[pi] {
			return nil
		}
		pi++
	}
	for _, rest := range pathParts[pi:] {
		if rest != "" {
			return nil
		}
	}
	return params
}

// allOptional reports whether every segment is an optional capture.
func allOptional(parts []string) bool {
	for _, part := range parts {
		if !strings.HasPrefix(part, ":") || !strings.HasSuffix(part, "?") {
			return false
		}
	}
	return true
}

// Build fills pattern from name and value pairs. A value for an optional
// segment may be empty, which drops the segment. A wildcard value may contain
// slashes.
func Build(pattern string, pairs ...string) (string, error) {
	if len(pairs)%2 != 0 {
		return "", fmt.Errorf("route: Build needs name and value pairs")
	}
	values := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		values[pairs[i]] = pairs[i+1]
	}
	parts := strings.Split(pattern, "/")
	out := make([]string, 0, len(parts))
	used := map[string]bool{}
	for _, part := range parts {
		switch {
		case strings.HasPrefix(part, "*"):
			name := part[1:]
			value, ok := values[name]
			if !ok || value == "" {
				continue
			}
			used[name] = true
			out = append(out, escapePath(value))
		case strings.HasPrefix(part, ":"):
			name := strings.TrimSuffix(part[1:], "?")
			optional := strings.HasSuffix(part, "?")
			value, ok := values[name]
			if !ok {
				if optional {
					continue
				}
				return "", fmt.Errorf("route: missing %q", name)
			}
			used[name] = true
			if value == "" {
				if optional {
					continue
				}
				return "", fmt.Errorf("route: %q is empty", name)
			}
			out = append(out, url.PathEscape(value))
		default:
			out = append(out, part)
		}
	}
	for name := range values {
		if !used[name] {
			return "", fmt.Errorf("route: unknown parameter %q", name)
		}
	}
	return strings.Join(out, "/"), nil
}

// escapePath escapes each slash-separated segment of a wildcard value.
func escapePath(value string) string {
	parts := strings.Split(value, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
