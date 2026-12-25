package main

//gothic:components github.com/metruzanca/gothic/ui

import (
	"context"
	"strings"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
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
	Done           ui.CheckboxState
	Notify         ui.SwitchState
	Tabs           []TabEntry
	TabsState      ui.TabsState
	Accordion      []AccordionEntry
	AccordionState ui.AccordionState
	Fruits         []ui.ComboboxItem
	Fruit          ui.ComboboxState
	FruitsMulti    ui.ComboboxState
	Popover        ui.PopoverState
	Dialog         ui.DialogState
	Menu           ui.MenuState
	Select         ui.SelectState
	Tooltip        ui.TooltipState
	Code           map[string]string
	CodeOpen       map[string]bool
	InputValue     string
	FormName       string
	FormEmail      string
	FormNameError  string
	FormEmailError string
	FormSubmitted  bool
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
type CodeToggled struct{ ID string }
type InputChanged struct{ Text string }
type FormNameChanged struct{ Text string }
type FormEmailChanged struct{ Text string }
type FormSubmitted struct{}

type CodeBlockProps struct {
	ID   string
	Code string
	Open bool
}

func CodeBlock(props CodeBlockProps) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Class("code-panel"),
			attr.Bind("data-open", dom.If(props.Open, "true", "false")),
		},
		html.Pre(
			html.Attr{
				attr.Class("code-pre"),
				attr.Bind("id", "code-"+props.ID),
			},
			html.Code(nil, html.Text(props.Code)),
		),
		html.Div(
			html.Attr{attr.Class("code-footer")},
			html.Button(
				html.Attr{
					attr.Class("code-toggle"),
					attr.Attr("type", "button"),
					attr.Bind("aria-expanded", dom.If(props.Open, "true", "false")),
					attr.Bind("aria-controls", "code-"+props.ID),
					event.OnClick(CodeToggled{ID: props.ID}),
				},
				html.If(props.Open, html.Static("Hide code"), html.Static("Show code")),
			),
		),
	)
}

type Procedures interface {
	gothic.RPCService
	Increment(ctx context.Context) (int, error)
}

