package main

import (
	"context"
	"net/http"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Model struct {
	Path string
	Page string
}

type LocationChanged struct {
	Path  string
	Query string
	Hash  string
}

type Procedures interface {
	gothic.RPCService
	Greeting(ctx context.Context, name string) (string, error)
}

func NewModel(path string) Model {
	m := Model{Path: path, Page: "notfound"}
	switch path {
	case "/":
		m.Page = "home"
	case "/counter":
		m.Page = "counter"
	case "/profile":
		m.Page = "profile"
	}
	return m
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case LocationChanged:
		m.Path = msg.Path
		m.Page = "notfound"
		switch msg.Path {
		case "/":
			m.Page = "home"
		case "/counter":
			m.Page = "counter"
		case "/profile":
			m.Page = "profile"
		}
	}
	return m, nil
}

type HomePageModel struct {
	Draft string
}

type HomeDraftChanged struct{ Text string }

func (m HomePageModel) Init() gothic.Cmd { return nil }

func (m HomePageModel) Update(msg gothic.Msg) (HomePageModel, gothic.Cmd) {
	switch msg := msg.(type) {
	case HomeDraftChanged:
		m.Draft = msg.Text
	}
	return m, nil
}

type CounterPageModel struct {
	Count       int
	ServerStart int
}

type CounterIncrement struct{}

func (m CounterPageModel) Init() gothic.Cmd { return nil }

func (m CounterPageModel) Update(msg gothic.Msg) (CounterPageModel, gothic.Cmd) {
	switch msg.(type) {
	case CounterIncrement:
		m.Count++
	}
	return m, nil
}

func (m CounterPageModel) Load(ctx context.Context, r *http.Request) (CounterPageModel, error) {
	return CounterPageModel{ServerStart: 10}, nil
}

type ProfilePageModel struct {
	Name    string
	Message string
}

type ProfileNameChanged struct{ Name string }
type GreetClicked struct{}
type Greeted struct{ Text string }
type GreetFailed struct{ Message string }

func (m ProfilePageModel) Init() gothic.Cmd { return nil }

func (m ProfilePageModel) Update(msg gothic.Msg) (ProfilePageModel, gothic.Cmd) {
	switch msg := msg.(type) {
	case ProfileNameChanged:
		m.Name = msg.Name
	case GreetClicked:
		name := m.Name
		return m, func() gothic.Msg {
			text, err := Greeting(name)
			if err != nil {
				return GreetFailed{Message: err.Error()}
			}
			return Greeted{Text: text}
		}
	case Greeted:
		m.Message = msg.Text
	case GreetFailed:
		m.Message = msg.Message
	}
	return m, nil
}

func HomePage() gothic.Component {
	return html.Island(HomePageModel{})
}

func (m HomePageModel) View() gothic.Component {
	return html.Section(
		html.Attr{attr.Class("page")},
		html.H1(nil, html.Static("Home")),
		html.P(nil, html.Static("Type something, visit another page, then come back. The page state is destroyed on navigation.")),
		html.Input(html.Attr{
			attr.Class("draft"),
			attr.Value(m.Draft),
			attr.Attr("placeholder", "Draft"),
			event.OnInput(func(e gothic.Event) gothic.Msg { return HomeDraftChanged{Text: e.TargetValue()} }),
		}),
		html.P(html.Attr{attr.Class("draft-text")}, html.Static("Draft:"), html.Static(" "), html.Text(m.Draft)),
	)
}

func CounterPage() gothic.Component {
	return html.Island(CounterPageModel{})
}

func (m CounterPageModel) View() gothic.Component {
	return html.Section(
		html.Attr{attr.Class("page")},
		html.H1(nil, html.Static("Counter")),
		html.P(nil, html.Static("The page model starts with a server value from Load.")),
		html.P(html.Attr{attr.Class("server-start")}, html.Static("Server start:"), html.Static(" "), html.Text(m.ServerStart)),
		html.Button(html.Attr{attr.Class("increment"), event.OnClick(CounterIncrement{})}, html.Static("Increment")),
		html.P(html.Attr{attr.Class("count")}, html.Static("Count:"), html.Static(" "), html.Text(m.Count)),
	)
}

func ProfilePage() gothic.Component {
	return html.Island(ProfilePageModel{})
}

func (m ProfilePageModel) View() gothic.Component {
	return html.Section(
		html.Attr{attr.Class("page")},
		html.H1(nil, html.Static("Profile")),
		html.P(nil, html.Static("The page calls the App procedure Greeting from its own command.")),
		html.Input(html.Attr{
			attr.Class("name"),
			attr.Value(m.Name),
			attr.Attr("placeholder", "Name"),
			event.OnInput(func(e gothic.Event) gothic.Msg { return ProfileNameChanged{Name: e.TargetValue()} }),
		}),
		html.Button(html.Attr{attr.Class("greet"), event.OnClick(GreetClicked{})}, html.Static("Greet")),
		html.P(html.Attr{attr.Class("message")}, html.Text(m.Message)),
	)
}

func (model Model) View() gothic.Component {
	return html.Main(
		html.Attr{attr.Class("app")},
		html.Nav(
			html.Attr{attr.Class("nav")},
			html.A(html.Attr{attr.Attr("href", "/"), attr.Route(), attr.ClassIf(model.Page == "home", "active")}, html.Static("Home")),
			html.A(html.Attr{attr.Attr("href", "/counter"), attr.Route(), attr.ClassIf(model.Page == "counter", "active")}, html.Static("Counter")),
			html.A(html.Attr{attr.Attr("href", "/profile"), attr.Route(), attr.ClassIf(model.Page == "profile", "active")}, html.Static("Profile")),
		),
		html.If(model.Page == "home",
			HomePage(),
			html.If(model.Page == "counter",
				CounterPage(),
				html.If(model.Page == "profile",
					ProfilePage(),
					html.P(html.Attr{attr.Class("notfound")}, html.Static("No page for"), html.Static(" "), html.Text(model.Path), html.Static(".")),
				),
			),
		),
		html.P(html.Attr{attr.Class("meta")}, html.Static("Page:"), html.Static(" "), html.Text(model.Page)),
	)
}
