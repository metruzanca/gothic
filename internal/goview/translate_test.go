package goview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectMisplacedAttributes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "old html helper",
			body: `html.Div(html.Attr{html.Class("app")})`,
			want: "use an attr or event helper",
		},
		{
			name: "wrong attributes type",
			body: `html.Div(attr.Attrs{attr.Class("app")})`,
			want: "use an html.Attr literal",
		},
		{
			name: "attribute used as child",
			body: `html.Div(nil, attr.Class("app"))`,
			want: "put attributes and events inside html.Attr",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := `package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

type Model struct{}

func Page(m Model) gothic.Component {
	return ` + tc.body + `
}
`
			if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := LoadPackage(dir)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err, tc.want)
			}
		})
	}
}
