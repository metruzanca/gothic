package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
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
		html.Attrs{html.Class("counter")},
		html.Button(
			html.Attrs{html.Class("increment"), html.OnClick(CounterClicked{})},
			html.Text(props.Label), html.Static(":"), html.Static(" "), html.Text(m.Count),
		),
		html.Button(
			html.Attrs{html.Class("pick"), html.OnClick(html.Emit(props.OnPick))},
			html.Static("Pick "), html.Text(props.Label),
		),
	)
}

func Panel(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.IslandProps(PanelModel{}, props, children...)
}

func (m PanelModel) View(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.Section(
		html.Attrs{html.Class("panel")},
		html.H2(nil, html.Text(props.Title)),
		html.Button(html.Attrs{html.Class("panel-toggle"), html.OnClick(PanelToggled{})}, html.Static("Toggle panel")),
		html.P(html.Attrs{html.Class("panel-open")}, html.Text(m.Open)),
		html.Slot(children...),
	)
}

func Dashboard(props DashboardProps) gothic.Component {
	return html.IslandProps(DashboardModel{}, props)
}

func (m DashboardModel) View(props DashboardProps) gothic.Component {
	return html.Section(
		html.Attrs{html.Class("dashboard")},
		html.H2(nil, html.Text(props.Title)),
		html.Button(html.Attrs{html.Class("toggle-branch"), html.OnClick(DashboardToggled{})}, html.Static("Toggle branch child")),
		html.Button(html.Attrs{html.Class("add-item"), html.OnClick(AddItem{})}, html.Static("Add list child")),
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
		html.Attrs{html.Class("app")},
		html.H1(nil, html.Static("Nested stateful components")),
		html.P(html.Attrs{html.Class("picked")}, html.Static("Picked:"), html.Static(" "), html.Text(model.Picked)),
		html.Button(html.Attrs{html.Class("toggle-dashboard"), html.OnClick(ToggleDashboard{})}, html.Static("Toggle dashboard")),
		html.Button(html.Attrs{html.Class("toggle-panel"), html.OnClick(TogglePanel{})}, html.Static("Toggle panel")),
		html.Button(html.Attrs{html.Class("rotate-panels"), html.OnClick(RotatePanels{})}, html.Static("Rotate panels")),
		Panel(
			PanelProps{Title: "Slotted panel"},
			html.Input(html.Attrs{
				html.Class("panel-input"),
				html.Value(model.PanelText),
				html.OnInput(func(e gothic.Event) gothic.Msg { return PanelTextChanged{Text: e.TargetValue()} }),
			}),
			html.P(html.Attrs{html.Class("panel-text")}, html.Text(model.PanelText)),
		),
		html.If(model.ShowPanel,
			Panel(
				PanelProps{Title: "Branch panel"},
				html.P(html.Attrs{html.Class("branch-panel-text")}, html.Text(model.PanelText)),
			),
		),
		html.Div(
			html.Attrs{html.Class("panel-list")},
			html.For(model.PanelItems, func(item string, i int) gothic.Component {
				return html.Keyed(i, Panel(
					PanelProps{Title: item},
					html.P(html.Attrs{html.Class("list-panel-text")}, html.Text(item), html.Static(":"), html.Static(" "), html.Text(model.PanelText)),
				))
			}),
		),
		html.If(model.ShowDashboard,
			Dashboard(DashboardProps{Title: "Nested dashboard", Items: []string{"alpha", "beta"}}),
		),
	)
}
