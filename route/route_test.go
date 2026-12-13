package route

import "testing"

func TestParams(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    map[string]string
		matched bool
	}{
		{"/", "/", map[string]string{}, true},
		{"/about", "/about", map[string]string{}, true},
		{"/about", "/contact", nil, false},
		{"/todos/:id", "/todos/42", map[string]string{"id": "42"}, true},
		{"/todos/:id", "/todos/", nil, false},
		{"/todos/:id", "/todos/1/2", nil, false},
		{"/users/:name/posts/:post", "/users/ada/posts/7", map[string]string{"name": "ada", "post": "7"}, true},
		{"/users/:name/posts/:post", "/users/ada/posts", nil, false},
		{"/todos/:id", "/todos", nil, false},
		{"/blog/:slug?", "/blog", map[string]string{}, true},
		{"/blog/:slug?", "/blog/hello", map[string]string{"slug": "hello"}, true},
		{"/blog/:slug?", "/blog/", map[string]string{}, true},
		{"/archive/:year?/:month?", "/archive", map[string]string{}, true},
		{"/archive/:year?/:month?", "/archive/2026", map[string]string{"year": "2026"}, true},
		{"/archive/:year?/:month?", "/archive/2026/12", map[string]string{"year": "2026", "month": "12"}, true},
		{"/files/*path", "/files/a/b.txt", map[string]string{"path": "a/b.txt"}, true},
		{"/files/*path", "/files/", map[string]string{"path": ""}, true},
		{"/files/*path", "/files/a/b/c", map[string]string{"path": "a/b/c"}, true},
		{"/files/*path/end", "/files/a/end", nil, false},
	}
	for _, c := range cases {
		got := Params(c.pattern, c.path)
		if c.matched != (got != nil) {
			t.Errorf("Params(%q, %q) matched = %v, want %v", c.pattern, c.path, got != nil, c.matched)
			continue
		}
		if len(got) != len(c.want) {
			t.Errorf("Params(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("Params(%q, %q)[%q] = %q, want %q", c.pattern, c.path, k, got[k], v)
			}
		}
	}
}

func TestBuild(t *testing.T) {
	cases := []struct {
		pattern string
		pairs   []string
		want    string
		fail    bool
	}{
		{"/", nil, "/", false},
		{"/todos/:id", []string{"id", "42"}, "/todos/42", false},
		{"/blog/:slug?", []string{"slug", "hello"}, "/blog/hello", false},
		{"/blog/:slug?", []string{"slug", ""}, "/blog", false},
		{"/archive/:year?/:month?", []string{"year", "2026"}, "/archive/2026", false},
		{"/files/*path", []string{"path", "a/b.txt"}, "/files/a/b.txt", false},
		{"/todos/:id", nil, "", true},
		{"/todos/:id", []string{"id", "42", "extra", "x"}, "", true},
		{"/todos/:id", []string{"id"}, "", true},
		{"/blog/:slug?", []string{"slug", "hello world"}, "/blog/hello%20world", false},
		{"/files/*path", []string{"path", "a b/c"}, "/files/a%20b/c", false},
		{"/todos/:id", []string{"id", ""}, "", true},
	}
	for _, c := range cases {
		got, err := Build(c.pattern, c.pairs...)
		if c.fail {
			if err == nil {
				t.Errorf("Build(%q, %v) = %q, want an error", c.pattern, c.pairs, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("Build(%q, %v): %v", c.pattern, c.pairs, err)
			continue
		}
		if got != c.want {
			t.Errorf("Build(%q, %v) = %q, want %q", c.pattern, c.pairs, got, c.want)
		}
	}
}
