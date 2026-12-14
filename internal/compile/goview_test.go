package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratePlainGoViews(t *testing.T) {
	dir := t.TempDir()
	src := `package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type Model struct{ Count int }

type Increment struct{}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
	}
	return m, nil
}

func (m Model) View() gothic.Component { return App(m) }

func App(model Model) gothic.Component {
	return html.Div(
		html.Attrs{html.Class("app")},
		html.Button(html.Attrs{html.OnClick(Increment{})}, html.Text(model.Count)),
	)
}
`
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Generate(dir, &out); err != nil {
		t.Fatal(err)
	}
	js, err := os.ReadFile(filepath.Join(dir, "app_gothic.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`on(root, "0", "click", (event) => dispatch({tag: "Increment"}));`,
		`text(root, "0", model.Count);`,
		`case "Increment":`,
		`m.Count++;`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
	goSrc, err := os.ReadFile(filepath.Join(dir, "app_gothic.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`//go:embed app_gothic.js`,
		`gothic.RegisterModule("/_gothic/modules/app_gothic.js"`,
		`gothic.RegisterAppModule("/_gothic/modules/app_gothic.js")`,
	} {
		if !strings.Contains(string(goSrc), want) {
			t.Errorf("generated Go missing %q\n\n%s", want, goSrc)
		}
	}
	if strings.Contains(string(goSrc), "func App(") {
		t.Errorf("generated Go should not define the hand-written App view\n\n%s", goSrc)
	}
}
