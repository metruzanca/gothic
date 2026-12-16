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

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attrs{html.Class("app")},
		html.Button(html.Attrs{html.OnClick(Increment{})}, html.Text(m.Count)),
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
		`text(root, "0", m.Count);`,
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
}

func TestGenerateComponentWithoutInit(t *testing.T) {
	dir := t.TempDir()
	src := `package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type Model struct{}

type CounterProps struct{ Label string }
type CounterModel struct{ Count int }
type CounterClicked struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return html.Div(html.Attrs{}, Counter(CounterProps{Label: "clicks"}))
}

func (m CounterModel) Update(msg gothic.Msg) (CounterModel, gothic.Cmd) {
	switch msg.(type) {
	case CounterClicked:
		m.Count++
	}
	return m, nil
}

func (m CounterModel) View(props CounterProps) gothic.Component {
	return html.Button(html.Attrs{html.OnClick(CounterClicked{})}, html.Text(m.Count))
}

func Counter(props CounterProps) gothic.Component {
	return html.IslandProps(CounterModel{}, props)
}
`
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Generate(dir, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app_components_gothic.js")); err != nil {
		t.Errorf("generated components module: %v", err)
	}
}

func TestGeneratePlainGoViewsDotImport(t *testing.T) {
	dir := t.TempDir()
	src := `package app

import (
	"github.com/metruzanca/gothic"
	. "github.com/metruzanca/gothic/html"
)

type Message struct{ Text string }

type Model struct {
	Draft    string
	Messages []Message
}

type DraftChanged struct{ Text string }
type PostClicked struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case DraftChanged:
		m.Draft = msg.Text
	case PostClicked:
		if m.Draft == "" {
			return m, nil
		}
		m.Messages = append(m.Messages, Message{Text: m.Draft})
		m.Draft = ""
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return Div(
		Attrs{Class("app")},
		Input(Attrs{
			Value(m.Draft),
			OnInput(func(e gothic.Event) gothic.Msg {
				return DraftChanged{Text: e.TargetValue()}
			}),
			OnEnter(PostClicked{}),
		}),
		Button(Attrs{OnClick(PostClicked{})}, Static("Post")),
		Ul(nil, For(m.Messages, func(message Message, i int) gothic.Component {
			return Keyed(i, Li(nil, Text(message.Text)))
		})),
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
		`on(root, "0", "input"`,
		`on(root, "1", "keydown"`,
		`on(root, "2", "click"`,
		`case "DraftChanged":`,
		`case "PostClicked":`,
		`renderList0(m.Messages`,
		`text(e0, "0", message.Text)`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
}

func TestGenerateMultiPackageOrder(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module example.com/multi\n\ngo 1.26.0\n\nrequire github.com/metruzanca/gothic v0.0.0\n\nreplace github.com/metruzanca/gothic => " + repoRoot + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	root := `package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"example.com/multi/sub"
)

var _ = sub.RegisterProcedures

type Model struct{ Count int }

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return html.Div(html.Attrs{}, html.Text(m.Count))
}
`
	sub := `package sub

import (
	"context"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type Model struct{ Count int }

type Procedures interface {
	gothic.RPCService
	Increment(ctx context.Context) (int, error)
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return html.Div(html.Attrs{}, html.Text(m.Count))
}
`
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(root), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "app.go"), []byte(sub), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Generate(dir, &out); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"app_gothic.go", "sub/app_gothic.go"} {
		if _, err := os.Stat(filepath.Join(dir, path)); err != nil {
			t.Errorf("generated %s: %v", path, err)
		}
	}
}
