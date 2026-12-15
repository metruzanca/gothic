# 03 Components

Views compose from ordinary Go functions.

## Pure components

A pure component takes a props struct and returns a component. Components that
accept children take a variadic `children ...gothic.Component` parameter and
render them with `html.Children(...)`. Props structs declare `gothic.Children`
when they accept children.

```go
type BadgeProps struct {
	gothic.Children
	Text   string
	Hidden bool
}

func Badge(props BadgeProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attrs{
			html.Class("badge"),
			html.ClassIf(props.Hidden, "hidden"),
		},
		html.Text(props.Text),
		html.Children(children...),
	)
}
```

Call it with a props literal and optional children:

```go
Badge(BadgeProps{Text: model.Status, Hidden: false}, html.Static("!"))
```

Pure components are expanded into the caller at compile time. They are
stateless and must render one root element.

## Stateful components

Stateful components are islands with their own model, `Init`, `Update`, optional
`Load`, and `View` method. Name the model `<Component>Model`; the component name
is the model type without the `Model` suffix.

```go
type TabsProps struct {
	Items []Tab
}

type TabsModel struct {
	Active int
}

func (m TabsModel) Init() gothic.Cmd { return nil }

func (m TabsModel) Update(msg gothic.Msg, props TabsProps) (TabsModel, gothic.Cmd) {
	if clicked, ok := msg.(TabClicked); ok {
		m.Active = clicked.Index
	}
	return m, nil
}

func (m TabsModel) View(props TabsProps) gothic.Component {
	return html.Div(
		html.Attrs{html.Class("tabs")},
		html.For(props.Items, func(item Tab, i int) gothic.Component {
			return html.Button(
				html.Attrs{
					html.ClassIf(m.Active == i, "active"),
					html.OnClick(TabClicked{Index: i}),
				},
				html.Text(item.Label),
			)
		}),
	)
}

func Tabs(props TabsProps) gothic.Component {
	return html.IslandProps(TabsModel{}, props)
}
```

Call `Tabs(TabsProps{Items: model.Tabs})`. Props changes dispatch
`gothic.PropsChanged`. `Init` runs on mount. Removing the branch or keyed item
unmounts the component and resets its state.

Each stateful component is rendered with a wrapper, a state script, and an
island id. Its compiled client code lives in the generated
`app_components_gothic.js` module beside the app module when the app has local
stateful components.

Use `html.Emit(msg)` in a component event to send a message to the parent App.

## Children in stateful components

A stateful View method accepts `children ...gothic.Component` and renders them
once in a static position with `html.Slot(children...)`. The props struct
declares `gothic.Children`.

```go
type PanelProps struct {
	gothic.Children
	Title string
}

func (m PanelModel) View(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.Section(
		html.Attrs{html.Class("panel")},
		html.H2(nil, html.Text(props.Title)),
		html.Slot(children...),
	)
}
```

## Load

Stateful components can seed state on the server with `Load`:

```go
func (m PageModel) Load(ctx context.Context, r *http.Request) (PageModel, error)
func (m PageModel) Load(ctx context.Context, r *http.Request, props PageProps) (PageModel, error)
```

When the component is created after hydration, the client calls a generated
loader RPC. Call `RegisterComponentLoaders(reg)` in the host when components use
`Load`.

## External components

Component packages ship a component manifest and precompiled JavaScript for
their stateful components. Add the package to an app with:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

## UI kit

The optional UI kit is a separately versioned Go module:

```sh
go get github.com/metruzanca/gothic/ui
```

It provides headless primitives: `Button`, `Field`, `Checkbox`, `Switch`,
`Tabs`, `Accordion`, and a stateful `Combobox`. The kit ships markup and
behavior, not CSS. Style parts with `data-part` and state with `data-*`.

See [ui/README.md](https://github.com/metruzanca/gothic/blob/main/ui/README.md)
and the Gothicbook demo in
[cathedral/examples/gothicbook](https://github.com/metruzanca/cathedral/tree/main/examples/gothicbook).
