# gothic UI kit

A headless, accessible component kit for gothic. The kit ships markup and
behavior. It does not ship CSS, class names, or a stylesheet mount.

Add the package to an app prelude:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

Every part carries `data-part="<primitive>-<part>"` and state is exposed through
`data-*` attributes. Style them from your own stylesheet:

```css
[data-part="button"] { /* ... */ }
[data-part="button"][data-variant="primary"] { /* ... */ }
[data-part="tabs-trigger"][data-active="true"] { /* ... */ }
```

## Primitives

**Pure and controlled**

- `Button` with `type`, `variant`, `disabled`, `aria-label`, and `onclick`
- `Field` with `id`, `label`, optional `description` and `error`, and children
- `Checkbox` with `id`, `checked`, optional `name`, `value`, `disabled`, and `required`
- `Switch` with the same props as `Checkbox`
- `Tabs`, `TabsList`, `TabsTrigger`, `TabsPanel`
- `Accordion`, `AccordionItem`, `AccordionTrigger`, `AccordionPanel`

**Stateful**

- `Combobox` with local filtering, keyboard navigation, and a hidden input for
  native forms

The App owns state for the controlled primitives. For example:

```go
ui.Tabs(
	ui.TabsProps{},
	ui.TabsList(
		ui.TabsListProps{Label: dom.Ptr("Settings"), Onkeynav: TabKey{Key: event.EventKey()}},
		html.For(model.Tabs, func(tab Tab, i int) gothic.Component {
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
	html.For(model.Tabs, func(tab Tab, i int) gothic.Component {
		return ui.TabsPanel(
			ui.TabsPanelProps{
				ID:         dom.ID("settings-panel", i),
				LabelledBy: dom.Ptr(dom.ID("settings-tab", i)),
				Active:     model.ActiveTab == tab.ID,
			},
			html.Text(tab.Panel),
		)
	}),
)
```

## Combobox

```go
ui.Combobox(ui.ComboboxProps{
	ID:          "fruit",
	Items:       model.Fruits,
	FieldLabel:  dom.Ptr("Fruit"),
	Value:       dom.Ptr(model.FruitValue),
	Label:       dom.Ptr(model.FruitLabel),
	Placeholder: dom.Ptr("Pick a fruit"),
	Name:        dom.Ptr("fruit"),
	Clearable:   dom.BoolPtr(true),
})
```

The stateful component emits `ui.ComboboxValueChanged` to the App:

```go
case ui.ComboboxValueChanged:
	m.FruitValue = msg.Value
	m.FruitLabel = msg.Label
```

### Multiple mode

Set `Multiple` and pass `Values`:

```go
ui.Combobox(ui.ComboboxProps{
	ID:          "fruits",
	Items:       model.Fruits,
	FieldLabel:  dom.Ptr("Favourite fruits"),
	Values:      model.FruitValues,
	Multiple:    dom.BoolPtr(true),
	Name:        dom.Ptr("fruits"),
	Clearable:   dom.BoolPtr(true),
})
```

Multiple mode renders selected chips and submits one hidden input per selected
value. It emits `ui.ComboboxValuesChanged` with `Values` and `Labels`.

Both modes expose `data-hovered="true"` on the option under the pointer and
`data-highlighted="true"` on the keyboard-active option.

## Styling contract

- `data-part` identifies the part.
- `data-open`, `data-active`, `data-checked`, `data-highlighted`,
  `data-invalid`, `data-required`, `data-disabled`, and `data-expanded` expose
  state.
- `aria-*` attributes are always correct. Empty `aria-*` and `data-*` values
  are omitted.
- IDs are caller supplied. They must be unique per page.

## Development

The generated files are committed:

- `ui_gothic.go`
- `ui_gothic.js`
- `gothic-components.json`

Regenerate them from the repository root:

```sh
go run ./cmd/gothic generate ./ui
```
