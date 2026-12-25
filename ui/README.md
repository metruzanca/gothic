# gothic ui

Headless, accessible primitives for gothic. `ui` ships markup, state structs,
and behavior. It does not ship CSS, class names, a stylesheet mount, or icons.
See `github.com/metruzanca/gothic/kit` for styled components and a theme.

Add the package to an app prelude:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

Every part carries `data-part="<primitive>-<part>"`, state is exposed through
`data-*` attributes, and every part accepts `Attrs html.Attr` for classes,
styles, data attributes, and aria attributes. Primitive ARIA state remains
authoritative. Parts that render an icon expose an empty slot; callers supply
the content.

## State

Meaningful state belongs in the app model. Embed state values in your model and
delegate messages to their `Update` methods:

```go
type Model struct {
	Tabs    ui.TabsState
	Done    ui.CheckboxState
	Fruit   ui.ComboboxState
}

func NewModel() Model {
	return Model{
		Tabs:  ui.TabsState{ID: "settings", Value: "profile"},
		Done:  ui.NewCheckboxState("done"),
		Fruit: ui.NewComboboxState("fruit"),
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ui.TabsValueChanged:
		m.Tabs, _ = m.Tabs.Update(msg)
	case ui.CheckboxCheckedChanged:
		m.Done, _ = m.Done.Update(msg)
	case ui.ComboboxValueChanged:
		m.Fruit, _ = m.Fruit.Update(msg)
	}
	return m, nil
}
```

Each state value carries its instance `ID`. Its `Update` ignores messages for
other IDs, so the same primitive can appear many times. State structs hold only
mutable state; static data such as items, labels, placeholders, and labels stays
in props. Parts take the state value first and pick what they need:

```go
ui.Tabs(
	m.Tabs,
	ui.TabsProps{},
	ui.TabsList(
		m.Tabs,
		ui.TabsListProps{Label: dom.Ptr("Account settings")},
		html.For(m.TabsItems, func(tab TabEntry, i int) gothic.Component {
			return ui.TabsTrigger(
				m.Tabs,
				ui.TabsTriggerProps{Value: tab.ID},
				html.Text(tab.Label),
			)
		}),
	),
	html.For(m.TabsItems, func(tab TabEntry, i int) gothic.Component {
		return ui.TabsPanel(
			m.Tabs,
			ui.TabsPanelProps{Value: tab.ID},
			html.Text(tab.Panel),
		)
	}),
)
```

Change messages are emitted on user-driven changes and named by primitive and
state, for example `TabsValueChanged`, `AccordionValueChanged`,
`CheckboxCheckedChanged`, `DialogOpenChanged`, and `ComboboxValueChanged`.

## Primitives

**Stateless**

- `Button`
- `Field`
- `Form`
- `Input`

`Form` wraps `<form>` and dispatches `OnSubmit` with `preventDefault`.
`Input` renders a controlled `<input>` with native states and explicit ARIA
wiring through `DescribedBy`. Field labels, descriptions, and errors keep the
documented ID convention (`<id>-description`, `<id>-error`) so a headless app
can link parts without a component context.

**Stateful with embeddable state**

- `Checkbox` with `CheckboxState` and `CheckboxCheckedChanged`
- `Switch` with `SwitchState` and `SwitchCheckedChanged`
- `Tabs` with `TabsState`, `TabsList`, `TabsTrigger`, `TabsPanel`, and `TabsValueChanged`
- `Accordion` with `AccordionState`, `AccordionItem`, `AccordionTrigger`, `AccordionPanel`, and `AccordionValueChanged`
- `Popover` with `PopoverState`, `PopoverTrigger`, `PopoverContent`, and `PopoverOpenChanged`
- `Dialog` with `DialogState`, `DialogTrigger`, `DialogPanel`, `DialogTitle`, `DialogDescription`, `DialogClose`, and `DialogOpenChanged`
- `Menu` with `MenuState`, `MenuTrigger`, `MenuPopup`, `MenuItem`, `MenuOpenChanged`, and `MenuValueChanged`
- `Select` with `SelectState`, `SelectTrigger`, `SelectValue`, `SelectPopup`, `SelectOption`, `SelectOpenChanged`, and `SelectValueChanged`
- `Tooltip` with `TooltipState`, `TooltipTrigger`, `TooltipContent`, and `TooltipOpenChanged`

Popup content uses native `<dialog>` and the Popover API. State is synchronized
through `attr.Dialog` and `attr.Popover` bindings and native close, cancel, and
toggle events. Escape and light dismiss report typed messages back to the app.

**Self-contained**

- `Combobox` keeps transient query, open, and highlight state in its component
  model, while `ComboboxState` holds the selected value or values. It supports
  single and multiple selection, local filtering, keyboard navigation, hover
  states, chips, and hidden inputs for native forms.

## Styling contract

- `data-part` identifies the part.
- `data-open`, `data-active`, `data-checked`, `data-selected`, `data-highlighted`,
  `data-hovered`, `data-invalid`, `data-required`, `data-disabled`, and
  `data-expanded` expose state.
- `aria-*` attributes are always correct.
- IDs derive from the state `ID` and the part `Value`.

## Development

The generated files are committed:

- `ui_gothic.go`
- `ui_gothic.js`
- `gothic-components.json`

Regenerate them from the repository root:

```sh
go run ./cmd/gothic generate ./ui
```
