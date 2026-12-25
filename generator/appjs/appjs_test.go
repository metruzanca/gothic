package appjs_test

import (
	"errors"
	"go/ast"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/metruzanca/gothic/generator"
	"github.com/metruzanca/gothic/generator/appjs"
	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/goview"
	"github.com/metruzanca/gothic/parser"
)

const appRuntimeImport = `import { createBindings, createLifetime, createLoop, createSubscriptions, decodePath, entries, errorMessage, len, px, readState, registerApp, reportRuntimeError, runCommand, rpc, routeParams, routeBuild, visitClick, virtualRowsWindow, virtualVariableWindow, virtualWindow, mergeDevState, readDevState, writeDevState }`

const appSrc = `package app

type Model struct{ Messages []string }

type PingClicked struct{}
type PongReceived struct{ Text string }
type PingFailed struct{ Message string }

type Procedures interface {
	gothic.RPCService
	Ping(ctx context.Context) (string, error)
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case PingClicked:
		m.Messages = append(m.Messages, "ping")
		return m, callPing
	case PongReceived:
		m.Messages = append(m.Messages, msg.Text)
	case PingFailed:
		m.Messages = append(m.Messages, msg.Message)
	}
	return m, nil
}

func callPing() Msg {
	pong, err := Ping()
	if err != nil {
		return PingFailed{Message: err.Error()}
	}
	return PongReceived{Text: pong}
}
`

const viewSrc = `package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("button", html.Attr{event.On("click", PingClicked{})}, html.Static("Ping")), html.Tag("ul", html.Attr{}, html.For(model.Messages, func(m, _ int) gothic.Component { return html.Tag("li", html.Attr{}, html.Text(m)) })))
}
`

