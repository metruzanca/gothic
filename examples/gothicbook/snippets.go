package main

func exampleCode() map[string]string {
	return map[string]string{
		"button": `type Model struct {
	Count int
}

type IncrementClicked struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case IncrementClicked:
		m.Count++
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Button(ui.ButtonProps{
			Attrs:   html.Attr{attr.Attr("data-variant", "primary")},
			Onclick: IncrementClicked{},
		}, html.Static("Increment")),
		ui.Button(ui.ButtonProps{
			Attrs: html.Attr{attr.Attr("data-variant", "secondary")},
		}, html.Static("Secondary")),
		ui.Button(ui.ButtonProps{Disabled: dom.BoolPtr(true)}, html.Static("Disabled")),
		html.P(nil, html.Static("Count: "), html.Text(m.Count)),
	)
}`,
		"field": `type Model struct {
	Name      string
	NameError string
}

type NameChanged struct{ Text string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case NameChanged:
		m.Name = msg.Text
		if strings.TrimSpace(msg.Text) == "" {
			m.NameError = "Enter your name."
		} else {
			m.NameError = ""
		}
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	invalid := m.NameError != ""
	return ui.Field(
		ui.FieldProps{
			ID:          "name",
			Label:       "Your name",
			Description: dom.Ptr("The label and description are linked by id."),
			Error:       dom.Ptr(m.NameError),
			Invalid:     dom.BoolPtr(invalid),
			Required:    dom.BoolPtr(true),
		},
		ui.Input(ui.InputProps{
			ID:          "name",
			Name:        dom.Ptr("name"),
			Value:       dom.Ptr(m.Name),
			Invalid:     dom.BoolPtr(invalid),
			Required:    dom.BoolPtr(true),
			DescribedBy: dom.Ptr("name-description name-error"),
			Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
				return NameChanged{Text: e.TargetValue()}
			})},
		}),
	)
}`,
		"input": `type Model struct {
	InputValue string
}

type InputChanged struct{ Text string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case InputChanged:
		m.InputValue = msg.Text
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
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
				Value:        dom.Ptr(m.InputValue),
				Placeholder:  dom.Ptr("you@example.com"),
				Autocomplete: dom.Ptr("email"),
				Required:     dom.BoolPtr(true),
				DescribedBy:  dom.Ptr("input-email-description"),
				Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
					return InputChanged{Text: e.TargetValue()}
				})},
			}),
		),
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
	)
}`,
		"form": `type Model struct {
	FormName       string
	FormEmail      string
	FormNameError  string
	FormEmailError string
	FormSubmitted  bool
}

type FormNameChanged struct{ Text string }
type FormEmailChanged struct{ Text string }
type FormSubmitted struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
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

func (m Model) View() gothic.Component {
	return ui.Form(
		ui.FormProps{OnSubmit: FormSubmitted{}},
		ui.Field(
			ui.FieldProps{
				ID:       "form-name",
				Label:    "Name",
				Error:    dom.Ptr(m.FormNameError),
				Invalid:  dom.BoolPtr(m.FormNameError != ""),
				Required: dom.BoolPtr(true),
			},
			ui.Input(ui.InputProps{
				ID:          "form-name",
				Name:        dom.Ptr("name"),
				Value:       dom.Ptr(m.FormName),
				Required:    dom.BoolPtr(true),
				Invalid:     dom.BoolPtr(m.FormNameError != ""),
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
				Error:    dom.Ptr(m.FormEmailError),
				Invalid:  dom.BoolPtr(m.FormEmailError != ""),
				Required: dom.BoolPtr(true),
			},
			ui.Input(ui.InputProps{
				ID:          "form-email",
				Name:        dom.Ptr("email"),
				Type:        dom.Ptr("email"),
				Value:       dom.Ptr(m.FormEmail),
				Invalid:     dom.BoolPtr(m.FormEmailError != ""),
				Required:    dom.BoolPtr(true),
				DescribedBy: dom.Ptr("form-email-error"),
				Attrs: html.Attr{event.OnInput(func(e gothic.Event) gothic.Msg {
					return FormEmailChanged{Text: e.TargetValue()}
				})},
			}),
		),
		ui.Button(ui.ButtonProps{Type: dom.Ptr("submit")}, html.Static("Submit")),
	)
}`,
		"checkbox": `type Model struct {
	Done ui.CheckboxState
}

func NewModel() Model {
	return Model{Done: ui.NewCheckboxState("done")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.CheckboxCheckedChanged:
		m.Done, _ = m.Done.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Checkbox(
			m.Done,
			ui.CheckboxProps{Name: dom.Ptr("done")},
			html.Static("Done"),
		),
		html.P(nil, html.Static("Checked: "), html.Text(m.Done.Checked)),
	)
}`,
		"switch": `type Model struct {
	Notify ui.SwitchState
}

func NewModel() Model {
	return Model{Notify: ui.NewSwitchState("notify")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.SwitchCheckedChanged:
		m.Notify, _ = m.Notify.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Switch(
			m.Notify,
			ui.SwitchProps{Name: dom.Ptr("notify")},
			html.Static("Notify me"),
		),
		html.P(nil, html.Static("Checked: "), html.Text(m.Notify.Checked)),
	)
}`,
		"tabs": `type TabEntry struct {
	ID    string
	Label string
	Panel string
}

type Model struct {
	Tabs      []TabEntry
	TabsState ui.TabsState
}

func NewModel() Model {
	return Model{
		TabsState: ui.TabsState{ID: "settings", Value: "profile"},
		Tabs: []TabEntry{
			{ID: "profile", Label: "Profile", Panel: "Profile settings."},
			{ID: "billing", Label: "Billing", Panel: "Billing settings."},
		},
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.TabsValueChanged:
		m.TabsState, _ = m.TabsState.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return ui.Tabs(
		m.TabsState,
		ui.TabsProps{},
		ui.TabsList(
			m.TabsState,
			ui.TabsListProps{Label: dom.Ptr("Account settings")},
			html.For(m.Tabs, func(tab TabEntry, i int) gothic.Component {
				return ui.TabsTrigger(
					m.TabsState,
					ui.TabsTriggerProps{Value: tab.ID},
					html.Text(tab.Label),
				)
			}),
		),
		html.For(m.Tabs, func(tab TabEntry, i int) gothic.Component {
			return ui.TabsPanel(
				m.TabsState,
				ui.TabsPanelProps{Value: tab.ID},
				html.Text(tab.Panel),
			)
		}),
	)
}`,
		"accordion": `type AccordionEntry struct {
	ID    string
	Title string
	Body  string
}

type Model struct {
	Accordion      []AccordionEntry
	AccordionState ui.AccordionState
}

func NewModel() Model {
	return Model{
		AccordionState: ui.AccordionState{ID: "faq", Value: "one"},
		Accordion: []AccordionEntry{
			{ID: "one", Title: "What is gothic?", Body: "A UI layer for Go."},
			{ID: "two", Title: "How does state work?", Body: "The App owns the model."},
		},
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.AccordionValueChanged:
		m.AccordionState, _ = m.AccordionState.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return ui.Accordion(
		m.AccordionState,
		ui.AccordionProps{},
		html.For(m.Accordion, func(item AccordionEntry, i int) gothic.Component {
			return ui.AccordionItem(
				m.AccordionState,
				ui.AccordionItemProps{Value: item.ID},
				ui.AccordionTrigger(
					m.AccordionState,
					ui.AccordionTriggerProps{Value: item.ID},
					html.Text(item.Title),
				),
				ui.AccordionPanel(
					m.AccordionState,
					ui.AccordionPanelProps{Value: item.ID},
					html.Text(item.Body),
				),
			)
		}),
	)
}`,
		"combobox-single": `type Model struct {
	Fruits []ui.ComboboxItem
	Fruit  ui.ComboboxState
}

func NewModel() Model {
	return Model{
		Fruit: ui.NewComboboxState("fruit"),
		Fruits: []ui.ComboboxItem{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
			{Value: "cherry", Label: "Cherry"},
		},
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.ComboboxValueChanged:
		m.Fruit, _ = m.Fruit.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return ui.Combobox(
		m.Fruit,
		ui.ComboboxProps{
			Items:       m.Fruits,
			FieldLabel:  dom.Ptr("Fruit"),
			Placeholder: dom.Ptr("Pick a fruit"),
			Name:        dom.Ptr("fruit"),
			Clearable:   dom.BoolPtr(true),
			ClearLabel:  dom.Ptr("Clear fruit"),
		},
	)
}`,
		"combobox-multiple": `type Model struct {
	Fruits      []ui.ComboboxItem
	FruitsMulti ui.ComboboxState
}

func NewModel() Model {
	return Model{
		FruitsMulti: ui.ComboboxState{
			ID:     "fruits-multi",
			Values: []string{"apple", "fig"},
		},
		Fruits: []ui.ComboboxItem{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
			{Value: "fig", Label: "Fig"},
		},
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.ComboboxValuesChanged:
		m.FruitsMulti, _ = m.FruitsMulti.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return ui.Combobox(
		m.FruitsMulti,
		ui.ComboboxProps{
			Items:       m.Fruits,
			FieldLabel:  dom.Ptr("Favourite fruits"),
			Multiple:    dom.BoolPtr(true),
			Placeholder: dom.Ptr("Pick several fruits"),
			Name:        dom.Ptr("fruits"),
			Clearable:   dom.BoolPtr(true),
			ClearLabel:  dom.Ptr("Clear fruits"),
		},
	)
}`,
		"popover": `type Model struct {
	Popover ui.PopoverState
}

func NewModel() Model {
	return Model{Popover: ui.NewPopoverState("popover")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.PopoverOpenChanged:
		m.Popover, _ = m.Popover.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Popover(
			m.Popover,
			ui.PopoverProps{},
			ui.PopoverTrigger(
				m.Popover,
				ui.PopoverTriggerProps{},
				html.Static("Show popover"),
			),
			ui.PopoverContent(
				m.Popover,
				ui.PopoverContentProps{},
				html.Strong(nil, html.Static("Popover")),
				html.P(nil, html.Static("Anchored content with light dismiss.")),
			),
		),
		html.P(nil, html.Static("Open: "), html.Text(m.Popover.Open)),
	)
}`,
		"dialog": `type Model struct {
	Dialog ui.DialogState
}

func NewModel() Model {
	return Model{Dialog: ui.NewDialogState("dialog")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.DialogOpenChanged:
		m.Dialog, _ = m.Dialog.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Dialog(
			m.Dialog,
			ui.DialogProps{},
			ui.DialogTrigger(
				m.Dialog,
				ui.DialogTriggerProps{},
				html.Static("Open dialog"),
			),
			ui.DialogPanel(
				m.Dialog,
				ui.DialogPanelProps{},
				ui.DialogTitle(m.Dialog, ui.DialogTitleProps{}, html.Static("Dialog")),
				ui.DialogDescription(
					m.Dialog,
					ui.DialogDescriptionProps{},
					html.Static("Native dialog element controlled by DialogState."),
				),
				ui.DialogClose(m.Dialog, ui.DialogCloseProps{}, html.Static("Close")),
			),
		),
		html.P(nil, html.Static("Open: "), html.Text(m.Dialog.Open)),
	)
}`,
		"menu": `type Model struct {
	Menu ui.MenuState
}

func NewModel() Model {
	return Model{Menu: ui.NewMenuState("menu")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.MenuOpenChanged:
		m.Menu, _ = m.Menu.Update(msg)
	case ui.MenuValueChanged:
		m.Menu, _ = m.Menu.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Menu(
			m.Menu,
			ui.MenuProps{},
			ui.MenuTrigger(m.Menu, ui.MenuTriggerProps{}, html.Static("Actions")),
			ui.MenuPopup(
				m.Menu,
				ui.MenuPopupProps{},
				ui.MenuItem(m.Menu, ui.MenuItemProps{Value: "copy"}, html.Static("Copy")),
				ui.MenuItem(m.Menu, ui.MenuItemProps{Value: "paste"}, html.Static("Paste")),
				ui.MenuItem(m.Menu, ui.MenuItemProps{Value: "delete"}, html.Static("Delete")),
			),
		),
		html.P(nil, html.Static("Value: "), html.Text(m.Menu.Value)),
	)
}`,
		"select": `type Model struct {
	Fruits []ui.ComboboxItem
	Select ui.SelectState
}

func NewModel() Model {
	return Model{
		Select: ui.SelectState{ID: "select", Value: "banana"},
		Fruits: []ui.ComboboxItem{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
			{Value: "cherry", Label: "Cherry"},
		},
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.SelectOpenChanged:
		m.Select, _ = m.Select.Update(msg)
	case ui.SelectValueChanged:
		m.Select, _ = m.Select.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Select(
			m.Select,
			ui.SelectProps{},
			ui.SelectTrigger(
				m.Select,
				ui.SelectTriggerProps{},
				ui.SelectValue(
					m.Select,
					ui.SelectValueProps{},
					html.Static("Choose fruit"),
				),
			),
			ui.SelectPopup(
				m.Select,
				ui.SelectPopupProps{},
				html.For(m.Fruits, func(item ui.ComboboxItem, i int) gothic.Component {
					return ui.SelectOption(
						m.Select,
						ui.SelectOptionProps{Value: item.Value},
						html.Text(item.Label),
					)
				}),
			),
		),
		html.P(nil, html.Static("Value: "), html.Text(m.Select.Value)),
	)
}`,
		"tooltip": `type Model struct {
	Tooltip ui.TooltipState
}

func NewModel() Model {
	return Model{Tooltip: ui.NewTooltipState("tooltip")}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.TooltipOpenChanged:
		m.Tooltip, _ = m.Tooltip.Update(msg)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("stack")},
		ui.Tooltip(
			m.Tooltip,
			ui.TooltipProps{},
			ui.TooltipTrigger(
				m.Tooltip,
				ui.TooltipTriggerProps{},
				html.Static("Hover or focus me"),
			),
			ui.TooltipContent(
				m.Tooltip,
				ui.TooltipContentProps{},
				html.Static("Tooltip content"),
			),
		),
		html.P(nil, html.Static("Open: "), html.Text(m.Tooltip.Open)),
	)
}`,
	}
}
