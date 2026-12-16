package main

//gothic:components github.com/metruzanca/gothic/ui
//gothic:components github.com/metruzanca/gothic/kit

import (
	"context"
	"strings"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
	"github.com/metruzanca/gothic/kit"
	"github.com/metruzanca/gothic/ui"
)

type PageEntry struct {
	ID    string
	Path  string
	Label string
	Blurb string
}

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
	Path           string
	Page           string
	Wordmark       string
	Count          int
	Error          string
	Name           string
	NameError      string
	Pages          []PageEntry
	DoneUI         ui.CheckboxState
	DoneKit        ui.CheckboxState
	NotifyUI       ui.SwitchState
	NotifyKit      ui.SwitchState
	Tabs           []TabEntry
	TabsUI         ui.TabsState
	TabsKit        ui.TabsState
	Accordion      []AccordionEntry
	AccordionUI    ui.AccordionState
	AccordionKit   ui.AccordionState
	Fruits         []ui.ComboboxItem
	FruitUI        ui.ComboboxState
	FruitsMultiUI  ui.ComboboxState
	FruitKit       ui.ComboboxState
	FruitsMultiKit ui.ComboboxState
	PopoverUI      ui.PopoverState
	PopoverKit     ui.PopoverState
	DialogUI       ui.DialogState
	DialogKit      ui.DialogState
	MenuUI         ui.MenuState
	MenuKit        ui.MenuState
	SelectUI       ui.SelectState
	SelectKit      ui.SelectState
	TooltipUI      ui.TooltipState
	TooltipKit     ui.TooltipState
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

type Procedures interface {
	gothic.RPCService
	Increment(ctx context.Context) (int, error)
}

func pages() []PageEntry {
	return []PageEntry{
		{ID: "button", Path: "/button", Label: "Button", Blurb: "Native buttons with app-owned actions."},
		{ID: "field", Path: "/field", Label: "Field", Blurb: "Labels, descriptions, errors, and controls."},
		{ID: "checkbox", Path: "/checkbox", Label: "Checkbox", Blurb: "Controlled checkbox state and labels."},
		{ID: "switch", Path: "/switch", Label: "Switch", Blurb: "Toggle switch state with role semantics."},
		{ID: "tabs", Path: "/tabs", Label: "Tabs", Blurb: "Compound tabs with roving arrow keys."},
		{ID: "accordion", Path: "/accordion", Label: "Accordion", Blurb: "Compound disclosure panels."},
		{ID: "combobox", Path: "/combobox", Label: "Combobox", Blurb: "Filtering, selection, chips, and keyboard navigation."},
		{ID: "popover", Path: "/popover", Label: "Popover", Blurb: "Anchored popup content with light dismiss."},
		{ID: "dialog", Path: "/dialog", Label: "Dialog", Blurb: "Native modal dialog with focus and escape handling."},
		{ID: "menu", Path: "/menu", Label: "Menu", Blurb: "Menu popup with roving item focus."},
		{ID: "select", Path: "/select", Label: "Select", Blurb: "Popup listbox with anchored options."},
		{ID: "tooltip", Path: "/tooltip", Label: "Tooltip", Blurb: "Hover and focus tooltip content."},
	}
}

