package main

//gothic:components github.com/metruzanca/gothic/ui

import (
	"context"
	"strings"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/ui"
)

type TabEntry struct {
	ID    string
	Label string
	Panel string
}

type AccordionEntry struct {
	ID    string
	Title string
	Body  string
}

type Model struct {
	Path             string
	Page             string
	Wordmark         string
	Count            int
	Error            string
	Name             string
	NameError        string
	Done             bool
	Notify           bool
	Tabs             []TabEntry
	ActiveTab        string
	Accordion        []AccordionEntry
	OpenAccordion    string
	Fruits           []ui.ComboboxItem
	FruitValue       string
	FruitLabel       string
	FruitValues      []string
	FruitValueLabels []string
}

type LocationChanged struct {
	Path  string
	Query string
	Hash  string
}

type IncrementClicked struct{}
type CountLoaded struct{ Count int }
type CountFailed struct{ Message string }
type NameChanged struct{ Text string }
type DoneChanged struct{}
type NotifyChanged struct{}
type TabClicked struct{ ID string }
type TabKey struct{ Key string }
type AccordionClicked struct{ ID string }

type Procedures interface {
	gothic.RPCService
	Increment(ctx context.Context) (int, error)
}

func NewModelAt(path string, count int) Model {
	m := Model{
		Path:             path,
		Page:             pageForPath(path),
		Wordmark:         wordmarkHref,
		Count:            count,
		Name:             "Ada",
		ActiveTab:        "profile",
		OpenAccordion:    "one",
		FruitValue:       "banana",
		FruitLabel:       "Banana",
		FruitValues:      []string{"apple", "fig"},
		FruitValueLabels: []string{"Apple", "Fig"},
		Tabs: []TabEntry{
			{ID: "profile", Label: "Profile", Panel: "Profile settings. The App owns the active tab."},
			{ID: "notifications", Label: "Notifications", Panel: "Notification settings. Keyboard navigation is handled with onkeynav."},
			{ID: "billing", Label: "Billing", Panel: "Billing settings. Panels are controlled pure components."},
		},
		Accordion: []AccordionEntry{
			{ID: "one", Title: "What is gothic?", Body: "A fullstack Go framework with server rendering and a compiled client runtime."},
			{ID: "two", Title: "How does state work?", Body: "The App owns the model. Components send typed messages back to Update."},
			{ID: "three", Title: "Why no CSS?", Body: "The UI kit ships markup and behavior. You own the styling through data-part and data attributes."},
		},
		Fruits: []ui.ComboboxItem{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
			{Value: "cherry", Label: "Cherry"},
			{Value: "dragonfruit", Label: "Dragon fruit"},
			{Value: "elderberry", Label: "Elderberry"},
			{Value: "fig", Label: "Fig"},
			{Value: "grape", Label: "Grape"},
		},
	}
	return m
}

