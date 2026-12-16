package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/browser"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/route"
)

type Model struct {
	Path     string
	Page     string
	Name     string
	Draft    string
	LastPath string
}

func NewModel(path string) Model {
	m := Model{Path: path, Page: "notfound"}
	switch path {
	case "/":
		m.Page = "home"
	case "/about":
		m.Page = "about"
	case "/settings":
		m.Page = "settings"
	}
	params := route.Params("/hello/:name", path)
	if params != nil {
		m.Page = "hello"
		m.Name = params["name"]
		m.Draft = m.Name
	}
	return m
}

type LocationChanged struct {
	Path  string
	Query string
	Hash  string
}

type GoSettings struct{}
type GoBack struct{}

type NameChanged struct {
	Name string
}

type SayHello struct{}

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case LocationChanged:
		m.Path = msg.Path
		m.Page = "notfound"
		switch msg.Path {
		case "/":
			m.Page = "home"
		case "/about":
			m.Page = "about"
		case "/settings":
			m.Page = "settings"
		}
		params := route.Params("/hello/:name", msg.Path)
		if params != nil {
			m.Page = "hello"
			m.Name = params["name"]
			m.Draft = m.Name
		}
		m.LastPath = browser.GetItem("lastPath")
		browser.SetItem("lastPath", msg.Path)
		browser.SetTitle("gothic router: " + m.Page)
	case GoSettings:
		return m, func() gothic.Msg {
			browser.Navigate("/settings")
			return nil
		}
	case GoBack:
		return m, func() gothic.Msg {
			browser.Back()
			return nil
		}
	case NameChanged:
		m.Draft = msg.Name
	case SayHello:
		name := m.Draft
		if name == "" {
			return m, nil
		}
		return m, func() gothic.Msg {
			browser.Navigate("/hello/" + name)
			return nil
		}
	}
	return m, nil
}

func (model Model) View() gothic.Component {
	return html.Main(
		html.Attrs{html.Class("page")},
		html.Nav(
			html.Attrs{html.Class("nav")},
			html.A(html.Attrs{html.Attr("href", "/"), html.Route(), html.ClassIf(model.Page == "home", "active")}, html.Static("Home")),
			html.A(html.Attrs{html.Attr("href", "/about"), html.Route(), html.ClassIf(model.Page == "about", "active")}, html.Static("About")),
			html.A(html.Attrs{html.Attr("href", "/settings"), html.Route(), html.ClassIf(model.Page == "settings", "active")}, html.Static("Settings")),
			html.A(html.Attrs{html.Attr("href", "/hello/Ada"), html.Route(), html.ClassIf(model.Page == "hello", "active")}, html.Static("Hello")),
		),
		html.If(model.Page == "home",
			html.Section(
				nil,
				html.H1(nil, html.Static("Home")),
				html.P(nil, html.Static("This is the home page. Click a link and watch the URL change without a reload.")),
			),
		),
		html.If(model.Page == "about",
			html.Section(
				nil,
				html.H1(nil, html.Static("About")),
				html.P(nil, html.Static("The server rendered this deep link from the request path before hydration.")),
			),
		),
		html.If(model.Page == "settings",
			html.Section(
				nil,
				html.H1(nil, html.Static("Settings")),
				html.P(nil, html.Static("This page was reached through a command that called browser.Navigate.")),
			),
		),
		html.If(model.Page == "hello",
			html.Section(
				nil,
				html.H1(nil, html.Static("Hello,"), html.Static(" "), html.Text(model.Name)),
				html.P(nil, html.Static("The name came from the /hello/:name path parameter.")),
				html.Div(
					html.Attrs{html.Class("say-hello")},
					html.Label(html.Attrs{html.Attr("for", "hello-name")}, html.Static("Say hello to")),
					html.Input(html.Attrs{
						html.Attr("id", "hello-name"),
						html.Value(model.Draft),
						html.Attr("placeholder", "A name"),
						html.OnInput(func(e gothic.Event) gothic.Msg { return NameChanged{Name: e.TargetValue()} }),
					}),
					html.Button(html.Attrs{html.OnClick(SayHello{})}, html.Static("Say hello")),
				),
			),
		),
		html.If(model.Page == "notfound",
			html.Section(
				nil,
				html.H1(nil, html.Static("Not found")),
				html.P(nil, html.Static("No route for"), html.Static(" "), html.Text(model.Path), html.Static(".")),
			),
		),
		html.Div(
			html.Attrs{html.Class("row")},
			html.Button(html.Attrs{html.OnClick(GoSettings{})}, html.Static("Open settings")),
			html.Button(html.Attrs{html.OnClick(GoBack{})}, html.Static("Back")),
		),
		html.P(html.Attrs{html.Class("meta")}, html.Static("Current path:"), html.Static(" "), html.Text(model.Path)),
		html.P(html.Attrs{html.Class("meta")}, html.Static("Name:"), html.Static(" "), html.Text(model.Name)),
		html.P(html.Attrs{html.Class("meta")}, html.Static("Last path:"), html.Static(" "), html.Text(model.LastPath)),
	)
}