func NewModelAt(path string, count int) Model {
	m := Model{
		Path:           path,
		Page:           pageForPath(path),
		Wordmark:       wordmarkHref,
		Count:          count,
		Name:           "Ada",
		Pages:          pages(),
		DoneUI:         ui.NewCheckboxState("done-ui"),
		DoneKit:        ui.NewCheckboxState("done-kit"),
		NotifyUI:       ui.NewSwitchState("notify-ui"),
		NotifyKit:      ui.NewSwitchState("notify-kit"),
		TabsUI:         ui.TabsState{ID: "tabs-ui", Value: "profile"},
		TabsKit:        ui.TabsState{ID: "tabs-kit", Value: "profile"},
		AccordionUI:    ui.AccordionState{ID: "accordion-ui", Value: "one"},
		AccordionKit:   ui.AccordionState{ID: "accordion-kit", Value: "one"},
		FruitUI:        ui.ComboboxState{ID: "fruit-ui", Value: "banana"},
		FruitsMultiUI:  ui.ComboboxState{ID: "fruits-multi-ui", Values: []string{"apple", "fig"}},
		FruitKit:       ui.ComboboxState{ID: "fruit-kit", Value: "banana"},
		FruitsMultiKit: ui.ComboboxState{ID: "fruits-multi-kit", Values: []string{"apple", "fig"}},
		PopoverUI:      ui.NewPopoverState("popover-ui"),
		PopoverKit:     ui.NewPopoverState("popover-kit"),
		DialogUI:       ui.NewDialogState("dialog-ui"),
		DialogKit:      ui.NewDialogState("dialog-kit"),
		MenuUI:         ui.NewMenuState("menu-ui"),
		MenuKit:        ui.NewMenuState("menu-kit"),
		SelectUI:       ui.SelectState{ID: "select-ui", Value: "banana"},
		SelectKit:      ui.SelectState{ID: "select-kit", Value: "banana"},
		TooltipUI:      ui.NewTooltipState("tooltip-ui"),
		TooltipKit:     ui.NewTooltipState("tooltip-kit"),
		Tabs: []TabEntry{
			{ID: "profile", Label: "Profile", Panel: "Profile settings. The App owns the active tab."},
			{ID: "notifications", Label: "Notifications", Panel: "Notification settings. Keyboard navigation uses roving focus."},
			{ID: "billing", Label: "Billing", Panel: "Billing settings. Panels are controlled with TabsState."},
		},
		Accordion: []AccordionEntry{
			{ID: "one", Title: "What is gothic?", Body: "A UI layer with server rendering and a compiled client runtime."},
			{ID: "two", Title: "How does state work?", Body: "The App owns the model. Components send typed messages back to Update."},
			{ID: "three", Title: "What is kit?", Body: "Styled components, a theme, and icons built on the headless ui primitives."},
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
	case "/checkbox":
		return "checkbox"
	case "/switch":
		return "switch"
	case "/tabs":
		return "tabs"
	case "/accordion":
		return "accordion"
	case "/combobox":
		return "combobox"
	case "/popover":
		return "popover"
	case "/dialog":
		return "dialog"
	case "/menu":
		return "menu"
	case "/select":
		return "select"
	case "/tooltip":
		return "tooltip"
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
		case "/checkbox":
			m.Page = "checkbox"
		case "/switch":
			m.Page = "switch"
		case "/tabs":
			m.Page = "tabs"
		case "/accordion":
			m.Page = "accordion"
		case "/combobox":
			m.Page = "combobox"
		case "/popover":
			m.Page = "popover"
		case "/dialog":
			m.Page = "dialog"
		case "/menu":
			m.Page = "menu"
		case "/select":
			m.Page = "select"
		case "/tooltip":
			m.Page = "tooltip"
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
	case ui.CheckboxCheckedChanged:
		m.DoneUI, _ = m.DoneUI.Update(msg)
		m.DoneKit, _ = m.DoneKit.Update(msg)
	case ui.SwitchCheckedChanged:
		m.NotifyUI, _ = m.NotifyUI.Update(msg)
		m.NotifyKit, _ = m.NotifyKit.Update(msg)
	case ui.TabsValueChanged:
		m.TabsUI, _ = m.TabsUI.Update(msg)
		m.TabsKit, _ = m.TabsKit.Update(msg)
	case ui.AccordionValueChanged:
		m.AccordionUI, _ = m.AccordionUI.Update(msg)
		m.AccordionKit, _ = m.AccordionKit.Update(msg)
	case ui.ComboboxValueChanged:
		m.FruitUI, _ = m.FruitUI.Update(msg)
		m.FruitKit, _ = m.FruitKit.Update(msg)
	case ui.ComboboxValuesChanged:
		m.FruitsMultiUI, _ = m.FruitsMultiUI.Update(msg)
		m.FruitsMultiKit, _ = m.FruitsMultiKit.Update(msg)
	case ui.PopoverOpenChanged:
		m.PopoverUI, _ = m.PopoverUI.Update(msg)
		m.PopoverKit, _ = m.PopoverKit.Update(msg)
	case ui.DialogOpenChanged:
		m.DialogUI, _ = m.DialogUI.Update(msg)
		m.DialogKit, _ = m.DialogKit.Update(msg)
	case ui.MenuOpenChanged:
		m.MenuUI, _ = m.MenuUI.Update(msg)
		m.MenuKit, _ = m.MenuKit.Update(msg)
	case ui.MenuValueChanged:
		m.MenuUI, _ = m.MenuUI.Update(msg)
		m.MenuKit, _ = m.MenuKit.Update(msg)
	case ui.SelectOpenChanged:
		m.SelectUI, _ = m.SelectUI.Update(msg)
		m.SelectKit, _ = m.SelectKit.Update(msg)
	case ui.SelectValueChanged:
		m.SelectUI, _ = m.SelectUI.Update(msg)
		m.SelectKit, _ = m.SelectKit.Update(msg)
	case ui.TooltipOpenChanged:
		m.TooltipUI, _ = m.TooltipUI.Update(msg)
		m.TooltipKit, _ = m.TooltipKit.Update(msg)
	}
	return m, nil
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("shell")},
		html.Aside(
			html.Attr{attr.Class("sidebar")},
			html.A(
				html.Attr{attr.Class("brand"), attr.Attr("href", "/"), attr.Route()},
				html.Img(html.Attr{attr.Bind("src", model.Wordmark), attr.Attr("alt", "Gothic")}),
				html.Span(html.Attr{attr.Class("brand-book")}, html.Static("book")),
			),
			html.Nav(
				html.Attr{attr.Class("nav")},
				html.A(html.Attr{attr.Class("nav-link"), attr.Attr("href", "/"), attr.Route(), attr.ClassIf(model.Page == "overview", "active")}, html.Static("Overview")),
				html.P(html.Attr{attr.Class("nav-group")}, html.Static("Primitives")),
				html.For(model.Pages, func(page PageEntry, i int) gothic.Component {
					return html.A(
						html.Attr{
							attr.Class("nav-link"),
							attr.Bind("href", page.Path),
							attr.Route(),
							attr.ClassIf(model.Page == page.ID, "active"),
						},
						html.Text(page.Label),
					)
				}),
			),
			html.Div(
				html.Attr{attr.Class("sidebar-footer")},
				html.Button(
					html.Attr{attr.Class("theme-toggle"), attr.Attr("type", "button"), attr.Attr("data-theme-toggle", "")},
					html.Span(html.Attr{attr.Class("theme-label theme-label-dark")}, html.Static("Dark")),
					html.Span(html.Attr{attr.Class("theme-label theme-label-light")}, html.Static("Light")),
				),
			),
		),
		html.Main(
			html.Attr{attr.Class("content")},
			html.Div(
				html.Attr{attr.Class("content-inner")},
				html.If(model.Page == "overview",
					html.Header(
						html.Attr{attr.Class("hero")},
						html.P(html.Attr{attr.Class("eyebrow")}, html.Static("ui + kit")),
						html.H1(nil, html.Static("A headless design system for gothic")),
						html.P(nil, html.Static("Every primitive is shown twice: the headless ui component styled by the demo, and the styled kit component with its built-in theme.")),
					),
				),
				html.If(model.Page == "overview",
					html.Div(
						html.Attr{attr.Class("tiles")},
						html.For(model.Pages, func(page PageEntry, i int) gothic.Component {
							return html.A(
								html.Attr{attr.Class("tile"), attr.Bind("href", page.Path), attr.Route()},
								html.Strong(nil, html.Text(page.Label)),
								html.Span(nil, html.Text(page.Blurb)),
							)
						}),
					),
				),
				html.If(model.Page == "button",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Button"))),
				),
				html.If(model.Page == "button",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Button renders a native button and leaves styling to your CSS.")),
						html.Div(
							html.Attr{attr.Class("row ui-demo")},
							ui.Button(ui.ButtonProps{Attrs: html.Attr{attr.Attr("data-variant", "primary")}, Onclick: IncrementClicked{}}, html.Static("Increment on the server")),
							ui.Button(ui.ButtonProps{Attrs: html.Attr{attr.Attr("data-variant", "secondary")}}, html.Static("Secondary")),
							ui.Button(ui.ButtonProps{Disabled: dom.BoolPtr(true)}, html.Static("Disabled")),
						),
					),
				),
				html.If(model.Page == "button",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Button adds variants, sizes, and focus ring classes from the theme.")),
						html.Div(
							html.Attr{attr.Class("row")},
							kit.Button(kit.ButtonProps{Variant: "primary", Onclick: IncrementClicked{}}, html.Static("Increment on the server")),
							kit.Button(kit.ButtonProps{Variant: "secondary"}, html.Static("Secondary")),
							kit.Button(kit.ButtonProps{Variant: "ghost"}, html.Static("Ghost")),
							kit.Button(kit.ButtonProps{Variant: "danger"}, html.Static("Danger")),
							kit.Button(kit.ButtonProps{Disabled: dom.BoolPtr(true)}, html.Static("Disabled")),
							kit.Button(kit.ButtonProps{Size: "sm"}, html.Static("Small")),
							kit.Button(kit.ButtonProps{Size: "lg"}, html.Static("Large")),
						),
					),
				),
				html.If(model.Page == "button",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Server count:"), html.Static(" "), html.Text(model.Count)),
					html.If(model.Error != "",
						html.P(html.Attr{attr.Class("error")}, html.Text(model.Error)),
					),
				),
				html.If(model.Page == "field",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Field"))),
				),
				html.If(model.Page == "field",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Field connects the label, description, error, and input ids.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Field(
								ui.FieldProps{
									ID:          "name-ui",
									Label:       "Your name",
									Description: dom.Ptr("The label and description are linked by id."),
									Error:       dom.Ptr(model.NameError),
									Invalid:     dom.BoolPtr(model.NameError != ""),
									Required:    dom.BoolPtr(true),
								},
								html.Input(html.Attr{
									attr.Class("field-input"),
									attr.Attr("id", "name-ui"),
									attr.Value(model.Name),
									event.OnInput(func(e gothic.Event) gothic.Msg { return NameChanged{Text: e.TargetValue()} }),
								}),
							),
						),
					),
				),
				html.If(model.Page == "field",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Field applies the theme layout and typography classes.")),
						kit.Field(
							kit.FieldProps{
								ID:          "name-kit",
								Label:       "Your name",
								Description: dom.Ptr("The label and description are linked by id."),
								Error:       dom.Ptr(model.NameError),
								Invalid:     dom.BoolPtr(model.NameError != ""),
								Required:    dom.BoolPtr(true),
							},
							html.Input(html.Attr{
								attr.Class("field-input"),
								attr.Attr("id", "name-kit"),
								attr.Value(model.Name),
								event.OnInput(func(e gothic.Event) gothic.Msg { return NameChanged{Text: e.TargetValue()} }),
							}),
						),
					),
				),
				html.If(model.Page == "checkbox",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Checkbox"))),
				),
				html.If(model.Page == "checkbox",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Checkbox emits CheckboxCheckedChanged from native input change events.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Checkbox(model.DoneUI, ui.CheckboxProps{Name: dom.Ptr("done-ui")}, html.Static("Done")),
						),
					),
				),
				html.If(model.Page == "checkbox",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Checkbox wraps the primitive with the theme checkbox styles.")),
						kit.Checkbox(model.DoneKit, kit.CheckboxProps{Name: dom.Ptr("done-kit")}, html.Static("Done")),
					),
				),
				html.If(model.Page == "checkbox",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui checked: "), html.Text(model.DoneUI.Checked), html.Static(" | kit checked: "), html.Text(model.DoneKit.Checked)),
				),
				html.If(model.Page == "switch",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Switch"))),
				),
				html.If(model.Page == "switch",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Switch renders a role=switch checkbox and emits SwitchCheckedChanged.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Switch(model.NotifyUI, ui.SwitchProps{Name: dom.Ptr("notify-ui")}, html.Static("Notify me")),
						),
					),
				),
				html.If(model.Page == "switch",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Switch adds the theme switch track and thumb.")),
						kit.Switch(model.NotifyKit, kit.SwitchProps{Name: dom.Ptr("notify-kit")}, html.Static("Notify me")),
					),
				),
				html.If(model.Page == "switch",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui checked: "), html.Text(model.NotifyUI.Checked), html.Static(" | kit checked: "), html.Text(model.NotifyKit.Checked)),
				),
				html.If(model.Page == "tabs",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Tabs"))),
				),
				html.If(model.Page == "tabs",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Tabs renders ARIA tabs and uses roving arrow-key navigation.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Tabs(
								model.TabsUI,
								ui.TabsProps{},
								ui.TabsList(
									model.TabsUI,
									ui.TabsListProps{Label: dom.Ptr("Account settings")},
									html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
										return ui.TabsTrigger(
											model.TabsUI,
											ui.TabsTriggerProps{Value: tab.ID},
											html.Text(tab.Label),
										)
									}),
								),
								html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
									return ui.TabsPanel(
										model.TabsUI,
										ui.TabsPanelProps{Value: tab.ID},
										html.Text(tab.Panel),
									)
								}),
							),
						),
					),
				),
				html.If(model.Page == "tabs",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Tabs adds the theme tab list, trigger, and panel classes.")),
						kit.Tabs(
							model.TabsKit,
							kit.TabsProps{},
							kit.TabsList(
								model.TabsKit,
								kit.TabsListProps{Label: dom.Ptr("Account settings")},
								html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
									return kit.TabsTrigger(
										model.TabsKit,
										kit.TabsTriggerProps{Value: tab.ID},
										html.Text(tab.Label),
									)
								}),
							),
							html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
								return kit.TabsPanel(
									model.TabsKit,
									kit.TabsPanelProps{Value: tab.ID},
									html.Text(tab.Panel),
								)
							}),
						),
					),
				),
				html.If(model.Page == "tabs",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui active: "), html.Text(model.TabsUI.Value), html.Static(" | kit active: "), html.Text(model.TabsKit.Value)),
				),
				html.If(model.Page == "accordion",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Accordion"))),
				),
				html.If(model.Page == "accordion",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Accordion toggles panels from AccordionState.Value.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Accordion(
								model.AccordionUI,
								ui.AccordionProps{},
								html.For(model.Accordion, func(item AccordionEntry, i int) gothic.Component {
									return ui.AccordionItem(
										model.AccordionUI,
										ui.AccordionItemProps{Value: item.ID},
										ui.AccordionTrigger(
											model.AccordionUI,
											ui.AccordionTriggerProps{Value: item.ID},
											html.Text(item.Title),
										),
										ui.AccordionPanel(
											model.AccordionUI,
											ui.AccordionPanelProps{Value: item.ID},
											html.Text(item.Body),
										),
									)
								}),
							),
						),
					),
				),
				html.If(model.Page == "accordion",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Accordion adds the theme card and divider styles.")),
						kit.Accordion(
							model.AccordionKit,
							kit.AccordionProps{},
							html.For(model.Accordion, func(item AccordionEntry, i int) gothic.Component {
								return kit.AccordionItem(
									model.AccordionKit,
									kit.AccordionItemProps{Value: item.ID},
									kit.AccordionTrigger(
										model.AccordionKit,
										kit.AccordionTriggerProps{Value: item.ID},
										html.Text(item.Title),
									),
									kit.AccordionPanel(
										model.AccordionKit,
										kit.AccordionPanelProps{Value: item.ID},
										html.Text(item.Body),
									),
								)
							}),
						),
					),
				),
				html.If(model.Page == "accordion",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui open: "), html.Text(model.AccordionUI.Value), html.Static(" | kit open: "), html.Text(model.AccordionKit.Value)),
				),
				html.If(model.Page == "combobox",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Combobox"))),
				),
				html.If(model.Page == "combobox",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Combobox keeps transient query, open, and highlight state in its component model.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Combobox(model.FruitUI, ui.ComboboxProps{
								Items:       model.Fruits,
								FieldLabel:  dom.Ptr("Fruit"),
								Placeholder: dom.Ptr("Pick a fruit"),
								Name:        dom.Ptr("fruit-ui"),
								Clearable:   dom.BoolPtr(true),
								ClearLabel:  dom.Ptr("Clear fruit"),
							}),
						),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Combobox(model.FruitsMultiUI, ui.ComboboxProps{
								Items:       model.Fruits,
								FieldLabel:  dom.Ptr("Favourite fruits"),
								Multiple:    dom.BoolPtr(true),
								Placeholder: dom.Ptr("Pick several fruits"),
								Name:        dom.Ptr("fruits-ui"),
								Clearable:   dom.BoolPtr(true),
								ClearLabel:  dom.Ptr("Clear fruits"),
							}),
						),
					),
				),
				html.If(model.Page == "combobox",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Combobox applies the theme spacing, borders, and text colors.")),
						kit.Combobox(model.FruitKit, kit.ComboboxProps{
							Items:       model.Fruits,
							FieldLabel:  dom.Ptr("Fruit"),
							Placeholder: dom.Ptr("Pick a fruit"),
							Name:        dom.Ptr("fruit-kit"),
							Clearable:   dom.BoolPtr(true),
							ClearLabel:  dom.Ptr("Clear fruit"),
						}),
						kit.Combobox(model.FruitsMultiKit, kit.ComboboxProps{
							Items:       model.Fruits,
							FieldLabel:  dom.Ptr("Favourite fruits"),
							Multiple:    dom.BoolPtr(true),
							Placeholder: dom.Ptr("Pick several fruits"),
							Name:        dom.Ptr("fruits-kit"),
							Clearable:   dom.BoolPtr(true),
							ClearLabel:  dom.Ptr("Clear fruits"),
						}),
					),
				),
				html.If(model.Page == "combobox",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui fruit: "), html.Text(model.FruitUI.Value), html.Static(" | kit fruit: "), html.Text(model.FruitKit.Value)),
				),
				html.If(model.Page == "popover",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Popover"))),
				),
				html.If(model.Page == "popover",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Popover uses the native Popover API with CSS anchor positioning.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Popover(
								model.PopoverUI,
								ui.PopoverProps{},
								ui.PopoverTrigger(model.PopoverUI, ui.PopoverTriggerProps{}, html.Static("Show popover")),
								ui.PopoverContent(
									model.PopoverUI,
									ui.PopoverContentProps{},
									html.Strong(nil, html.Static("Headless popover")),
									html.P(nil, html.Static("Anchored content with light dismiss.")),
								),
							),
						),
					),
				),
				html.If(model.Page == "popover",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Popover adds theme surfaces, borders, and shadows.")),
						kit.Popover(
							model.PopoverKit,
							kit.PopoverProps{},
							kit.PopoverTrigger(model.PopoverKit, kit.PopoverTriggerProps{}, html.Static("Show popover")),
							kit.PopoverContent(
								model.PopoverKit,
								kit.PopoverContentProps{},
								html.Strong(nil, html.Static("Styled popover")),
								html.P(nil, html.Static("Anchored content with theme styles.")),
							),
						),
					),
				),
				html.If(model.Page == "popover",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui open: "), html.Text(model.PopoverUI.Open), html.Static(" | kit open: "), html.Text(model.PopoverKit.Open)),
				),
				html.If(model.Page == "dialog",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Dialog"))),
				),
				html.If(model.Page == "dialog",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Dialog opens a native modal dialog and closes on cancel or light dismiss.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Dialog(
								model.DialogUI,
								ui.DialogProps{},
								ui.DialogTrigger(model.DialogUI, ui.DialogTriggerProps{}, html.Static("Open dialog")),
								ui.DialogPanel(
									model.DialogUI,
									ui.DialogPanelProps{},
									ui.DialogTitle(model.DialogUI, ui.DialogTitleProps{}, html.Static("Headless dialog")),
									ui.DialogDescription(model.DialogUI, ui.DialogDescriptionProps{}, html.Static("Native dialog element controlled by DialogState.")),
									ui.DialogClose(model.DialogUI, ui.DialogCloseProps{}, html.Static("Close")),
								),
							),
						),
					),
				),
				html.If(model.Page == "dialog",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Dialog styles the panel, backdrop, title, and close button.")),
						kit.Dialog(
							model.DialogKit,
							kit.DialogProps{},
							kit.DialogTrigger(model.DialogKit, kit.DialogTriggerProps{}, html.Static("Open dialog")),
							kit.DialogPanel(
								model.DialogKit,
								kit.DialogPanelProps{},
								kit.DialogTitle(model.DialogKit, kit.DialogTitleProps{}, html.Static("Styled dialog")),
								kit.DialogDescription(model.DialogKit, kit.DialogDescriptionProps{}, html.Static("Native dialog element with theme styles.")),
								kit.DialogClose(model.DialogKit, kit.DialogCloseProps{}, html.Static("Close")),
							),
						),
					),
				),
				html.If(model.Page == "dialog",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui open: "), html.Text(model.DialogUI.Open), html.Static(" | kit open: "), html.Text(model.DialogKit.Open)),
				),
				html.If(model.Page == "menu",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Menu"))),
				),
				html.If(model.Page == "menu",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Menu renders a popup menu with roving menuitem focus.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Menu(
								model.MenuUI,
								ui.MenuProps{},
								ui.MenuTrigger(model.MenuUI, ui.MenuTriggerProps{}, html.Static("Actions")),
								ui.MenuPopup(
									model.MenuUI,
									ui.MenuPopupProps{},
									ui.MenuItem(model.MenuUI, ui.MenuItemProps{Value: "copy"}, html.Static("Copy")),
									ui.MenuItem(model.MenuUI, ui.MenuItemProps{Value: "paste"}, html.Static("Paste")),
									ui.MenuItem(model.MenuUI, ui.MenuItemProps{Value: "delete"}, html.Static("Delete")),
								),
							),
						),
					),
				),
				html.If(model.Page == "menu",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Menu adds theme spacing, hover states, and surface colors.")),
						kit.Menu(
							model.MenuKit,
							kit.MenuProps{},
							kit.MenuTrigger(model.MenuKit, kit.MenuTriggerProps{}, html.Static("Actions")),
							kit.MenuPopup(
								model.MenuKit,
								kit.MenuPopupProps{},
								kit.MenuItem(model.MenuKit, kit.MenuItemProps{Value: "copy"}, html.Static("Copy")),
								kit.MenuItem(model.MenuKit, kit.MenuItemProps{Value: "paste"}, html.Static("Paste")),
								kit.MenuItem(model.MenuKit, kit.MenuItemProps{Value: "delete"}, html.Static("Delete")),
							),
						),
					),
				),
				html.If(model.Page == "menu",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui value: "), html.Text(model.MenuUI.Value), html.Static(" | kit value: "), html.Text(model.MenuKit.Value)),
				),
				html.If(model.Page == "select",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Select"))),
				),
				html.If(model.Page == "select",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Select renders a popup listbox with roving option focus.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Select(
								model.SelectUI,
								ui.SelectProps{},
								ui.SelectTrigger(model.SelectUI, ui.SelectTriggerProps{}, ui.SelectValue(model.SelectUI, ui.SelectValueProps{}, html.Static("Choose fruit"))),
								ui.SelectPopup(
									model.SelectUI,
									ui.SelectPopupProps{},
									html.For(model.Fruits, func(item ui.ComboboxItem, i int) gothic.Component {
										return ui.SelectOption(model.SelectUI, ui.SelectOptionProps{Value: item.Value}, html.Text(item.Label))
									}),
								),
							),
						),
					),
				),
				html.If(model.Page == "select",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Select adds the theme chevron icon and option states.")),
						kit.Select(
							model.SelectKit,
							kit.SelectProps{},
							kit.SelectTrigger(model.SelectKit, kit.SelectTriggerProps{}, kit.SelectValue(model.SelectKit, kit.SelectValueProps{}, html.Static("Choose fruit"))),
							kit.SelectPopup(
								model.SelectKit,
								kit.SelectPopupProps{},
								html.For(model.Fruits, func(item ui.ComboboxItem, i int) gothic.Component {
									return kit.SelectOption(model.SelectKit, kit.SelectOptionProps{Value: item.Value}, html.Text(item.Label))
								}),
							),
						),
					),
				),
				html.If(model.Page == "select",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui value: "), html.Text(model.SelectUI.Value), html.Static(" | kit value: "), html.Text(model.SelectKit.Value)),
				),
				html.If(model.Page == "tooltip",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Tooltip"))),
				),
				html.If(model.Page == "tooltip",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "headless")},
						html.H2(nil, html.Static("Headless ui")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("ui.Tooltip opens on hover and focus and closes on blur or escape.")),
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Tooltip(
								model.TooltipUI,
								ui.TooltipProps{},
								ui.TooltipTrigger(model.TooltipUI, ui.TooltipTriggerProps{}, html.Static("Hover or focus me")),
								ui.TooltipContent(model.TooltipUI, ui.TooltipContentProps{}, html.Static("Headless tooltip content")),
							),
						),
					),
				),
				html.If(model.Page == "tooltip",
					html.Section(
						html.Attr{attr.Class("demo"), attr.Attr("data-example", "kit")},
						html.H2(nil, html.Static("Styled kit")),
						html.P(html.Attr{attr.Class("demo-note")}, html.Static("kit.Tooltip adds the theme tooltip surface and typography.")),
						kit.Tooltip(
							model.TooltipKit,
							kit.TooltipProps{},
							kit.TooltipTrigger(model.TooltipKit, kit.TooltipTriggerProps{}, html.Static("Hover or focus me")),
							kit.TooltipContent(model.TooltipKit, kit.TooltipContentProps{}, html.Static("Styled tooltip content")),
						),
					),
				),
				html.If(model.Page == "tooltip",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("ui open: "), html.Text(model.TooltipUI.Open), html.Static(" | kit open: "), html.Text(model.TooltipKit.Open)),
				),
				html.If(model.Page == "notfound",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("404")), html.H1(nil, html.Static("Not found"))),
				),
				html.If(model.Page == "notfound",
					html.P(nil, html.Static("No page matches "), html.Text(model.Path), html.Static(".")),
				),
			),
		),
	)
}