func pageForPath(path string) string {
	switch path {
	case "/":
		return "overview"
	case "/button":
		return "button"
	case "/field":
		return "field"
	case "/tabs":
		return "tabs"
	case "/accordion":
		return "accordion"
	case "/combobox":
		return "combobox"
	default:
		return "notfound"
	}
}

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
			m.Page = "overview"
		case "/button":
			m.Page = "button"
		case "/field":
			m.Page = "field"
		case "/tabs":
			m.Page = "tabs"
		case "/accordion":
			m.Page = "accordion"
		case "/combobox":
			m.Page = "combobox"
		}
	case IncrementClicked:
		return m, func() gothic.Msg {
			count, err := Increment()
			if err != nil {
				return CountFailed{Message: err.Error()}
			}
			return CountLoaded{Count: count}
		}
	case CountLoaded:
		m.Count = msg.Count
		m.Error = ""
	case CountFailed:
		m.Error = msg.Message
	case NameChanged:
		m.Name = msg.Text
		if strings.TrimSpace(msg.Text) == "" {
			m.NameError = "Enter your name."
		} else {
			m.NameError = ""
		}
	case DoneChanged:
		m.Done = !m.Done
	case NotifyChanged:
		m.Notify = !m.Notify
	case TabClicked:
		m.ActiveTab = msg.ID
	case TabKey:
		index := 0
		for i, tab := range m.Tabs {
			if tab.ID == m.ActiveTab {
				index = i
			}
		}
		switch msg.Key {
		case "ArrowRight":
			index = (index + 1) % len(m.Tabs)
		case "ArrowLeft":
			index = (index - 1 + len(m.Tabs)) % len(m.Tabs)
		case "Home":
			index = 0
		case "End":
			index = len(m.Tabs) - 1
		}
		m.ActiveTab = m.Tabs[index].ID
	case AccordionClicked:
		if m.OpenAccordion == msg.ID {
			m.OpenAccordion = ""
		} else {
			m.OpenAccordion = msg.ID
		}
	case ui.ComboboxValueChanged:
		m.FruitValue = msg.Value
		m.FruitLabel = msg.Label
	case ui.ComboboxValuesChanged:
		m.FruitValues = msg.Values
		m.FruitValueLabels = msg.Labels
	}
	return m, nil
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attrs{html.Class("shell")},
		html.Aside(
			html.Attrs{html.Class("sidebar")},
			html.A(
				html.Attrs{html.Class("brand"), html.Attr("href", "/"), html.Route()},
				html.Img(html.Attrs{html.Bind("src", model.Wordmark), html.Attr("alt", "Gothic")}),
				html.Span(html.Attrs{html.Class("brand-book")}, html.Static("book")),
			),
			html.Nav(
				html.Attrs{html.Class("nav")},
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/"), html.Route(), html.ClassIf(model.Page == "overview", "active")}, html.Static("Overview")),
				html.P(html.Attrs{html.Class("nav-group")}, html.Static("Primitives")),
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/button"), html.Route(), html.ClassIf(model.Page == "button", "active")}, html.Static("Button")),
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/field"), html.Route(), html.ClassIf(model.Page == "field", "active")}, html.Static("Field")),
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/tabs"), html.Route(), html.ClassIf(model.Page == "tabs", "active")}, html.Static("Tabs")),
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/accordion"), html.Route(), html.ClassIf(model.Page == "accordion", "active")}, html.Static("Accordion")),
				html.A(html.Attrs{html.Class("nav-link"), html.Attr("href", "/combobox"), html.Route(), html.ClassIf(model.Page == "combobox", "active")}, html.Static("Combobox")),
			),
			html.Div(
				html.Attrs{html.Class("sidebar-footer")},
				html.Button(
					html.Attrs{html.Class("theme-toggle"), html.Attr("type", "button"), html.Attr("data-theme-toggle", "")},
					html.Span(html.Attrs{html.Class("theme-label theme-label-dark")}, html.Static("Dark")),
					html.Span(html.Attrs{html.Class("theme-label theme-label-light")}, html.Static("Light")),
				),
			),
		),
		html.Main(
			html.Attrs{html.Class("content")},
			html.Div(
				html.Attrs{html.Class("content-inner")},
				html.If(model.Page == "overview",
					html.Header(
						html.Attrs{html.Class("hero")},
						html.P(html.Attrs{html.Class("eyebrow")}, html.Static("ui kit")),
						html.H1(nil, html.Static("A headless design system for gothic")),
						html.P(nil, html.Static("Primitives ship markup and behavior. You own the styles through data-part and data attributes.")),
					),
				),
				html.If(model.Page == "overview",
					html.Div(
						html.Attrs{html.Class("tiles")},
						html.A(html.Attrs{html.Class("tile"), html.Attr("href", "/button"), html.Route()}, html.Strong(nil, html.Static("Button")), html.Span(nil, html.Static("Native buttons with app-owned actions."))),
						html.A(html.Attrs{html.Class("tile"), html.Attr("href", "/field"), html.Route()}, html.Strong(nil, html.Static("Field")), html.Span(nil, html.Static("Labels, descriptions, errors, and children."))),
						html.A(html.Attrs{html.Class("tile"), html.Attr("href", "/tabs"), html.Route()}, html.Strong(nil, html.Static("Tabs")), html.Span(nil, html.Static("Compound parts with app-owned state."))),
						html.A(html.Attrs{html.Class("tile"), html.Attr("href", "/accordion"), html.Route()}, html.Strong(nil, html.Static("Accordion")), html.Span(nil, html.Static("Compound disclosure parts."))),
						html.A(html.Attrs{html.Class("tile"), html.Attr("href", "/combobox"), html.Route()}, html.Strong(nil, html.Static("Combobox")), html.Span(nil, html.Static("Filtering, keyboard navigation, and typed messages."))),
					),
				),
				html.If(model.Page == "button",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Button"))),
				),
				html.If(model.Page == "button",
					html.Div(
						html.Attrs{html.Class("row")},
						ui.Button(ui.ButtonProps{Variant: dom.Ptr("primary"), Onclick: IncrementClicked{}}, html.Static("Increment on the server")),
						ui.Button(ui.ButtonProps{Onclick: nil}, html.Static("Secondary")),
						ui.Button(ui.ButtonProps{Disabled: dom.BoolPtr(true), Onclick: nil}, html.Static("Disabled")),
					),
				),
				html.If(model.Page == "button",
					html.P(html.Attrs{html.Class("server-count")}, html.Static("Server count:"), html.Static(" "), html.Text(model.Count)),
					html.If(model.Error != "",
						html.P(html.Attrs{html.Class("error")}, html.Text(model.Error)),
					),
				),
				html.If(model.Page == "field",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Field"))),
				),
				html.If(model.Page == "field",
					ui.Field(
						ui.FieldProps{
							ID:          "name",
							Label:       "Your name",
							Description: dom.Ptr("The label and description are linked by id."),
							Error:       dom.Ptr(model.NameError),
							Invalid:     dom.BoolPtr(model.NameError != ""),
							Required:    dom.BoolPtr(true),
						},
						html.Input(html.Attrs{
							html.Class("field-input"),
							html.Attr("id", "name"),
							html.Value(model.Name),
							html.OnInput(func(e gothic.Event) gothic.Msg { return NameChanged{Text: e.TargetValue()} }),
						}),
					),
				),
				html.If(model.Page == "field",
					html.Div(
						html.Attrs{html.Class("stack")},
						ui.Checkbox(ui.CheckboxProps{ID: "done", Checked: model.Done, Onchange: DoneChanged{}}, html.Static("Done")),
						ui.Switch(ui.SwitchProps{ID: "notify", Checked: model.Notify, Onchange: NotifyChanged{}}, html.Static("Notify me")),
					),
				),
				html.If(model.Page == "field",
					html.P(html.Attrs{html.Class("server-count")}, html.Static("Done: "), html.Text(model.Done), html.Static(" Notify: "), html.Text(model.Notify)),
				),
				html.If(model.Page == "tabs",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Tabs"))),
				),
				html.If(model.Page == "tabs",
					ui.Tabs(
						ui.TabsProps{},
						ui.TabsList(
							ui.TabsListProps{
								Label:    dom.Ptr("Account settings"),
								Onkeynav: TabKey{Key: html.EventKey()},
							},
							html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
								return ui.TabsTrigger(
									ui.TabsTriggerProps{
										ID:       dom.ID("settings-tab", i),
										Controls: dom.Ptr(dom.ID("settings-panel", i)),
										Active:   model.ActiveTab == tab.ID,
										Onclick:  TabClicked{ID: tab.ID},
									},
									html.Text(tab.Label),
								)
							}),
						),
						html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
							return ui.TabsPanel(
								ui.TabsPanelProps{
									ID:         dom.ID("settings-panel", i),
									LabelledBy: dom.Ptr(dom.ID("settings-tab", i)),
									Active:     model.ActiveTab == tab.ID,
								},
								html.Text(tab.Panel),
							)
						}),
					),
				),
				html.If(model.Page == "accordion",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Accordion"))),
				),
				html.If(model.Page == "accordion",
					ui.Accordion(
						ui.AccordionProps{},
						html.For(model.Accordion, func(item AccordionEntry, i int) gothic.Component {
							return ui.AccordionItem(
								ui.AccordionItemProps{Open: model.OpenAccordion == item.ID},
								ui.AccordionTrigger(
									ui.AccordionTriggerProps{
										ID:       dom.ID("accordion-trigger", i),
										Controls: dom.Ptr(dom.ID("accordion-panel", i)),
										Expanded: model.OpenAccordion == item.ID,
										Onclick:  AccordionClicked{ID: item.ID},
									},
									html.Text(item.Title),
								),
								ui.AccordionPanel(
									ui.AccordionPanelProps{
										ID:         dom.ID("accordion-panel", i),
										LabelledBy: dom.Ptr(dom.ID("accordion-trigger", i)),
										Expanded:   model.OpenAccordion == item.ID,
									},
									html.Text(item.Body),
								),
							)
						}),
					),
				),
				html.If(model.Page == "combobox",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Combobox"))),
				),
				html.If(model.Page == "combobox",
					ui.Combobox(ui.ComboboxProps{
						ID:          "fruit",
						Items:       model.Fruits,
						FieldLabel:  dom.Ptr("Fruit"),
						Value:       dom.Ptr(model.FruitValue),
						Label:       dom.Ptr(model.FruitLabel),
						Values:      nil,
						Placeholder: dom.Ptr("Pick a fruit"),
						Name:        dom.Ptr("fruit"),
						Clearable:   dom.BoolPtr(true),
						ClearLabel:  dom.Ptr("Clear fruit"),
					}),
				),
				html.If(model.Page == "combobox",
					html.P(html.Attrs{html.Class("server-count")}, html.Static("Selected: "), html.Text(model.FruitLabel), html.Static(" ("), html.Text(model.FruitValue), html.Static(")")),
				),
				html.If(model.Page == "combobox",
					html.H2(nil, html.Static("Multiple")),
				),
				html.If(model.Page == "combobox",
					ui.Combobox(ui.ComboboxProps{
						ID:          "fruits-multi",
						Items:       model.Fruits,
						FieldLabel:  dom.Ptr("Favourite fruits"),
						Values:      model.FruitValues,
						Multiple:    dom.BoolPtr(true),
						Placeholder: dom.Ptr("Pick several fruits"),
						Name:        dom.Ptr("fruits"),
						Clearable:   dom.BoolPtr(true),
						ClearLabel:  dom.Ptr("Clear fruits"),
					}),
				),
				html.If(model.Page == "notfound",
					html.Header(html.Attrs{html.Class("page-head")}, html.P(html.Attrs{html.Class("eyebrow")}, html.Static("404")), html.H1(nil, html.Static("Not found"))),
				),
				html.If(model.Page == "notfound",
					html.P(nil, html.Static("No page matches "), html.Text(model.Path), html.Static(".")),
				),
			),
		),
	)
}
