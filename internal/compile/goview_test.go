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
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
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
		html.Attr{attr.Class("app")},
		html.Button(html.Attr{event.OnClick(Increment{})}, html.Text(m.Count)),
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

	"github.com/metruzanca/gothic/html/attr"

	"github.com/metruzanca/gothic/html/event"
)

type Model struct{}

type CounterProps struct{ Label string }
type CounterModel struct{ Count int }
type CounterClicked struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return html.Div(html.Attr{}, Counter(CounterProps{Label: "clicks"}))
}

func (m CounterModel) Update(msg gothic.Msg) (CounterModel, gothic.Cmd) {
	switch msg.(type) {
	case CounterClicked:
		m.Count++
	}
	return m, nil
}

func (m CounterModel) View(props CounterProps) gothic.Component {
	return html.Button(html.Attr{event.OnClick(CounterClicked{})}, html.Text(m.Count))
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
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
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
		Attr{attr.Class("app")},
		Input(Attr{
			attr.Value(m.Draft),
			event.OnInput(func(e gothic.Event) gothic.Msg {
				return DraftChanged{Text: e.TargetValue()}
			}),
			event.OnEnter(PostClicked{}),
		}),
		Button(Attr{event.OnClick(PostClicked{})}, Static("Post")),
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
	return html.Div(html.Attr{}, html.Text(m.Count))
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
	return html.Div(html.Attr{}, html.Text(m.Count))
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

func TestGenerateAttributeImportStyles(t *testing.T) {
	cases := []struct {
		name    string
		imports string
		attrs   string
	}{
		{
			name: "aliases",
			imports: `	h "github.com/metruzanca/gothic/html"
	a "github.com/metruzanca/gothic/html/attr"
	e "github.com/metruzanca/gothic/html/event"`,
			attrs: `h.Attr{a.Class("app"), e.OnClick(Increment{})}`,
		},
		{
			name: "dot attr and event",
			imports: `	"github.com/metruzanca/gothic/html"
	. "github.com/metruzanca/gothic/html/attr"
	. "github.com/metruzanca/gothic/html/event"`,
			attrs: `html.Attr{Class("app"), OnClick(Increment{})}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			element := "h"
			if tc.name == "dot attr and event" {
				element = "html"
			}
			src := `package app

import (
	"github.com/metruzanca/gothic"
` + tc.imports + `
)

type Model struct{ Count int }

type Increment struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return ` + element + `.Div(` + tc.attrs + `, ` + element + `.Text(m.Count))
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
			} {
				if !strings.Contains(string(js), want) {
					t.Errorf("generated JS missing %q\n\n%s", want, js)
				}
			}
		})
	}
}

func TestGenerateAttrSpreadThroughProps(t *testing.T) {
	dir := t.TempDir()
	src := `package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

type Model struct{ Label string }

type ChipProps struct {
	Attrs html.Attr
	Label string
}

func Chip(props ChipProps) gothic.Component {
	return html.Span(
		html.Attr{
			attr.Class("chip"),
			attr.Spread(props.Attrs),
		},
		html.Text(props.Label),
	)
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return Chip(ChipProps{
		Attrs: html.Attr{
			attr.Class("extra"),
			attr.Bind("data-label", m.Label),
		},
		Label: m.Label,
	})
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
		`attr(root, "0", m.Label);`,
		`text(root, "0", (m.Label));`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
}

func TestGenerateExternalStateReducer(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module example.com/extapp\n\ngo 1.26.0\n\nrequire github.com/metruzanca/gothic v0.0.0\n\nreplace github.com/metruzanca/gothic => " + repoRoot + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "widget"), 0o755); err != nil {
		t.Fatal(err)
	}
	widgetSrc := `package widget

import "github.com/metruzanca/gothic"

type ValueChanged struct {
	ID    string
	Value string
}

type State struct {
	ID    string
	Value string
}

func NewState(id string) State {
	return State{ID: id}
}

func (s State) Update(msg gothic.Msg) (State, gothic.Cmd) {
	switch msg := msg.(type) {
	case ValueChanged:
		if msg.ID == s.ID {
			s.Value = msg.Value
		}
	}
	return s, nil
}
`
	if err := os.WriteFile(filepath.Join(dir, "widget", "widget.go"), []byte(widgetSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	appSrc := `package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"example.com/extapp/widget"
)

type Model struct {
	Tabs widget.State
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	m.Tabs, _ = m.Tabs.Update(msg)
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(html.Attr{attr.Class("app")}, html.Span(nil, html.Text(m.Tabs.Value)))
}
`
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(appSrc), 0o644); err != nil {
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
		`function ext_widget_State_Update(s, msg) {`,
		`s = {...s};`,
		`case "ValueChanged":`,
		`const __gothicErr1 = ext_widget_State_Update(m.Tabs, msg);`,
		`m.Tabs = __gothicErr1[0];`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
}

func TestGenerateStateFirstPureComponent(t *testing.T) {
	dir := t.TempDir()
	src := `package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

type State struct {
	ID    string
	Value string
}

type ChipProps struct {
	gothic.Children
	Label string
}

func Chip(state State, props ChipProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attr{
			attr.Attr("data-id", state.ID),
			attr.Bind("data-value", state.Value),
		},
		html.Text(props.Label),
		html.Children(children...),
	)
}

type Model struct {
	Chip State
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return Chip(m.Chip, ChipProps{Label: "hi"}, html.Static("!"))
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
		`attr(root, "1", (m.Chip).Value);`,
		`text(root, "0", ("hi"));`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
}

func TestGenerateOptionalPropsAndRaw(t *testing.T) {
	dir := t.TempDir()
	src := `package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

type BadgeProps struct {
	Label string ` + "`gothic:\"optional\"`" + `
	Attrs html.Attr ` + "`gothic:\"optional\"`" + `
}

func Badge(props BadgeProps) gothic.Component {
	return html.Span(
		html.Attr{
			attr.Class("badge"),
			attr.Spread(props.Attrs),
		},
		html.Text(props.Label),
	)
}

type Model struct{ Show bool }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{},
		Badge(BadgeProps{}),
		html.If(m.Show, html.Raw("<svg><path d=\"M0 0\"/></svg>")),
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
		`text(root, "0", (""));`,
		`innerHTML = "`, `M0 0`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("generated JS missing %q\n\n%s", want, js)
		}
	}
}
