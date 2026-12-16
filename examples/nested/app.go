package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Model struct {
	ShowDashboard bool
	ShowPanel     bool
	Picked        string
	PanelText     string
	PanelItems    []string
}

type ToggleDashboard struct{}
type TogglePanel struct{}
type RotatePanels struct{}
type PickedChild struct{ Label string }
type PanelTextChanged struct{ Text string }

func NewModel() Model {
	return Model{ShowDashboard: true, ShowPanel: true, PanelItems: []string{"alpha", "beta"}}
}

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ToggleDashboard:
		m.ShowDashboard = !m.ShowDashboard
	case TogglePanel:
		m.ShowPanel = !m.ShowPanel
	case RotatePanels:
		if len(m.PanelItems) > 1 {
			m.PanelItems = append(m.PanelItems[1:], m.PanelItems[0])
		}
	case PickedChild:
		m.Picked = msg.Label
	case PanelTextChanged:
		m.PanelText = msg.Text
	}
	return m, nil
}

type DashboardProps struct {
	Title string
	Items []string
}

type DashboardModel struct {
	ShowBranch bool
	Items      []string
}

type DashboardToggled struct{}
type AddItem struct{}

func (m DashboardModel) Init() gothic.Cmd {
	return nil
}

func (m DashboardModel) Update(msg gothic.Msg, props DashboardProps) (DashboardModel, gothic.Cmd) {
	switch msg := msg.(type) {
	case DashboardToggled:
		m.ShowBranch = !m.ShowBranch
	case AddItem:
		m.Items = append(m.Items, "item")
	case gothic.PropsChanged:
		if msg.Initial {
			m.Items = props.Items
		}
	}
	return m, nil
}

type CounterProps struct {
	Label  string
	OnPick gothic.Msg
}

type CounterModel struct {
	Count int
}

type CounterClicked struct{}

func (m CounterModel) Init() gothic.Cmd {
	return nil
}

func (m CounterModel) Update(msg gothic.Msg, props CounterProps) (CounterModel, gothic.Cmd) {
	switch msg.(type) {
	case CounterClicked:
		m.Count++
	}
	return m, nil
}

type PanelProps struct {
	gothic.Children
	Title string
}

type PanelModel struct{ Open bool }

type PanelToggled struct{}

func (m PanelModel) Init() gothic.Cmd { return nil }

func (m PanelModel) Update(msg gothic.Msg) (PanelModel, gothic.Cmd) {
	switch msg.(type) {
	case PanelToggled:
		m.Open = !m.Open
	}
	return m, nil
}

func Counter(props CounterProps) gothic.Component {
	return html.IslandProps(CounterModel{}, props)
}

func (m CounterModel) View(props CounterProps) gothic.Component {
	return html.Div(
		html.Attr{attr.Class("counter")},
		html.Button(
			html.Attr{attr.Class("increment"), event.OnClick(CounterClicked{})},
			html.Text(props.Label), html.Static(":"), html.Static(" "), html.Text(m.Count),
		),
		html.Button(
			html.Attr{attr.Class("pick"), event.OnClick(html.Emit(props.OnPick))},
			html.Static("Pick "), html.Text(props.Label),
		),
	)
}

func Panel(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.IslandProps(PanelModel{}, props, children...)
}

func (m PanelModel) View(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.Section(
		html.Attr{attr.Class("panel")},
		html.H2(nil, html.Text(props.Title)),
		html.Button(html.Attr{attr.Class("panel-toggle"), event.OnClick(PanelToggled{})}, html.Static("Toggle panel")),
		html.P(html.Attr{attr.Class("panel-open")}, html.Text(m.Open)),
		html.Slot(children...),
	)
}

func Dashboard(props DashboardProps) gothic.Component {
	return html.IslandProps(DashboardModel{}, props)
}

func (m DashboardModel) View(props DashboardProps) gothic.Component {
	return html.Section(
		html.Attr{attr.Class("dashboard")},
		html.H2(nil, html.Text(props.Title)),
		html.Button(html.Attr{attr.Class("toggle-branch"), event.OnClick(DashboardToggled{})}, html.Static("Toggle branch child")),
		html.Button(html.Attr{attr.Class("add-item"), event.OnClick(AddItem{})}, html.Static("Add list child")),
		Counter(CounterProps{Label: "static", OnPick: PickedChild{Label: "static"}}),
		html.If(m.ShowBranch,
			Counter(CounterProps{Label: "branch", OnPick: PickedChild{Label: "branch"}}),
		),
		html.For(m.Items, func(item string, i int) gothic.Component {
			return html.Keyed(i, Counter(CounterProps{Label: item, OnPick: PickedChild{Label: item}}))
		}),
	)
}

func (model Model) View() gothic.Component {
	return html.Main(
		html.Attr{attr.Class("app")},
		html.H1(nil, html.Static("Nested stateful components")),
		html.P(html.Attr{attr.Class("picked")}, html.Static("Picked:"), html.Static(" "), html.Text(model.Picked)),
		html.Button(html.Attr{attr.Class("toggle-dashboard"), event.OnClick(ToggleDashboard{})}, html.Static("Toggle dashboard")),
		html.Button(html.Attr{attr.Class("toggle-panel"), event.OnClick(TogglePanel{})}, html.Static("Toggle panel")),
		html.Button(html.Attr{attr.Class("rotate-panels"), event.OnClick(RotatePanels{})}, html.Static("Rotate panels")),
		Panel(
			PanelProps{Title: "Slotted panel"},
			html.Input(html.Attr{
				attr.Class("panel-input"),
				attr.Value(model.PanelText),
				event.OnInput(func(e gothic.Event) gothic.Msg { return PanelTextChanged{Text: e.TargetValue()} }),
			}),
			html.P(html.Attr{attr.Class("panel-text")}, html.Text(model.PanelText)),
		),
		html.If(model.ShowPanel,
			Panel(
				PanelProps{Title: "Branch panel"},
				html.P(html.Attr{attr.Class("branch-panel-text")}, html.Text(model.PanelText)),
			),
		),
		html.Div(
			html.Attr{attr.Class("panel-list")},
			html.For(model.PanelItems, func(item string, i int) gothic.Component {
				return html.Keyed(i, Panel(
					PanelProps{Title: item},
					html.P(html.Attr{attr.Class("list-panel-text")}, html.Text(item), html.Static(":"), html.Static(" "), html.Text(model.PanelText)),
				))
			}),
		),
		html.If(model.ShowDashboard,
			Dashboard(DashboardProps{Title: "Nested dashboard", Items: []string{"alpha", "beta"}}),
		),
	)
}