func TestGenerateAppendSlices(t *testing.T) {
	app, err := goapp.ParseSource("append.go", []byte(`package app

type Model struct {
	Items []string
	More  []string
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	next := []string{}
	next = append(next, "a")
	label := "b"
	m.Items = append(m.Items[1:], m.Items[0])
	m.Items = append(m.Items, label)
	m.Items = append(m.Items, next...)
	m.Items = append(m.Items, m.More...)
	m.Items = append(m.Items)
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	view, err := loadGoView("append.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(len(model.Items)))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "append.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`let next = [];`,
		`(next = next || []).push("a");`,
		`const label = "b";`,
		`concat([m.Items[0]])`,
		`(m.Items = m.Items || []).push(label);`,
		`(m.Items = m.Items || []).push(...next);`,
		`(m.Items = m.Items || []).push(...m.More);`,
		`m.Items = ((m.Items) || []).slice();`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateSubmitPreventsDefault(t *testing.T) {
	app, err := goapp.ParseSource("submit.go", []byte(`package app

type Model struct{}

type Submitted struct{}

func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	view, err := loadGoView("submit.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Form(html.Attr{event.OnSubmit(Submitted{})}, html.Button(html.Attr{attr.Attr("type", "submit")}, html.Static("Send")))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "submit.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	want := `event.preventDefault(); dispatch({tag: "Submitted"});`
	if !strings.Contains(src, want) {
		t.Errorf("generated JS missing %q\n\n%s", want, src)
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	appPath := filepath.Join(dir, "app.go")
	if err := os.WriteFile(appPath, []byte(appSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	app, err := goapp.Parse(appPath)
	if err != nil {
		t.Fatal(err)
	}
	view, err := loadGoView("view.go", []byte(viewSrc))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "view.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		appRuntimeImport + ` from "/_gothic/runtime.js";`,
		`const Ping = (__scope) => rpc("Ping", [], __scope);`,
		`__bind.on("0", "click", (event) => dispatch({tag: "PingClicked"}));`,
		`const renderList0 = __bind.list("0", (m, __i0) => {`,
		`__bind.text("0", m);`,
		`}, (node, m, __i0) => {`,
		`__bind.text("0", m);`,
		`function render(model) {`,
		`renderList0(model.Messages);`,
		`function update(m, msg) {`,
		`onError(err, phase, msg) {`,
		`dispatch({tag: "RuntimeError", Phase: phase, Message: errorMessage(err)});`,
		`switch (msg.tag) {`,
		`case "PingClicked":`,
		`(m.Messages = m.Messages || []).push("ping");`,
		`return [m, callPing];`,
		`case "PongReceived":`,
		`(m.Messages = m.Messages || []).push(msg.Text);`,
		`case "PingFailed":`,
		`(m.Messages = m.Messages || []).push(msg.Message);`,
		`async function callPing(__scope) {`,
		`pong = await Ping(__scope);`,
		`if (err != null) {`,
		`return {tag: "PingFailed", Message: err.message};`,
		`return {tag: "PongReceived", Text: pong};`,
		`render(model);`,
		`run(init());`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

const commandClosureApp = `package app

type Model struct{ Text string; Todos []string }
type AddClicked struct{}
type Added struct{ Todos []string }
type AddFailed struct{ Message string }

type Procedures interface {
	gothic.RPCService
	AddTodo(ctx context.Context, text string) error
	ListTodos(ctx context.Context) ([]string, error)
}

func (m Model) Init() Cmd { return loadTodos }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case AddClicked:
		text := m.Text
		return m, func() Msg {
			err := AddTodo(text)
			if err != nil {
				return AddFailed{Message: err.Error()}
			}
			return loadTodos()
		}
	}
	return m, nil
}

func loadTodos() Msg {
	todos, err := ListTodos()
	if err != nil {
		return AddFailed{Message: err.Error()}
	}
	return Added{Todos: todos}
}
`

const commandClosureView = `package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Text))
}
`

func TestGenerateCommandClosure(t *testing.T) {
	view, err := loadGoView("view.go", []byte(commandClosureView))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(commandClosureApp))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "view.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`return [m, async (__scope) => {`,
		`let err = null;`,
		`err = await AddTodo(text, __scope);`,
		`return await loadTodos(__scope);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

const conditionalView = `package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(len(model.Items) > 0, html.Tag("ul", html.Attr{}, html.For(model.Items, func(item, _ int) gothic.Component { return html.Tag("li", html.Attr{}, html.Text(item)) })), html.Tag("p", html.Attr{}, html.Static("empty"))))
}
`

func TestGenerateConditionals(t *testing.T) {
	view, err := loadGoView("cond.go", []byte(conditionalView))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Items []string; Loading bool }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "cond.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`__bind.ifBlock("0",`,
		`len(model.Items) > 0`,
		`document.createComment("g:each:0:open")`,
		`document.createDocumentFragment()`,
		`return frag;`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateConditionalStatefulComponent(t *testing.T) {
	view := &parser.File{Templates: []*parser.Template{{
		Name:   "App",
		Params: "(model Model)",
		ParamList: []parser.Param{
			{Name: "model", Type: "Model"},
		},
		Children: []parser.Node{&parser.Element{
			Name: "div",
			Children: []parser.Node{&parser.If{
				Cond: &ast.Ident{Name: "model"},
				Then: []parser.Node{&parser.ComponentCall{Name: "Tabs"}},
			}},
		}},
	}}}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName: "view.go",
		Stateful: []*generator.Stateful{{
			Name:       "Tabs",
			ModuleURL:  "/_gothic/modules/tabs.js",
			MountFunc:  "mountTabs",
			CreateFunc: "createTabs",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`import { mountTabs, createTabs } from "./tabs.js";`,
		`__bind.ifBlock("0",`,
		`createTabs("c0")`,
		`frag.appendChild(e0);`,
		`querySelector('[data-gothic-component-id="c0"]')`,
		`mountTabs(gc1Node, dispatch)`,
		`__gothicInstances`,
		`updateProps()`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateLoopInsideConditionalBranch(t *testing.T) {
	view, err := loadGoView("branch.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(model.Show, html.For(model.Items, func(item, _ int) gothic.Component { return html.Tag("li", html.Attr{}, html.Text(item)) })))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Show bool; Items []string }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "branch.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`document.createComment("g:each:0:open")`,
		`document.createComment("g:each:0:close")`,
		`__bind.list("0"`,
		`model.Items`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentWithLoopsAndConditionals(t *testing.T) {
	view, err := loadGoView("disclosure.go", []byte(`package ui

func (model DisclosureModel) View(props DisclosureProps) gothic.Component {
	return html.Tag("div", html.Attr{attr.Class("ui-disclosure")}, html.Tag("button", html.Attr{event.On("click", DisclosureToggled{})}, html.Text(props.Title)), html.If(model.Expanded, html.Tag("ul", html.Attr{}, html.For(props.Details, func(detail, _ int) gothic.Component { return html.Tag("li", html.Attr{}, html.Text(detail)) }))))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("ui.go", []byte(`package ui

type DisclosureProps struct{ Title string; Details []string }
type DisclosureModel struct{ Expanded bool }
type DisclosureToggled struct{}

func (m DisclosureModel) Init() Cmd { return nil }
func (m DisclosureModel) Update(msg Msg) (DisclosureModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	componentApp := app.ComponentApp("DisclosureModel")
	if componentApp == nil {
		t.Fatal("component app not found")
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name:      "Disclosure",
		View:      view.Templates[0],
		App:       componentApp,
		ModelJSON: `{"Expanded":false}`,
		PropsType: "DisclosureProps",
		Props: []parser.Param{
			{Name: "Title", Type: "string"},
			{Name: "Details", Type: "[]string"},
		},
		MountFunc:  "mountDisclosure",
		CreateFunc: "createDisclosure",
	}}, appjs.Options{FileName: "disclosure.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`export function createDisclosure(id, props)`,
		`document.createComment("g:if:0:open")`,
		`document.createComment("g:each:0:open")`,
		`data-gothic-component-id`,
		`wrapper.setAttribute('data-gothic-component', "Disclosure");`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
	if strings.Contains(src, "cannot be created inside a list") {
		t.Errorf("CreateFunc should not throw\n\n%s", src)
	}
}

func TestGenerateTypeSwitchWithoutAssignment(t *testing.T) {
	view, err := loadGoView("switch.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.On))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ On bool }
type Toggle struct{}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg.(type) {
	case Toggle:
		m.On = !m.On
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "switch.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`switch (msg.tag) {`,
		`case "Toggle":`,
		`m.On = !m.On;`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateJSCalls(t *testing.T) {
	view, err := loadGoView("browser.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Stored))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Stored string }
type SaveClicked struct{ Text string }
type ClearClicked struct{}

func (m Model) Init() Cmd {
	browser.SetTitle("start")
	return nil
}

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case SaveClicked:
		browser.SetItem("title", msg.Text)
		m.Stored = browser.GetItem("title")
		browser.SetTitle(m.Stored)
		browser.Log("saved", msg.Text)
	case ClearClicked:
		browser.RemoveItem("title")
		browser.Alert("cleared")
		return m, copyTitle
	}
	return m, nil
}

func copyTitle() Msg {
	browser.Copy("title")
	return nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "browser.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`(document.title = String("start"));`,
		`localStorage.setItem("title", msg.Text);`,
		`m.Stored = (localStorage.getItem("title") ?? "");`,
		`(document.title = String(m.Stored));`,
		`console.log("saved", msg.Text);`,
		`localStorage.removeItem("title");`,
		`window.alert("cleared");`,
		`await navigator.clipboard.writeText("title");`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectJSCallsInViews(t *testing.T) {
	view, err := loadGoView("browser.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(browser.GetItem("title")))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "browser.go"})
	if err == nil || !strings.Contains(err.Error(), "only be used in Init, Update, or commands") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateLocationState(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("a", html.Attr{attr.Attr("href", "/about"), attr.Route()}, html.Static("About")), html.Tag("button", html.Attr{event.On("click", GoAbout{})}, html.Static("Go")))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}
type LocationChanged struct{ Path string; Query string; Hash string }
type GoAbout struct{}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg.(type) {
	case LocationChanged:
	case GoAbout:
		browser.Navigate("/about")
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "routes.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`__bind.on("0", "click", routeClick);`,
		`navigate("/about");`,
		`function routeClick(event) {`,
		`window.addEventListener("popstate"`,
		`dispatch(locationMessage());`,
		`history.pushState(null, "", path);`,
		`Path: decodePath(window.location.pathname)`,
		`Query: window.location.search`,
		`Hash: window.location.hash`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectRouteWithoutLocationMessage(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("a", html.Attr{attr.Attr("href", "/about"), attr.Route()}, html.Static("About")))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "routes.go"})
	if err == nil || !strings.Contains(err.Error(), "route links require a LocationChanged message") {
		t.Fatalf("error = %v", err)
	}
}

func TestRejectNavigateWithoutLocationMessage(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}
type Go struct{}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg.(type) {
	case Go:
		browser.Navigate("/about")
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "routes.go"})
	if err == nil || !strings.Contains(err.Error(), "browser.Navigate requires a LocationChanged message") {
		t.Fatalf("error = %v", err)
	}
}

func TestJSErrorHasSourceContext(t *testing.T) {
	view, err := loadGoView("browser.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("p", html.Attr{}, html.Text(browser.GetItem("name"))))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "browser.go"})
	if err == nil {
		t.Fatal("expected an error")
	}
	var pe *parser.Error
	if !errors.As(err, &pe) {
		t.Fatalf("error type = %T: %v", err, err)
	}
	if filepath.Base(pe.File) != "browser.go" || pe.Line != 4 {
		t.Fatalf("position = %s:%d:%d", pe.File, pe.Line, pe.Col)
	}
	if !strings.Contains(pe.Hint, "Update") {
		t.Fatalf("hint = %q", pe.Hint)
	}
}

func TestGenerateComponentPropsInUpdate(t *testing.T) {
	view, err := loadGoView("tabs.go", []byte(`package ui

func (model TabsModel) View(props TabsProps) gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Active))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("tabs.go", []byte(`package ui

type TabsProps struct{ Items []Tab }
type TabsModel struct{ Active int }
type Tab struct{ Label string }
type TabClicked struct{ Index int }

func (m TabsModel) Init() Cmd { return nil }

func (m TabsModel) Update(msg Msg, props TabsProps) (TabsModel, Cmd) {
	switch msg := msg.(type) {
	case TabClicked:
		m.Active = msg.Index
	case gothic.PropsChanged:
		if m.Active >= len(props.Items) {
			m.Active = len(props.Items) - 1
		}
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	component := app.ComponentApp("TabsModel")
	if component == nil {
		t.Fatal("component app not found")
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name:       "Tabs",
		View:       view.Templates[0],
		App:        component,
		ModelJSON:  `{"Active":0}`,
		PropsType:  "TabsProps",
		Props:      []parser.Param{{Name: "Items", Type: "[]Tab"}},
		MountFunc:  "mountTabs",
		CreateFunc: "createTabs",
	}}, appjs.Options{FileName: "tabs.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function update(m, msg, props) {`,
		`const result = update(model, msg, props);`,
		`case "PropsChanged":`,
		`if (!Object.is(props.Items, nextProps.Items))`,
		`dispatch({tag: "PropsChanged"});`,
		`updateProps(nextProps)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentProcedureCall(t *testing.T) {
	view, err := loadGoView("widget.go", []byte(`package app

func (model WidgetModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Text))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("widget.go", []byte(`package app

type WidgetModel struct{ Text string }
type LoadClicked struct{}
type WidgetLoaded struct{ Text string }

type Procedures interface {
	gothic.RPCService
	Ping(ctx context.Context) (string, error)
}

func (m WidgetModel) Init() Cmd { return nil }

func (m WidgetModel) Update(msg Msg) (WidgetModel, Cmd) {
	switch msg := msg.(type) {
	case LoadClicked:
		return m, func() Msg {
			text, err := Ping()
			if err != nil {
				return WidgetLoaded{Text: err.Error()}
			}
			return WidgetLoaded{Text: text}
		}
	case WidgetLoaded:
		m.Text = msg.Text
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Widget", View: view.Templates[0], App: app.ComponentApp("WidgetModel"),
		ModelJSON: `{"Text":""}`, ModelType: "WidgetModel",
		MountFunc: "mountWidget", CreateFunc: "createWidget",
	}}, appjs.Options{FileName: "widget.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const Ping = (__scope) => rpc("Ping", [], __scope);`,
		`text = await Ping(__scope);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectComponentUpdatePropMismatch(t *testing.T) {
	view, err := loadGoView("tabs.go", []byte(`package ui

func (model TabsModel) View(props TabsProps) gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("tabs.go", []byte(`package ui

type TabsProps struct{ Items []Tab }
type TabsModel struct{}
type Tab struct{}

func (m TabsModel) Init() Cmd { return nil }
func (m TabsModel) Update(msg Msg, props string) (TabsModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	component := app.ComponentApp("TabsModel")
	_, err = appjs.GenerateComponents([]*generator.Stateful{{
		Name:       "Tabs",
		View:       view.Templates[0],
		App:        component,
		ModelJSON:  `{}`,
		PropsType:  "TabsProps",
		Props:      []parser.Param{{Name: "Items", Type: "[]Tab"}},
		MountFunc:  "mountTabs",
		CreateFunc: "createTabs",
	}}, appjs.Options{FileName: "tabs.go"})
	if err == nil || !strings.Contains(err.Error(), "Update prop props has type string, want TabsProps") {
		t.Fatalf("error = %v", err)
	}
	if !strings.Contains(err.Error(), "tabs.go:") {
		t.Fatalf("error lacks a source position: %v", err)
	}
}

func componentInitFixture(initSource string) (*parser.Template, *goapp.App) {
	view, _ := loadGoView("counter.go", []byte(`package ui

func (model CounterModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Count))
}
`))
	app, _ := goapp.ParseComponents("counter.go", []byte(`package ui

type CounterModel struct{ Count int }

`+initSource+`

func (m CounterModel) Update(msg Msg) (CounterModel, Cmd) { return m, nil }
`))
	return view.Templates[0], app
}

func TestGenerateComponentInit(t *testing.T) {
	tpl, app := componentInitFixture(`func (m CounterModel) Init() Cmd {
	browser.SetTitle("ready")
	return nil
}`)
	component := app.ComponentApp("CounterModel")
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: tpl, App: component, ModelJSON: `{"Count":0}`,
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function init() {`,
		`(document.title = String("ready"));`,
		`run(init());`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentInitCommand(t *testing.T) {
	tpl, app := componentInitFixture(`func (m CounterModel) Init() Cmd {
	return doThing
}

func doThing() Msg {
	browser.SetTitle("done")
	return nil
}`)
	component := app.ComponentApp("CounterModel")
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: tpl, App: component, ModelJSON: `{"Count":0}`,
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`async function doThing(__scope) {`,
		`(document.title = String("done"));`,
		`run(init());`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentLoadCall(t *testing.T) {
	view, err := loadGoView("counter.go", []byte(`package app

func (model CounterModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Count))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("counter.go", []byte(`package app

import (
	"context"
	"net/http"
)

type CounterModel struct{ Count int }

func (m CounterModel) Init() Cmd { return nil }
func (m CounterModel) Update(msg Msg) (CounterModel, Cmd) { return m, nil }
func (m CounterModel) Load(ctx context.Context, r *http.Request) (CounterModel, error) {
	return CounterModel{Count: 5}, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: view.Templates[0], App: app.ComponentApp("CounterModel"),
		ModelJSON: `{"Count":0}`, ModelType: "CounterModel",
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`async function load() {`,
		`const loaded = await rpc("__gothic_load_Counter", [], lifetime);`,
		`catch (err) {`,
		`dispatch({tag: "LoadFailed", Message: errorMessage(err)});`,
		`load().then(() => { if (lifetime.alive) run(init()); });`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectUndeclaredComponentProcedureCall(t *testing.T) {
	tpl, app := componentInitFixture(`func (m CounterModel) Init() Cmd {
	return load
}

func load() Msg {
	Ping()
	return nil
}`)
	component := app.ComponentApp("CounterModel")
	_, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: tpl, App: component, ModelJSON: `{"Count":0}`,
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go", ProcedureNames: map[string]bool{"Ping": true}})
	if err == nil || !strings.Contains(err.Error(), "Ping is not a declared procedure") {
		t.Fatalf("error = %v", err)
	}
	if !strings.Contains(err.Error(), "Procedures interface") {
		t.Fatalf("error lacks a hint: %v", err)
	}
}

func TestRejectComponentInitProps(t *testing.T) {
	tpl, app := componentInitFixture(`func (m CounterModel) Init(label string) Cmd {
	return nil
}`)
	component := app.ComponentApp("CounterModel")
	_, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: tpl, App: component, ModelJSON: `{"Count":0}`,
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go"})
	if err == nil || !strings.Contains(err.Error(), "Init takes no parameters") {
		t.Fatalf("error = %v", err)
	}
}

func TestComponentDestroyLifecycle(t *testing.T) {
	tpl, app := componentInitFixture(`func (m CounterModel) Init() Cmd { return nil }`)
	component := app.ComponentApp("CounterModel")
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Counter", View: tpl, App: component, ModelJSON: `{"Count":0}`,
		MountFunc: "mountCounter", CreateFunc: "createCounter",
	}}, appjs.Options{FileName: "counter.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const lifetime = createLifetime();`,
		`if (!lifetime.alive) return;`,
		`destroy() { if (!lifetime.alive) return; lifetime.dispose(); loop.dispose(); }`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateOptionalComponentProps(t *testing.T) {
	appView, err := loadGoView("box.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Box())
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	box := &generator.Stateful{
		Name: "Box", PropsType: "BoxProps",
		Props:     []parser.Param{{Name: "Hint", Type: "*string"}},
		MountFunc: "mountBox", CreateFunc: "createBox",
		ModuleURL: "/_gothic/modules/box.js",
	}
	out, err := appjs.Generate(appView, app, appjs.Options{FileName: "box.go", Stateful: []*generator.Stateful{box}})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if !strings.Contains(src, `{Hint: null}`) {
		t.Errorf("optional prop should default to null\n\n%s", src)
	}
}

func TestGenerateProvidedOptionalComponentProp(t *testing.T) {
	appView, err := loadGoView("box.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Box(BoxProps{hint: model.Hint}))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Hint *string }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	box := &generator.Stateful{
		Name: "Box", PropsType: "BoxProps",
		Props:     []parser.Param{{Name: "Hint", Type: "*string"}},
		MountFunc: "mountBox", CreateFunc: "createBox",
		ModuleURL: "/_gothic/modules/box.js",
	}
	out, err := appjs.Generate(appView, app, appjs.Options{FileName: "box.go", Stateful: []*generator.Stateful{box}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `{Hint: model.Hint}`) {
		t.Errorf("provided optional prop missing\n\n%s", out)
	}
}

func TestGeneratePointerDeref(t *testing.T) {
	view, err := loadGoView("box.go", []byte(`package ui

func (model BoxModel) View(props BoxProps) gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(props.Hint != nil, html.Tag("p", html.Attr{}, html.Text(*props.Hint))))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("box.go", []byte(`package ui

type BoxProps struct{ Hint *string }
type BoxModel struct{}
type Clicked struct{}

func (m BoxModel) Init() Cmd { return nil }
func (m BoxModel) Update(msg Msg) (BoxModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	component := app.ComponentApp("BoxModel")
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Box", View: view.Templates[0], App: component, ModelJSON: `{}`,
		PropsType: "BoxProps", Props: []parser.Param{{Name: "Hint", Type: "*string"}},
		MountFunc: "mountBox", CreateFunc: "createBox",
	}}, appjs.Options{FileName: "box.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`props.Hint != null`,
		`String(props.Hint)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectAddressOfProp(t *testing.T) {
	appView, err := loadGoView("box.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Box(BoxProps{hint: &model.Text}))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Text string }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	box := &generator.Stateful{
		Name: "Box", PropsType: "BoxProps",
		Props:     []parser.Param{{Name: "Hint", Type: "*string"}},
		MountFunc: "mountBox", CreateFunc: "createBox",
		ModuleURL: "/_gothic/modules/box.js",
	}
	_, err = appjs.Generate(appView, app, appjs.Options{FileName: "box.go", Stateful: []*generator.Stateful{box}})
	if err == nil || !strings.Contains(err.Error(), "address-of expressions") {
		t.Fatalf("error = %v", err)
	}
}

func TestGeneratePurePropsObject(t *testing.T) {
	view, err := loadGoView("props.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text((CardProps{Title: "x"}).Title))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "props.go",
		PropsTypes: map[string]bool{"CardProps": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if !strings.Contains(src, `({Title: "x"}).Title`) {
		t.Errorf("props struct literal should be a plain object\n\n%s", src)
	}
	if strings.Contains(src, `tag: "CardProps"`) {
		t.Errorf("props struct literal should not be tagged as a message\n\n%s", src)
	}
}

func TestGenerateComponentSeedsFromProps(t *testing.T) {
	view, err := loadGoView("tabs.go", []byte(`package ui

func (model TabsModel) View(props TabsProps) gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Active))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("tabs.go", []byte(`package ui

type TabsProps struct{ Active *int }
type TabsModel struct{ Active int }

func (m TabsModel) Init() Cmd { return nil }
func (m TabsModel) Update(msg Msg, props TabsProps) (TabsModel, Cmd) {
	switch msg := msg.(type) {
	case gothic.PropsChanged:
		if msg.Initial && props.Active != nil {
			m.Active = *props.Active
		}
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	component := app.ComponentApp("TabsModel")
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Tabs", View: view.Templates[0], App: component, ModelJSON: `{"Active":0}`, ModelType: "TabsModel",
		PropsType: "TabsProps", Props: []parser.Param{{Name: "Active", Type: "*int"}},
		MountFunc: "mountTabs", CreateFunc: "createTabs",
	}}, appjs.Options{FileName: "tabs.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const saved = readComponentState(root);`,
		`if (!saved) model = update(model, {tag: "PropsChanged", Initial: true}, props)[0];`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
	if strings.Contains(src, "newTabs") {
		t.Errorf("generated JS should not emit a constructor\n\n%s", src)
	}
}

func TestGenerateCollectionExpressions(t *testing.T) {
	view, err := loadGoView("coll.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Items[0]))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Items  []string
	Counts map[string]int
	Index  int
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Items[0] = m.Items[1]
	m.Items = m.Items[:2]
	m.Items = m.Items[1:]
	m.Counts = map[string]int{"a": 1, "b": 2}
	m.Counts["c"] = len(m.Items)
	delete(m.Counts, "a")
	m.Index += 1
	m.Index *= 2
	m.Index++
	m.Index--
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "coll.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`m.Items[0] = m.Items[1];`,
		`m.Items = ((m.Items) ?? []).slice(0, 2);`,
		`m.Items = ((m.Items) ?? []).slice(1);`,
		`m.Counts = {["a"]: 1, ["b"]: 2};`,
		`m.Counts["c"] = len(m.Items);`,
		`delete (m.Counts)["a"];`,
		`m.Index += 1;`,
		`m.Index *= 2;`,
		`m.Index++;`,
		`m.Index--;`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectThreeIndexSlice(t *testing.T) {
	view, err := loadGoView("coll.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Items []string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Items = m.Items[0:1:2]
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "coll.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "three-index slices are not supported") {
		t.Fatalf("error = %v", err)
	}
}

func TestRejectUnsupportedCompoundAssign(t *testing.T) {
	view, err := loadGoView("coll.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Flags int }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Flags &^= 1
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "coll.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported assignment operator") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateRangeLoop(t *testing.T) {
	view, err := loadGoView("range.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Items  []string
	Counts map[string]int
	Total  int
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	for i, item := range m.Items {
		if item == "" {
			continue
		}
		m.Items[i] = item
		if i > 10 {
			break
		}
	}
	for _, count := range m.Counts {
		m.Total += count
	}
	for key := range m.Counts {
		_ = key
	}
	for range m.Items {
		m.Total++
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "range.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`for (const [i, item] of entries(m.Items)) {`,
		`continue;`,
		`break;`,
		`for (const [_, count] of entries(m.Counts)) {`,
		`for (const [key] of entries(m.Counts)) {`,
		`for (const __gothicItem of entries(m.Items)) {`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateSwitch(t *testing.T) {
	view, err := loadGoView("switch.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Filter string
	Count  int
	Label  string
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch f := m.Filter; f {
	case "all", "active":
		m.Count++
	case "completed":
		m.Count--
	default:
		m.Label = "none"
	}
	switch {
	case m.Count > 0:
		m.Label = "positive"
	case m.Count < 0:
		m.Label = "negative"
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "switch.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const f = m.Filter;`,
		`switch (f) {`,
		`case "all":`,
		`case "active":`,
		`case "completed":`,
		`default:`,
		`switch (true) {`,
		`case m.Count > 0:`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectSwitchFallthrough(t *testing.T) {
	view, err := loadGoView("switch.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Step int }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch m.Step {
	case 1:
		m.Step++
		fallthrough
	case 2:
		m.Step = 0
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "switch.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "fallthrough is not supported") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateRouteParams(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Page string
	ID   string
}

type LocationChanged struct{ Path string; Query string; Hash string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case LocationChanged:
		params := route.Params("/todos/:id", msg.Path)
		if params != nil {
			m.ID = params["id"]
		}
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "routes.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const params = routeParams("/todos/:id", msg.Path);`,
		`if (params != null) {`,
		`m.ID = params["id"];`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateRouteBuild(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Path string }
type Built struct{ Path string }
type BuildFailed struct{}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	return m, func() Msg {
		path, err := route.Build("/todos/:id", "id", "42")
		if err != nil {
			return BuildFailed{}
		}
		return Built{Path: path}
	}
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "routes.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `routeBuild("/todos/:id", "id", "42")`) {
		t.Errorf("generated JS missing the route build call\n\n%s", out)
	}
}

func TestRejectMalformedRouteBuild(t *testing.T) {
	view, err := loadGoView("routes.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Path string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Path = route.Build("/todos/:id", msg.Path)
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "routes.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "name/value pairs") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateIfInit(t *testing.T) {
	view, err := loadGoView("ifinit.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Path string; ID string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	if params := route.Params("/todos/:id", m.Path); params != nil {
		m.ID = params["id"]
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "ifinit.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const params = routeParams("/todos/:id", m.Path);`,
		`if (params != null) {`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func nestedComponentFixtures(t *testing.T) (*parser.Template, *parser.Template, *goapp.App) {
	t.Helper()
	childView, err := loadGoView("child.go", []byte(`package app

func (model ChildModel) View(props ChildProps) gothic.Component {
	return html.Tag("span", html.Attr{}, html.Text(props.Label))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	parentView, err := loadGoView("parent.go", []byte(`package app

func (model ParentModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Child(ChildProps{label: "hi"}))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("components.go", []byte(`package app

type ChildProps struct{ Label string }
type ChildModel struct{ Count int }
type ParentModel struct {
	Show   bool
	Labels []string
}

func (m ChildModel) Init() Cmd { return nil }
func (m ChildModel) Update(msg Msg, props ChildProps) (ChildModel, Cmd) { return m, nil }

func (m ParentModel) Init() Cmd { return nil }
func (m ParentModel) Update(msg Msg) (ParentModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	return childView.Templates[0], parentView.Templates[0], app
}

func TestGenerateNestedStatefulComponent(t *testing.T) {
	child, parent, app := nestedComponentFixtures(t)
	childComp := &generator.Stateful{
		Name: "Child", View: child, App: app.ComponentApp("ChildModel"), ModelJSON: `{"Count":0}`, ModelType: "ChildModel",
		PropsType: "ChildProps", Props: []parser.Param{{Name: "Label", Type: "string"}},
		MountFunc: "mountChild", CreateFunc: "createChild",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parent, App: app.ComponentApp("ParentModel"), ModelJSON: `{"Show":false}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{childComp, parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{childComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const c0Node = root.querySelector('[data-gothic-component-id="c0"]');`,
		`const c0 = mountChild(c0Node, {Label: "hi"}, emit);`,
		`if (c0Node) c0Node.__gothicInstances = { "c0": c0 };`,
		`c0.updateProps({Label: "hi"});`,
		`createChild("c0", {Label: "hi"});`,
		`export function mountChild(root, props, __gothicParentDispatch) {`,
		`export function createChild(id, props) {`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateStatefulChildren(t *testing.T) {
	panelView, err := loadGoView("panel.go", []byte(`package app

func (model PanelModel) View(props PanelProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.Children())
}
`))
	if err != nil {
		t.Fatal(err)
	}
	parentView, err := loadGoView("parent.go", []byte(`package app

func (model ParentModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Panel(PanelProps{title: "x"}, html.Tag("span", html.Attr{}, html.Text(model.Label))))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("components.go", []byte(`package app

type PanelProps struct {
	Children gothic.Children
	Title    string
}
type PanelModel struct{}
type ParentModel struct{ Label string }

func (m PanelModel) Init() Cmd { return nil }
func (m PanelModel) Update(msg Msg, props PanelProps) (PanelModel, Cmd) { return m, nil }

func (m ParentModel) Init() Cmd { return nil }
func (m ParentModel) Update(msg Msg) (ParentModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	panelTemplate := panelView.Templates[0]
	if !parser.MarkChildContent(panelTemplate) {
		t.Fatal("expected child content marker")
	}
	panelComp := &generator.Stateful{
		Name: "Panel", View: panelTemplate, App: app.ComponentApp("PanelModel"), ModelJSON: `{}`, ModelType: "PanelModel",
		PropsType: "PanelProps", Props: []parser.Param{{Name: "Title", Type: "string"}},
		AcceptsChildren: true, RendersChildren: true,
		MountFunc: "mountPanel", CreateFunc: "createPanel",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parentView.Templates[0], App: app.ComponentApp("ParentModel"), ModelJSON: `{"Label":""}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{panelComp, parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{panelComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`export function mountPanel(root, props, __gothicParentDispatch, children) {`,
		`export function createPanel(id, props, children) {`,
		`const childrenRegion = root.querySelector('[data-gothic-children]'); if (childrenRegion && children) children.bind(childrenRegion);`,
		`const children0 = {`,
		`mountPanel(c0Node, {Title: "x"}, emit, children0);`,
		`c0.updateProps({Title: "x"}, children0);`,
		`createPanel("c0", {Title: "x"}, children0);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateStatefulChildrenInBranchAndList(t *testing.T) {
	panelView, err := loadGoView("panel.go", []byte(`package app

func (model PanelModel) View(props PanelProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.Children())
}
`))
	if err != nil {
		t.Fatal(err)
	}
	parentView, err := loadGoView("parent.go", []byte(`package app

func (model ParentModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(model.Show, Panel(PanelProps{title: "branch"}, html.Tag("span", html.Attr{}, html.Text(model.Label)))), html.For(model.Items, func(item, i int) gothic.Component {
		return html.Keyed(i, Panel(PanelProps{title: item}, html.Tag("span", html.Attr{}, html.Text(item))))
	}))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("components.go", []byte(`package app

type PanelProps struct {
	Children gothic.Children
	Title    string
}
type PanelModel struct{}
type ParentModel struct {
	Show   bool
	Label  string
	Items  []string
}

func (m PanelModel) Init() Cmd { return nil }
func (m PanelModel) Update(msg Msg, props PanelProps) (PanelModel, Cmd) { return m, nil }

func (m ParentModel) Init() Cmd { return nil }
func (m ParentModel) Update(msg Msg) (ParentModel, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	panel := panelView.Templates[0]
	if !parser.MarkChildContent(panel) {
		t.Fatal("expected child content marker")
	}
	panel.AcceptsChildren = true
	panel.RendersChildren = true
	panelComp := &generator.Stateful{
		Name: "Panel", View: panel, App: app.ComponentApp("PanelModel"), ModelJSON: `{}`, ModelType: "PanelModel",
		PropsType: "PanelProps", Props: []parser.Param{{Name: "Title", Type: "string"}},
		AcceptsChildren: true, RendersChildren: true,
		MountFunc: "mountPanel", CreateFunc: "createPanel",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parentView.Templates[0], App: app.ComponentApp("ParentModel"), ModelJSON: `{"Show":false,"Label":"","Items":[]}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{panelComp, parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{panelComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`createPanel("c0", {Title: "branch"}, children0)`,
		`mountPanel(`,
		`{Title: "branch"}, emit, children0`,
		`createPanel("c0", {Title: item}, children1)`,
		`mountPanel(node, {Title: item}, emit, children1)`,
		`inst.updateProps({Title: item}, children1)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateNestedExternalComponentImport(t *testing.T) {
	child, parent, app := nestedComponentFixtures(t)
	childComp := &generator.Stateful{
		Name: "Child", View: child, App: app.ComponentApp("ChildModel"), ModelJSON: `{"Count":0}`, ModelType: "ChildModel",
		PropsType: "ChildProps", Props: []parser.Param{{Name: "Label", Type: "string"}},
		MountFunc: "mountCounter", CreateFunc: "createCounter",
		External: true, ModuleURL: "/_gothic/modules/ui.js",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parent, App: app.ComponentApp("ParentModel"), ModelJSON: `{"Show":false}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent", ModuleURL: "/_gothic/modules/app.js",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{childComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`import { createCounter, mountCounter } from "./ui.js";`,
		`const c0 = mountCounter(c0Node, {Label: "hi"}, emit);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateNestedComponentInComponentConditional(t *testing.T) {
	child, _, app := nestedComponentFixtures(t)
	parentView, err := loadGoView("parent.go", []byte(`package app

func (model ParentModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(model.Show, Child(ChildProps{label: "hi"})))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	childComp := &generator.Stateful{
		Name: "Child", View: child, App: app.ComponentApp("ChildModel"), ModelJSON: `{"Count":0}`, ModelType: "ChildModel",
		PropsType: "ChildProps", Props: []parser.Param{{Name: "Label", Type: "string"}},
		MountFunc: "mountChild", CreateFunc: "createChild",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parentView.Templates[0], App: app.ComponentApp("ParentModel"), ModelJSON: `{"Show":false}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{childComp, parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{childComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`__bind.ifBlock("0",`,
		`createChild("c0", {Label: "hi"})`,
		`mountChild(`,
		`, emit);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateNestedComponentInComponentList(t *testing.T) {
	child, _, app := nestedComponentFixtures(t)
	parentView, err := loadGoView("parent.go", []byte(`package app

func (model ParentModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.For(model.Labels, func(label, _ int) gothic.Component { return Child(ChildProps{label: label}) }))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	childComp := &generator.Stateful{
		Name: "Child", View: child, App: app.ComponentApp("ChildModel"), ModelJSON: `{"Count":0}`, ModelType: "ChildModel",
		PropsType: "ChildProps", Props: []parser.Param{{Name: "Label", Type: "string"}},
		MountFunc: "mountChild", CreateFunc: "createChild",
	}
	parentComp := &generator.Stateful{
		Name: "Parent", View: parentView.Templates[0], App: app.ComponentApp("ParentModel"), ModelJSON: `{"Show":false}`, ModelType: "ParentModel",
		MountFunc: "mountParent", CreateFunc: "createParent",
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{childComp, parentComp}, appjs.Options{
		FileName:    "components.go",
		AllStateful: []*generator.Stateful{childComp, parentComp},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`__bind.list("0",`,
		`createChild("c0", {Label: label})`,
		`mountChild(node, {Label: label}, emit);`,
		`inst.updateProps({Label: label})`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateDomPx(t *testing.T) {
	view, err := loadGoView("px.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{attr.Class("spacer"), attr.Bind("style", "height:"+dom.Px(model.Top))})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Top int }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "px.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`"height:" + px(model.Top)`,
		appRuntimeImport,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectUnknownDomFunction(t *testing.T) {
	view, err := loadGoView("px.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Top int }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Top = dom.Rem(3)
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "px.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "unknown dom function Rem") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateVirtualWindow(t *testing.T) {
	view, err := loadGoView("virtual.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Top int }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	win := virtual.WindowFor(m.Top, 36, 432, 5000)
	m.Top = win.Top
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "virtual.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const win = virtualWindow(m.Top, 36, 432, 5000);`,
		`m.Top = win.Top;`,
		`virtualWindow, mergeDevState, readDevState, writeDevState } from "/_gothic/runtime.js"`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectUnknownVirtualFunction(t *testing.T) {
	view, err := loadGoView("virtual.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Top int }

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Top = virtual.Page(1)
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{
		FileName:   "virtual.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err == nil || !strings.Contains(err.Error(), "unknown virtual function Page") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateBatchAndSequence(t *testing.T) {
	view, err := loadGoView("batch.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Log))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Log string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	return m, gothic.Batch(
		gothic.Sequence(func() Msg { return nil }),
		func() Msg { return nil },
	)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "batch.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`{ __gothicSequence: [async (__scope) => {`,
		`{ __gothicBatch: [{ __gothicSequence: [async (__scope) => {`,
		`runCommand(cmd, lifetime, dispatch)`,
		`const loop = createLoop({`,
		`render() {`,
		`loop.send(msg);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentBatchAndSequence(t *testing.T) {
	view, err := loadGoView("box.go", []byte(`package ui

func (model BoxModel) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("box.go", []byte(`package ui

type BoxModel struct{ Log string }

func (m BoxModel) Init() Cmd { return nil }

func (m BoxModel) Update(msg Msg) (BoxModel, Cmd) {
	return m, gothic.Batch(
		func() Msg { return nil },
		func() Msg { return nil },
	)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Box", View: view.Templates[0], App: app.ComponentApp("BoxModel"), ModelJSON: `{"Log":""}`, ModelType: "BoxModel",
		MountFunc: "mountBox", CreateFunc: "createBox",
	}}, appjs.Options{FileName: "box.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`runCommand(cmd, lifetime, dispatch)`,
		`const loop = createLoop({`,
		`if (!lifetime.alive) return null;`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated component JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateVariableWindow(t *testing.T) {
	view, err := loadGoView("virtual.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Top     int
	Heights map[int]int
}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	win := virtual.VariableWindow(m.Heights, 40, m.Top, 432, 5000)
	m.Top = win.Top
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "virtual.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const win = virtualVariableWindow(m.Heights, 40, m.Top, 432, 5000);`,
		`virtualVariableWindow, virtualWindow, mergeDevState, readDevState, writeDevState } from "/_gothic/runtime.js"`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateVirtualRowsWindow(t *testing.T) {
	view, err := loadGoView("virtual.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Top     int
	Heights map[int]int
}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	win := virtual.WindowForRows(m.Heights, 0, 40, m.Top, 432, 5000)
	m.Top = win.Top
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "virtual.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const win = virtualRowsWindow(m.Heights, 0, 40, m.Top, 432, 5000);`,
		`virtualRowsWindow, virtualVariableWindow, virtualWindow, mergeDevState, readDevState, writeDevState } from "/_gothic/runtime.js"`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateClientHeight(t *testing.T) {
	view, err := loadGoView("height.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Height int }

func (m Model) Init() Cmd {
	m.Height = browser.ClientHeight("#rows")
	return nil
}
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "height.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if !strings.Contains(src, `m.Height = (document.querySelector("#rows")?.clientHeight ?? 0);`) {
		t.Errorf("generated JS missing ClientHeight lowering\n\n%s", src)
	}
}

func TestGenerateTypeSwitchOnField(t *testing.T) {
	view, err := loadGoView("box.go", []byte(`package ui

func (model BoxModel) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("box.go", []byte(`package ui

type BoxModel struct{ Label string }

func (m BoxModel) Init() Cmd { return nil }
func (m BoxModel) Update(msg Msg) (BoxModel, Cmd) {
	inner := msg
	switch child := inner.(type) {
	case Picked:
		m.Label = child.Label
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Box", View: view.Templates[0], App: app.ComponentApp("BoxModel"), ModelJSON: `{"Label":""}`, ModelType: "BoxModel",
		MountFunc: "mountBox", CreateFunc: "createBox",
	}}, appjs.Options{FileName: "box.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`const child = inner;`,
		`switch (child.tag) {`,
		`m.Label = child.Label;`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateEmitCommand(t *testing.T) {
	view, err := loadGoView("box.go", []byte(`package ui

func (model BoxModel) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("box.go", []byte(`package ui

type BoxModel struct{}
type Clicked struct{}

func (m BoxModel) Init() Cmd { return nil }
func (m BoxModel) Update(msg Msg) (BoxModel, Cmd) {
	return m, gothic.Emit(Clicked{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Box", View: view.Templates[0], App: app.ComponentApp("BoxModel"), ModelJSON: `{}`, ModelType: "BoxModel",
		MountFunc: "mountBox", CreateFunc: "createBox",
	}}, appjs.Options{FileName: "box.go"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `() => emit({tag: "Clicked"})`) {
		t.Fatalf("generated JS missing Emit lowering\n\n%s", out)
	}
}

func TestRejectEmitInApp(t *testing.T) {
	view, err := loadGoView("app.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, gothic.Emit(Clicked{}) }
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "app.go"})
	if err == nil || !strings.Contains(err.Error(), "gothic.Emit cannot be used in the App") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateStringsDomKeynavAndScroll(t *testing.T) {
	view, err := loadGoView("app.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("input", html.Attr{attr.Value(dom.Str(model.Name)), attr.Bind("data-active", dom.If(model.On, "yes", "")), event.On("keynav", Key{})}), html.Tag("span", html.Attr{attr.Scroll(model.On), attr.Bind("aria-expanded", dom.True(model.On))}, html.Static("x")))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Name *string
	On   bool
	Text string
}
type Key struct{}
func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	m.Text = strings.ToLower(strings.TrimSpace(m.Text))
	if strings.Contains(m.Text, "x") {
		m.On = true
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "app.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`(model.Name ?? "")`,
		`(model.On ? "yes" : "")`,
		`toLowerCase()`,
		`.trim()`,
		`includes(String("x"))`,
		`event.preventDefault();`,
		`includes(event.key)`,
		`__bind.scroll("0", model.On)`,
		`function dispatch(msg) {`,
		`loop.send(msg);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

const errorFieldApp = `package app

type Model struct{ Error string }

type DraftChanged struct{ Text string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case DraftChanged:
		m.Error = msg.Text
	}
	return m, nil
}
`

const errorFieldView = `package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.If(model.Error != "", html.Tag("p", html.Attr{}, html.Text(model.Error))))
}
`

func TestModelFieldNamedError(t *testing.T) {
	dir := t.TempDir()
	appPath := filepath.Join(dir, "app.go")
	if err := os.WriteFile(appPath, []byte(errorFieldApp), 0o644); err != nil {
		t.Fatal(err)
	}
	app, err := goapp.Parse(appPath)
	if err != nil {
		t.Fatal(err)
	}
	view, err := loadGoView("view.go", []byte(errorFieldView))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "error_field.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if !strings.Contains(src, `model.Error != ""`) {
		t.Errorf("model field Error should keep its name\n\n%s", src)
	}
	if strings.Contains(src, "model.message") {
		t.Errorf("model field Error must not lower to .message\n\n%s", src)
	}
	if !strings.Contains(src, `m.Error = msg.Text;`) {
		t.Errorf("update should assign the Error field\n\n%s", src)
	}
}

func TestGenerateVisitLink(t *testing.T) {
	view, err := loadGoView("visit.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("a", html.Attr{attr.Attr("href", "/posts/42"), attr.Visit()}, html.Static("Post"))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "visit.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`__bind.on("0", "click", visitClick);`,
		`globalThis.__gothicVisit = true;`,
		`visitClick`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateTickAndLatest(t *testing.T) {
	view, err := loadGoView("effects.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Count))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Count int }
type Tick struct{}
type SearchClicked struct{}

func (m Model) Init() Cmd {
	return gothic.Tick(2*time.Second, Tick{})
}

func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case Tick:
		m.Count++
		return m, gothic.Tick(time.Minute, Tick{})
	case SearchClicked:
		return m, gothic.Latest(func() Msg {
			return Tick{}
		})
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "effects.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`{ __gothicTick: { duration: 2 * 1000000000, msg: {tag: "Tick"} } }`,
		`{ __gothicTick: { duration: 60000000000, msg: {tag: "Tick"} } }`,
		`{ __gothicLatest: { key: "app.go:17:13", cmd: async (__scope) => {`,
		`return {tag: "Tick"};`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestRejectProcedureCallInUpdate(t *testing.T) {
	view, err := loadGoView("p.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

type Procedures interface {
	gothic.RPCService
	Ping(ctx context.Context) (string, error)
}

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) {
	Ping()
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = appjs.Generate(view, app, appjs.Options{FileName: "p.go"})
	if err == nil || !strings.Contains(err.Error(), "can only be called from commands") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateSubscriptions(t *testing.T) {
	view, err := loadGoView("subs.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Polls))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct {
	Polling bool
	Polls   int
}
type Poll struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
func (m Model) Subscriptions() []gothic.Sub {
	if !m.Polling {
		return nil
	}
	return []gothic.Sub{
		gothic.Every(time.Second, Poll{}),
		gothic.OnVisibility(),
		gothic.OnOnline(),
		gothic.OnResize(),
	}
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "subs.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function subscriptions(m) {`,
		`if (!m.Polling) {`,
		`return null;`,
		`kind: "every", duration: 1000000000, msg: {tag: "Poll"}`,
		`kind: "visibility"`,
		`kind: "online"`,
		`kind: "resize"`,
		`const subscriptionManager = createSubscriptions(lifetime, dispatch);`,
		`subscriptionManager.sync(subscriptions(model));`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentSubscriptions(t *testing.T) {
	view, err := loadGoView("clk.go", []byte(`package ui

func (model ClockModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Now))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("clock.go", []byte(`package ui

type ClockModel struct{ Now int }
type Tick struct{}

func (m ClockModel) Init() Cmd { return nil }
func (m ClockModel) Update(msg Msg) (ClockModel, Cmd) { return m, nil }
func (m ClockModel) Subscriptions() []gothic.Sub {
	return []gothic.Sub{gothic.Every(time.Second, Tick{})}
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Clock", View: view.Templates[0], App: app.ComponentApp("ClockModel"),
		ModelJSON: `{"Now":0}`, ModelType: "ClockModel",
		MountFunc: "mountClock", CreateFunc: "createClock",
	}}, appjs.Options{FileName: "clock.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function subscriptions(m) {`,
		`return [{ id: "clock.go:9:22", kind: "every", duration: 1000000000, msg: {tag: "Tick"} }];`,
		`const subscriptionManager = createSubscriptions(lifetime, dispatch);`,
		`subscriptionManager.sync(subscriptions(model));`,
		`destroy() { if (!lifetime.alive) return; lifetime.dispose(); loop.dispose(); }`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated component JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateDestroyHook(t *testing.T) {
	view, err := loadGoView("bye.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
func (m Model) Destroy() {
	browser.Log("bye")
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "bye.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function modelDestroy(m) {`,
		`console.log("bye");`,
		`  modelDestroy(model);`,
		`registerApp(root, disposeApp, dispatch);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateComponentDestroyHook(t *testing.T) {
	view, err := loadGoView("box.go", []byte(`package ui

func (model BoxModel) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Text))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseComponents("box.go", []byte(`package ui

type BoxModel struct{ Text string }

func (m BoxModel) Init() Cmd { return nil }
func (m BoxModel) Update(msg Msg) (BoxModel, Cmd) { return m, nil }
func (m BoxModel) Destroy() {
	browser.Log("gone")
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.GenerateComponents([]*generator.Stateful{{
		Name: "Box", View: view.Templates[0], App: app.ComponentApp("BoxModel"),
		ModelJSON: `{"Text":""}`, ModelType: "BoxModel",
		MountFunc: "mountBox", CreateFunc: "createBox",
	}}, appjs.Options{FileName: "box.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`function modelDestroy(m) {`,
		`console.log("gone");`,
		`destroy() { if (!lifetime.alive) return; lifetime.dispose(); loop.dispose(); modelDestroy(model); }`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated component JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateHeadlessTestSurface(t *testing.T) {
	view, err := loadGoView("headless.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("button", html.Attr{event.On("click", Clicked{})}, html.Text(model.Count)))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

type Model struct{ Count int }
type Clicked struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case Clicked:
		m.Count++
	}
	return m, nil
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{FileName: "headless.go"})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`typeof document !== "undefined" ? document.querySelector`,
		`globalThis.__gothicTestModel || {}`,
		`if (root) {`,
		`if (root) render(model);`,
		`export const __gothicTest = {`,
		`get model() { return model; },`,
		`send: dispatch,`,
		`flush() { loop.flush(); },`,
		`dispose: disposeApp,`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
}

func TestGenerateStreamingProcedureSubscription(t *testing.T) {
	view, err := loadGoView("stream.go", []byte(`package app

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Text(model.Last))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	app, err := goapp.ParseSource("app.go", []byte(`package app

import "context"

type Model struct {
	Watching bool
	Topic    string
	Last     string
}
type StreamLine struct{ Text string }

type Procedures interface {
	gothic.RPCService
	Watch(ctx context.Context, topic string) (<-chan StreamLine, error)
}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }
func (m Model) Subscriptions() []gothic.Sub {
	if !m.Watching {
		return nil
	}
	return []gothic.Sub{gothic.OnStream(Watch(m.Topic))}
}
`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := appjs.Generate(view, app, appjs.Options{
		FileName:   "stream.go",
		RuntimeURL: "/_gothic/runtime.js",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	for _, want := range []string{
		`{ id: "app.go:23:22", kind: "stream", stream: { __gothicStream: { procedure: "Watch", args: [m.Topic], tag: "StreamLine" } } }`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated JS missing %q\n\n%s", want, src)
		}
	}
	if strings.Contains(src, "const Watch =") {
		t.Errorf("streaming procedure should not emit an RPC stub\n\n%s", src)
	}
}

func loadGoView(name string, src []byte) (*parser.File, error) {
	text := string(src)
	line, rest, ok := strings.Cut(text, "\n")
	if ok && strings.HasPrefix(line, "package ") {
		text = line + `; import ("github.com/metruzanca/gothic"; "github.com/metruzanca/gothic/html"; "github.com/metruzanca/gothic/html/attr"; "github.com/metruzanca/gothic/html/event")` + "\n" + rest
	}
	dir, err := os.MkdirTemp("", "gothic-view-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	filename := filepath.Base(name)
	if filepath.Ext(filename) != ".go" {
		filename = strings.TrimSuffix(filename, filepath.Ext(filename)) + ".go"
	}
	if err := os.WriteFile(filepath.Join(dir, filename), []byte(text), 0o644); err != nil {
		return nil, err
	}
	res, err := goview.LoadPackage(dir)
	if err != nil {
		return nil, err
	}
	templates := make([]*parser.Template, 0, len(res.Components)+1)
	if res.App != nil {
		templates = append(templates, res.App)
	}
	templates = append(templates, res.Components...)
	sort.SliceStable(templates, func(i, j int) bool {
		if templates[i].Line == templates[j].Line {
			return templates[i].Col < templates[j].Col
		}
		return templates[i].Line < templates[j].Line
	})
	pkg := ""
	if len(res.Files) > 0 && res.Files[0].AST != nil && res.Files[0].AST.Name != nil {
		pkg = res.Files[0].AST.Name.Name
	}
	return &parser.File{Package: pkg, Templates: templates}, nil
}