func pages() []PageEntry {
	return []PageEntry{
		{ID: "button", Path: "/button", Label: "Button", Blurb: "Native buttons with app-owned actions."},
		{ID: "field", Path: "/field", Label: "Field", Blurb: "Labels, descriptions, errors, and controls."},
		{ID: "input", Path: "/input", Label: "Input", Blurb: "Text inputs with native states and ARIA wiring."},
		{ID: "form", Path: "/form", Label: "Form", Blurb: "Accessible forms with submit messages and validation."},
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
		Done:           ui.NewCheckboxState("done"),
		Notify:         ui.NewSwitchState("notify"),
		TabsState:      ui.TabsState{ID: "settings", Value: "profile"},
		AccordionState: ui.AccordionState{ID: "faq", Value: "one"},
		Fruit:          ui.ComboboxState{ID: "fruit", Value: "banana"},
		FruitsMulti:    ui.ComboboxState{ID: "fruits-multi", Values: []string{"apple", "fig"}},
		Popover:        ui.NewPopoverState("popover"),
		Dialog:         ui.NewDialogState("dialog"),
		Menu:           ui.NewMenuState("menu"),
		Select:         ui.SelectState{ID: "select", Value: "banana"},
		Tooltip:        ui.NewTooltipState("tooltip"),
		Code:           exampleCode(),
		CodeOpen:       map[string]bool{},
		InputValue:     "ada@example.com",
		FormName:       "Ada",
		FormEmail:      "ada@example.com",
		Tabs: []TabEntry{
			{ID: "profile", Label: "Profile", Panel: "Profile settings. The App owns the active tab."},
			{ID: "notifications", Label: "Notifications", Panel: "Notification settings. Keyboard navigation uses roving focus."},
			{ID: "billing", Label: "Billing", Panel: "Billing settings. Panels are controlled with TabsState."},
		},
		Accordion: []AccordionEntry{
			{ID: "one", Title: "What is gothic?", Body: "A UI layer with server rendering and a compiled client runtime."},
			{ID: "two", Title: "How does state work?", Body: "The App owns the model. Components send typed messages back to Update."},
			{ID: "three", Title: "How are primitives styled?", Body: "The headless ui package ships markup and behavior. The app styles data-part and data attributes."},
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

func exampleCode() map[string]string {
	return map[string]string{
		"button": `ui.Button(
	ui.ButtonProps{
		Attrs:   html.Attr{attr.Attr("data-variant", "primary")},
		Onclick: IncrementClicked{},
	},
	html.Static("Increment on the server"),
)`,
		"field": `ui.Field(
	ui.FieldProps{
		ID:          "name",
		Label:       "Your name",
		Description: dom.Ptr("The label and description are linked by id."),
		Error:       dom.Ptr(model.NameError),
		Invalid:     dom.BoolPtr(model.NameError != ""),
		Required:    dom.BoolPtr(true),
	},
	ui.Input(ui.InputProps{
		ID:          "name",
		Name:        dom.Ptr("name"),
		Value:       dom.Ptr(model.Name),
		Invalid:     dom.BoolPtr(model.NameError != ""),
		Required:    dom.BoolPtr(true),
		DescribedBy: dom.Ptr("name-description name-error"),
		Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
			return NameChanged{Text: e.TargetValue()}
		})},
	}),
)`,
		"input": `ui.Input(ui.InputProps{
	ID:          "input-email",
	Name:        dom.Ptr("email"),
	Type:        dom.Ptr("email"),
	Value:       dom.Ptr(model.InputValue),
	Placeholder: dom.Ptr("you@example.com"),
	Autocomplete: dom.Ptr("email"),
	Required:    dom.BoolPtr(true),
	DescribedBy: dom.Ptr("input-email-description"),
	Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
		return InputChanged{Text: e.TargetValue()}
	})},
})`,
		"form": `ui.Form(
	ui.FormProps{OnSubmit: FormSubmitted{}},
	ui.Field(
		ui.FieldProps{
			ID:       "form-name",
			Label:    "Name",
			Error:    dom.Ptr(model.FormNameError),
			Invalid:  dom.BoolPtr(model.FormNameError != ""),
			Required: dom.BoolPtr(true),
		},
		ui.Input(ui.InputProps{
			ID:          "form-name",
			Name:        dom.Ptr("name"),
			Value:       dom.Ptr(model.FormName),
			Required:    dom.BoolPtr(true),
			Invalid:     dom.BoolPtr(model.FormNameError != ""),
			DescribedBy: dom.Ptr("form-name-error"),
			Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
				return FormNameChanged{Text: e.TargetValue()}
			})},
		}),
	),
	ui.Button(ui.ButtonProps{Type: dom.Ptr("submit")}, html.Static("Submit")),
)`,
		"checkbox": `ui.Checkbox(
	model.Done,
	ui.CheckboxProps{Name: dom.Ptr("done")},
	html.Static("Done"),
)`,
		"switch": `ui.Switch(
	model.Notify,
	ui.SwitchProps{Name: dom.Ptr("notify")},
	html.Static("Notify me"),
)`,
		"tabs": `ui.Tabs(
	model.TabsState,
	ui.TabsProps{},
	ui.TabsList(
		model.TabsState,
		ui.TabsListProps{Label: dom.Ptr("Account settings")},
		html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
			return ui.TabsTrigger(model.TabsState, ui.TabsTriggerProps{Value: tab.ID}, html.Text(tab.Label))
		}),
	),
	html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
		return ui.TabsPanel(model.TabsState, ui.TabsPanelProps{Value: tab.ID}, html.Text(tab.Panel))
	}),
)`,
		"accordion": `ui.Accordion(
	model.AccordionState,
	ui.AccordionProps{},
	html.For(model.Accordion, func(item AccordionEntry, i int) gothic.Component {
		return ui.AccordionItem(
			model.AccordionState,
			ui.AccordionItemProps{Value: item.ID},
			ui.AccordionTrigger(model.AccordionState, ui.AccordionTriggerProps{Value: item.ID}, html.Text(item.Title)),
			ui.AccordionPanel(model.AccordionState, ui.AccordionPanelProps{Value: item.ID}, html.Text(item.Body)),
		)
	}),
)`,
		"combobox-single": `ui.Combobox(
	model.Fruit,
	ui.ComboboxProps{
		Items:       model.Fruits,
		FieldLabel:  dom.Ptr("Fruit"),
		Placeholder: dom.Ptr("Pick a fruit"),
		Name:        dom.Ptr("fruit"),
		Clearable:   dom.BoolPtr(true),
		ClearLabel:  dom.Ptr("Clear fruit"),
	},
)`,
		"combobox-multiple": `ui.Combobox(
	model.FruitsMulti,
	ui.ComboboxProps{
		Items:       model.Fruits,
		FieldLabel:  dom.Ptr("Favourite fruits"),
		Multiple:    dom.BoolPtr(true),
		Placeholder: dom.Ptr("Pick several fruits"),
		Name:        dom.Ptr("fruits"),
		Clearable:   dom.BoolPtr(true),
		ClearLabel:  dom.Ptr("Clear fruits"),
	},
)`,
		"popover": `ui.Popover(
	model.Popover,
	ui.PopoverProps{},
	ui.PopoverTrigger(model.Popover, ui.PopoverTriggerProps{}, html.Static("Show popover")),
	ui.PopoverContent(
		model.Popover,
		ui.PopoverContentProps{},
		html.Strong(nil, html.Static("Popover")),
		html.P(nil, html.Static("Anchored content with light dismiss.")),
	),
)`,
		"dialog": `ui.Dialog(
	model.Dialog,
	ui.DialogProps{},
	ui.DialogTrigger(model.Dialog, ui.DialogTriggerProps{}, html.Static("Open dialog")),
	ui.DialogPanel(
		model.Dialog,
		ui.DialogPanelProps{},
		ui.DialogTitle(model.Dialog, ui.DialogTitleProps{}, html.Static("Dialog")),
		ui.DialogDescription(model.Dialog, ui.DialogDescriptionProps{}, html.Static("Native dialog element controlled by DialogState.")),
		ui.DialogClose(model.Dialog, ui.DialogCloseProps{}, html.Static("Close")),
	),
)`,
		"menu": `ui.Menu(
	model.Menu,
	ui.MenuProps{},
	ui.MenuTrigger(model.Menu, ui.MenuTriggerProps{}, html.Static("Actions")),
	ui.MenuPopup(
		model.Menu,
		ui.MenuPopupProps{},
		ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "copy"}, html.Static("Copy")),
		ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "paste"}, html.Static("Paste")),
		ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "delete"}, html.Static("Delete")),
	),
)`,
		"select": `ui.Select(
	model.Select,
	ui.SelectProps{},
	ui.SelectTrigger(
		model.Select,
		ui.SelectTriggerProps{},
		ui.SelectValue(model.Select, ui.SelectValueProps{}, html.Static("Choose fruit")),
	),
	ui.SelectPopup(
		model.Select,
		ui.SelectPopupProps{},
		html.For(model.Fruits, func(item ui.ComboboxItem, i int) gothic.Component {
			return ui.SelectOption(model.Select, ui.SelectOptionProps{Value: item.Value}, html.Text(item.Label))
		}),
	),
)`,
		"tooltip": `ui.Tooltip(
	model.Tooltip,
	ui.TooltipProps{},
	ui.TooltipTrigger(model.Tooltip, ui.TooltipTriggerProps{}, html.Static("Hover or focus me")),
	ui.TooltipContent(model.Tooltip, ui.TooltipContentProps{}, html.Static("Tooltip content")),
)`,
	}
}

func pageForPath(path string) string {
	switch path {
	case "/":
		return "overview"
	case "/button":
		return "button"
	case "/field":
		return "field"
	case "/input":
		return "input"
	case "/form":
		return "form"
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
		case "/input":
			m.Page = "input"
		case "/form":
			m.Page = "form"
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
		m.Done, _ = m.Done.Update(msg)
	case ui.SwitchCheckedChanged:
		m.Notify, _ = m.Notify.Update(msg)
	case ui.TabsValueChanged:
		m.TabsState, _ = m.TabsState.Update(msg)
	case ui.AccordionValueChanged:
		m.AccordionState, _ = m.AccordionState.Update(msg)
	case ui.ComboboxValueChanged:
		m.Fruit, _ = m.Fruit.Update(msg)
	case ui.ComboboxValuesChanged:
		m.FruitsMulti, _ = m.FruitsMulti.Update(msg)
	case ui.PopoverOpenChanged:
		m.Popover, _ = m.Popover.Update(msg)
	case ui.DialogOpenChanged:
		m.Dialog, _ = m.Dialog.Update(msg)
	case ui.MenuOpenChanged:
		m.Menu, _ = m.Menu.Update(msg)
	case ui.MenuValueChanged:
		m.Menu, _ = m.Menu.Update(msg)
	case ui.SelectOpenChanged:
		m.Select, _ = m.Select.Update(msg)
	case ui.SelectValueChanged:
		m.Select, _ = m.Select.Update(msg)
	case ui.TooltipOpenChanged:
		m.Tooltip, _ = m.Tooltip.Update(msg)
	case CodeToggled:
		if m.CodeOpen == nil {
			m.CodeOpen = map[string]bool{}
		}
		m.CodeOpen[msg.ID] = !m.CodeOpen[msg.ID]
	case InputChanged:
		m.InputValue = msg.Text
	case FormNameChanged:
		m.FormName = msg.Text
		m.FormNameError = ""
		m.FormSubmitted = false
	case FormEmailChanged:
		m.FormEmail = msg.Text
		m.FormEmailError = ""
		m.FormSubmitted = false
	case FormSubmitted:
		m.FormSubmitted = false
		m.FormNameError = ""
		m.FormEmailError = ""
		if strings.TrimSpace(m.FormName) == "" {
			m.FormNameError = "Enter your name."
		}
		email := strings.TrimSpace(m.FormEmail)
		if email == "" || !strings.Contains(email, "@") {
			m.FormEmailError = "Enter a valid email."
		}
		if m.FormNameError == "" && m.FormEmailError == "" {
			m.FormSubmitted = true
		}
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
						html.P(html.Attr{attr.Class("eyebrow")}, html.Static("headless ui")),
						html.H1(nil, html.Static("A headless design system for gothic")),
						html.P(nil, html.Static("Primitives ship markup and behavior. The demo stylesheet styles them through data-part and data attributes.")),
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
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("row ui-demo")},
							ui.Button(ui.ButtonProps{Attrs: html.Attr{attr.Attr("data-variant", "primary")}, Onclick: IncrementClicked{}}, html.Static("Increment on the server")),
							ui.Button(ui.ButtonProps{Attrs: html.Attr{attr.Attr("data-variant", "secondary")}}, html.Static("Secondary")),
							ui.Button(ui.ButtonProps{Disabled: dom.BoolPtr(true)}, html.Static("Disabled")),
						),
						CodeBlock(CodeBlockProps{ID: "button", Code: model.Code["button"], Open: model.CodeOpen["button"]}),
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
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Field(
								ui.FieldProps{
									ID:          "name",
									Label:       "Your name",
									Description: dom.Ptr("The label and description are linked by id."),
									Error:       dom.Ptr(model.NameError),
									Invalid:     dom.BoolPtr(model.NameError != ""),
									Required:    dom.BoolPtr(true),
								},
								ui.Input(ui.InputProps{
									ID:          "name",
									Name:        dom.Ptr("name"),
									Value:       dom.Ptr(model.Name),
									Invalid:     dom.BoolPtr(model.NameError != ""),
									Required:    dom.BoolPtr(true),
									DescribedBy: dom.Ptr("name-description name-error"),
									Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
										return NameChanged{Text: e.TargetValue()}
									})},
								}),
							),
						),
						CodeBlock(CodeBlockProps{ID: "field", Code: model.Code["field"], Open: model.CodeOpen["field"]}),
					),
				),
				html.If(model.Page == "input",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Input"))),
				),
				html.If(model.Page == "input",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Field(
								ui.FieldProps{
									ID:          "input-email",
									Label:       "Email",
									Description: dom.Ptr("Controlled with Value and event.OnInput."),
									Required:    dom.BoolPtr(true),
								},
								ui.Input(ui.InputProps{
									ID:           "input-email",
									Name:         dom.Ptr("email"),
									Type:         dom.Ptr("email"),
									Value:        dom.Ptr(model.InputValue),
									Placeholder:  dom.Ptr("you@example.com"),
									Autocomplete: dom.Ptr("email"),
									Required:     dom.BoolPtr(true),
									DescribedBy:  dom.Ptr("input-email-description"),
									Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
										return InputChanged{Text: e.TargetValue()}
									})},
								}),
							),
							html.Div(
								html.Attr{attr.Class("row")},
								ui.Input(ui.InputProps{
									ID:       "input-disabled",
									Name:     dom.Ptr("disabled"),
									Value:    dom.Ptr("Disabled"),
									Disabled: dom.BoolPtr(true),
								}),
								ui.Input(ui.InputProps{
									ID:      "input-invalid",
									Name:    dom.Ptr("invalid"),
									Value:   dom.Ptr("Invalid"),
									Invalid: dom.BoolPtr(true),
								}),
							),
						),
						CodeBlock(CodeBlockProps{ID: "input", Code: model.Code["input"], Open: model.CodeOpen["input"]}),
					),
				),
				html.If(model.Page == "input",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Value: "), html.Text(model.InputValue)),
				),
				html.If(model.Page == "form",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Form"))),
				),
				html.If(model.Page == "form",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Form(
								ui.FormProps{OnSubmit: FormSubmitted{}},
								ui.Field(
									ui.FieldProps{
										ID:       "form-name",
										Label:    "Name",
										Error:    dom.Ptr(model.FormNameError),
										Invalid:  dom.BoolPtr(model.FormNameError != ""),
										Required: dom.BoolPtr(true),
									},
									ui.Input(ui.InputProps{
										ID:          "form-name",
										Name:        dom.Ptr("name"),
										Value:       dom.Ptr(model.FormName),
										Invalid:     dom.BoolPtr(model.FormNameError != ""),
										Required:    dom.BoolPtr(true),
										DescribedBy: dom.Ptr("form-name-error"),
										Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
											return FormNameChanged{Text: e.TargetValue()}
										})},
									}),
								),
								ui.Field(
									ui.FieldProps{
										ID:       "form-email",
										Label:    "Email",
										Error:    dom.Ptr(model.FormEmailError),
										Invalid:  dom.BoolPtr(model.FormEmailError != ""),
										Required: dom.BoolPtr(true),
									},
									ui.Input(ui.InputProps{
										ID:          "form-email",
										Name:        dom.Ptr("email"),
										Type:        dom.Ptr("email"),
										Value:       dom.Ptr(model.FormEmail),
										Invalid:     dom.BoolPtr(model.FormEmailError != ""),
										Required:    dom.BoolPtr(true),
										DescribedBy: dom.Ptr("form-email-error"),
										Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
											return FormEmailChanged{Text: e.TargetValue()}
										})},
									}),
								),
								ui.Button(ui.ButtonProps{Type: dom.Ptr("submit")}, html.Static("Submit")),
							),
						),
						CodeBlock(CodeBlockProps{ID: "form", Code: model.Code["form"], Open: model.CodeOpen["form"]}),
					),
				),
				html.If(model.Page == "form",
					html.If(model.FormSubmitted,
						html.P(html.Attr{attr.Class("server-count")}, html.Static("Submitted.")),
					),
				),
				html.If(model.Page == "checkbox",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Checkbox"))),
				),
				html.If(model.Page == "checkbox",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Checkbox(model.Done, ui.CheckboxProps{Name: dom.Ptr("done")}, html.Static("Done")),
						),
						CodeBlock(CodeBlockProps{ID: "checkbox", Code: model.Code["checkbox"], Open: model.CodeOpen["checkbox"]}),
					),
				),
				html.If(model.Page == "checkbox",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Checked: "), html.Text(model.Done.Checked)),
				),
				html.If(model.Page == "switch",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Switch"))),
				),
				html.If(model.Page == "switch",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Switch(model.Notify, ui.SwitchProps{Name: dom.Ptr("notify")}, html.Static("Notify me")),
						),
						CodeBlock(CodeBlockProps{ID: "switch", Code: model.Code["switch"], Open: model.CodeOpen["switch"]}),
					),
				),
				html.If(model.Page == "switch",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Checked: "), html.Text(model.Notify.Checked)),
				),
				html.If(model.Page == "tabs",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Tabs"))),
				),
				html.If(model.Page == "tabs",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Tabs(
								model.TabsState,
								ui.TabsProps{},
								ui.TabsList(
									model.TabsState,
									ui.TabsListProps{Label: dom.Ptr("Account settings")},
									html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
										return ui.TabsTrigger(
											model.TabsState,
											ui.TabsTriggerProps{Value: tab.ID},
											html.Text(tab.Label),
										)
									}),
								),
								html.For(model.Tabs, func(tab TabEntry, i int) gothic.Component {
									return ui.TabsPanel(
										model.TabsState,
										ui.TabsPanelProps{Value: tab.ID},
										html.Text(tab.Panel),
									)
								}),
							),
						),
						CodeBlock(CodeBlockProps{ID: "tabs", Code: model.Code["tabs"], Open: model.CodeOpen["tabs"]}),
					),
				),
				html.If(model.Page == "tabs",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Active: "), html.Text(model.TabsState.Value)),
				),
				html.If(model.Page == "accordion",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Accordion"))),
				),
				html.If(model.Page == "accordion",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Accordion(
								model.AccordionState,
								ui.AccordionProps{},
								html.For(model.Accordion, func(item AccordionEntry, i int) gothic.Component {
									return ui.AccordionItem(
										model.AccordionState,
										ui.AccordionItemProps{Value: item.ID},
										ui.AccordionTrigger(
											model.AccordionState,
											ui.AccordionTriggerProps{Value: item.ID},
											html.Text(item.Title),
										),
										ui.AccordionPanel(
											model.AccordionState,
											ui.AccordionPanelProps{Value: item.ID},
											html.Text(item.Body),
										),
									)
								}),
							),
						),
						CodeBlock(CodeBlockProps{ID: "accordion", Code: model.Code["accordion"], Open: model.CodeOpen["accordion"]}),
					),
				),
				html.If(model.Page == "accordion",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Open: "), html.Text(model.AccordionState.Value)),
				),
				html.If(model.Page == "combobox",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Combobox"))),
				),
				html.If(model.Page == "combobox",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							html.H2(nil, html.Static("Single select")),
							ui.Combobox(model.Fruit, ui.ComboboxProps{
								Items:       model.Fruits,
								FieldLabel:  dom.Ptr("Fruit"),
								Placeholder: dom.Ptr("Pick a fruit"),
								Name:        dom.Ptr("fruit"),
								Clearable:   dom.BoolPtr(true),
								ClearLabel:  dom.Ptr("Clear fruit"),
							}),
						),
						CodeBlock(CodeBlockProps{ID: "combobox-single", Code: model.Code["combobox-single"], Open: model.CodeOpen["combobox-single"]}),
					),
				),
				html.If(model.Page == "combobox",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							html.H2(nil, html.Static("Multiple select")),
							ui.Combobox(model.FruitsMulti, ui.ComboboxProps{
								Items:       model.Fruits,
								FieldLabel:  dom.Ptr("Favourite fruits"),
								Multiple:    dom.BoolPtr(true),
								Placeholder: dom.Ptr("Pick several fruits"),
								Name:        dom.Ptr("fruits"),
								Clearable:   dom.BoolPtr(true),
								ClearLabel:  dom.Ptr("Clear fruits"),
							}),
						),
						CodeBlock(CodeBlockProps{ID: "combobox-multiple", Code: model.Code["combobox-multiple"], Open: model.CodeOpen["combobox-multiple"]}),
					),
				),
				html.If(model.Page == "combobox",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Selected: "), html.Text(model.Fruit.Value)),
				),
				html.If(model.Page == "popover",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Popover"))),
				),
				html.If(model.Page == "popover",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Popover(
								model.Popover,
								ui.PopoverProps{},
								ui.PopoverTrigger(model.Popover, ui.PopoverTriggerProps{}, html.Static("Show popover")),
								ui.PopoverContent(
									model.Popover,
									ui.PopoverContentProps{},
									html.Strong(nil, html.Static("Popover")),
									html.P(nil, html.Static("Anchored content with light dismiss.")),
								),
							),
						),
						CodeBlock(CodeBlockProps{ID: "popover", Code: model.Code["popover"], Open: model.CodeOpen["popover"]}),
					),
				),
				html.If(model.Page == "popover",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Open: "), html.Text(model.Popover.Open)),
				),
				html.If(model.Page == "dialog",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Dialog"))),
				),
				html.If(model.Page == "dialog",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Dialog(
								model.Dialog,
								ui.DialogProps{},
								ui.DialogTrigger(model.Dialog, ui.DialogTriggerProps{}, html.Static("Open dialog")),
								ui.DialogPanel(
									model.Dialog,
									ui.DialogPanelProps{},
									ui.DialogTitle(model.Dialog, ui.DialogTitleProps{}, html.Static("Dialog")),
									ui.DialogDescription(model.Dialog, ui.DialogDescriptionProps{}, html.Static("Native dialog element controlled by DialogState.")),
									ui.DialogClose(model.Dialog, ui.DialogCloseProps{}, html.Static("Close")),
								),
							),
						),
						CodeBlock(CodeBlockProps{ID: "dialog", Code: model.Code["dialog"], Open: model.CodeOpen["dialog"]}),
					),
				),
				html.If(model.Page == "dialog",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Open: "), html.Text(model.Dialog.Open)),
				),
				html.If(model.Page == "menu",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Menu"))),
				),
				html.If(model.Page == "menu",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Menu(
								model.Menu,
								ui.MenuProps{},
								ui.MenuTrigger(model.Menu, ui.MenuTriggerProps{}, html.Static("Actions")),
								ui.MenuPopup(
									model.Menu,
									ui.MenuPopupProps{},
									ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "copy"}, html.Static("Copy")),
									ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "paste"}, html.Static("Paste")),
									ui.MenuItem(model.Menu, ui.MenuItemProps{Value: "delete"}, html.Static("Delete")),
								),
							),
						),
						CodeBlock(CodeBlockProps{ID: "menu", Code: model.Code["menu"], Open: model.CodeOpen["menu"]}),
					),
				),
				html.If(model.Page == "menu",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Value: "), html.Text(model.Menu.Value)),
				),
				html.If(model.Page == "select",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Select"))),
				),
				html.If(model.Page == "select",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Select(
								model.Select,
								ui.SelectProps{},
								ui.SelectTrigger(model.Select, ui.SelectTriggerProps{}, ui.SelectValue(model.Select, ui.SelectValueProps{}, html.Static("Choose fruit"))),
								ui.SelectPopup(
									model.Select,
									ui.SelectPopupProps{},
									html.For(model.Fruits, func(item ui.ComboboxItem, i int) gothic.Component {
										return ui.SelectOption(model.Select, ui.SelectOptionProps{Value: item.Value}, html.Text(item.Label))
									}),
								),
							),
						),
						CodeBlock(CodeBlockProps{ID: "select", Code: model.Code["select"], Open: model.CodeOpen["select"]}),
					),
				),
				html.If(model.Page == "select",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Value: "), html.Text(model.Select.Value)),
				),
				html.If(model.Page == "tooltip",
					html.Header(html.Attr{attr.Class("page-head")}, html.P(html.Attr{attr.Class("eyebrow")}, html.Static("primitive")), html.H1(nil, html.Static("Tooltip"))),
				),
				html.If(model.Page == "tooltip",
					html.Section(
						html.Attr{attr.Class("demo")},
						html.Div(
							html.Attr{attr.Class("ui-demo")},
							ui.Tooltip(
								model.Tooltip,
								ui.TooltipProps{},
								ui.TooltipTrigger(model.Tooltip, ui.TooltipTriggerProps{}, html.Static("Hover or focus me")),
								ui.TooltipContent(model.Tooltip, ui.TooltipContentProps{}, html.Static("Tooltip content")),
							),
						),
						CodeBlock(CodeBlockProps{ID: "tooltip", Code: model.Code["tooltip"], Open: model.CodeOpen["tooltip"]}),
					),
				),
				html.If(model.Page == "tooltip",
					html.P(html.Attr{attr.Class("server-count")}, html.Static("Open: "), html.Text(model.Tooltip.Open)),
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
