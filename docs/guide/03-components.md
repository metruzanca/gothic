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
		html.Attr{
			attr.Class("badge"),
			attr.ClassIf(props.Hidden, "hidden"),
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

Stateful components are islands with their own model, `Update`, optional
`Init`, optional `Load`, and `View` method. Name the model `<Component>Model`;
the component name is the model type without the `Model` suffix.

```go
type TabsProps struct {
	Items []Tab
}

type TabsModel struct {
	Active int
}

func (m TabsModel) Update(msg gothic.Msg, props TabsProps) (TabsModel, gothic.Cmd) {
	if clicked, ok := msg.(TabClicked); ok {
		m.Active = clicked.Index
	}
	return m, nil
}

func (m TabsModel) View(props TabsProps) gothic.Component {
	return html.Div(
		html.Attr{attr.Class("tabs")},
		html.For(props.Items, func(item Tab, i int) gothic.Component {
			return html.Button(
				html.Attr{
					attr.ClassIf(m.Active == i, "active"),
					event.OnClick(TabClicked{Index: i}),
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
`gothic.PropsChanged`. `Init` is optional and runs on mount when defined.
Removing the branch or keyed item unmounts the component and resets its state.

Stateful components can also define `Subscriptions` and `Destroy` with the same
API as the app model. Each instance owns its own subscriptions, commands, and
timers:

```go
func (m ClockModel) Subscriptions() []gothic.Sub {
	if !m.Running {
		return nil
	}
	return []gothic.Sub{gothic.Every(time.Second, Tick{})}
}

func (m ClockModel) Destroy() {
	// Optional user cleanup after automatic disposal.
}
```

Unmounting a component cancels its in-flight commands and loaders, clears its
timers, and stops its subscriptions. A rejected component command delivers
`gothic.CommandFailed` to the component's `Update`. See
[Effects and subscriptions](07-effects.md) for global sources such as
`gothic.OnResize` and the full subscription reference.

Each stateful component is rendered with a wrapper, a state script, and an
island id. Its compiled client code lives in the generated
`app_components_gothic.js` module beside the app module when the app has local
stateful components.

Use `html.Emit(msg)` in a component event to send a message to the parent application.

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
		html.Attr{attr.Class("panel")},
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

If the loader fails, the initial model is kept, `Init` still runs, and the
component's `Update` receives `gothic.LoadFailed{Message string}` so it can
render an error or retry state.

## External components

Component packages ship a component manifest and precompiled JavaScript for
their stateful components. Add the package to an app with:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

## UI kit

The optional UI primitives live in a separately versioned Go module:

```sh
go get github.com/metruzanca/gothic/ui
```

It provides headless primitives: `Button`, `Field`, `Form`, `Input`, `Checkbox`, `Switch`,
`Tabs`, `Accordion`, `Combobox`, `Popover`, `Dialog`, `Menu`, `Select`, and
`Tooltip`. State lives in embeddable app-model values such as `ui.TabsState`
and `ui.CheckboxState`; parts take the state value first and derive ARIA IDs and
typed change messages from it. There is no component context: state flows from
the app model through props and returns through messages.

Styled components, a theme stylesheet, and lucide-go icons live in the optional
`kit` module:

```sh
go get github.com/metruzanca/gothic/kit
```

See [ui/README.md](https://github.com/metruzanca/gothic/blob/main/ui/README.md),
[kit/README.md](https://github.com/metruzanca/gothic/blob/main/kit/README.md),
and the Gothicbook demo in
[examples/gothicbook](https://github.com/metruzanca/gothic/tree/main/examples/gothicbook).
