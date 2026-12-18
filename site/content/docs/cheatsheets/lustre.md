# For Lustre developers

Lustre and Gothic both implement Model-View-Update, also known as The Elm
Architecture. A model holds state, messages describe changes, `update` computes
the next model, and `view` renders it. If you are coming from Lustre and Gleam,
most of the shape carries over directly.

## Lustre to Gothic

| Lustre | Gothic |
| --- | --- |
| `Model` type | `Model` struct or type |
| `Message` custom type | `gothic.Msg` values, usually Go structs |
| `update(Model, Message)` | `Update(gothic.Msg) (gothic.Model, gothic.Cmd)` |
| `view(Model)` returning `Element(Message)` | `View() gothic.Component` |
| `init` returning `#(Model, Effect(Message))` | Optional `Init() gothic.Cmd` |
| `Effect(Message)` | `gothic.Cmd`, a `func() gothic.Msg` closure |
| `effect.none()` | `nil` |
| `effect.batch` | `gothic.Batch` |
| `html.div(attrs, children)` | `html.Div(attrs, children...)` |
| `event.on_click(Msg)` | `event.OnClick(Msg{})` |
| `attribute.class("x")` | `attr.Class("x")` |
| `html.text(value)` | `html.Static(value)` or `html.Text(value)` |
| `list.map` with `keyed` | `html.For` with `html.Keyed` |
| View functions | Pure Go component functions |
| `lustre.component` | `html.Island` or `html.IslandProps` |
| SSR setup and hydration | Built into the gothic page handler |

## The counter in Lustre and Gothic

In Lustre and Gleam:

```gleam
type Model {
  Model(count: Int)
}

type Message {
  Increment
}

fn init(_) -> #(Model, Effect(Message)) {
  #(Model(count: 0), effect.none())
}

fn update(model: Model, message: Message) -> #(Model, Effect(Message)) {
  case message {
    Increment -> #(Model(count: model.count + 1), effect.none())
  }
}

fn view(model: Model) -> Element(Message) {
  html.button([event.on_click(Increment)], [
    html.text("Count: " <> int.to_string(model.count)),
  ])
}
```

The same counter in Gothic:

```go
type Model struct {
	Count int
}

type Increment struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Button(
		html.Attr{event.OnClick(Increment{})},
		html.Static("Count: "),
		html.Text(m.Count),
	)
}
```

`Init` is optional in Gothic, so the counter does not need one.

## How do I?

### Render HTML and text

**In Lustre**, HTML functions take an attribute list and a children list, and
text is an explicit node:

```gleam
html.div([attribute.class("card")], [
  html.h2([], [html.text("Counter")]),
  html.p([], [html.text("Count: " <> int.to_string(model.count))]),
])
```

**In Gothic**, element functions take an attribute list and variadic children.
`html.Static` renders constant text and `html.Text` binds a value:

```go
html.Div(
	html.Attr{attr.Class("card")},
	html.H2(nil, html.Static("Counter")),
	html.P(nil, html.Static("Count: "), html.Text(m.Count)),
)
```

### Manage state and events

**In Lustre**, messages are constructors of a custom type, matched in `update`
with `case`. Events such as `event.on_click` take a message value.

**In Gothic**, each message is a Go type, usually a small struct, and `Update`
matches it with a type switch. Events take a message value:

```go
type DraftChanged struct{ Text string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case DraftChanged:
		m.Draft = msg.Text
	}
	return m, nil
}

html.Input(html.Attr{
	attr.Value(m.Draft),
	event.OnInput(func(e gothic.Event) gothic.Msg {
		return DraftChanged{Text: e.TargetValue()}
	}),
})
```

Nullary Gleam constructors such as `Increment` become empty Go structs such as
`Increment{}`. Messages that carry data use fields on the struct.

### Components and local state

**In Lustre**, view functions are ordinary functions returning elements.
Stateful components use `lustre.component` with their own update loop.

**In Gothic**, pure components are ordinary Go functions that take a props
struct and return a `gothic.Component`. Stateful components are islands with a
model, `Update`, and `View`, mounted with `html.Island` or `html.IslandProps`:

```go
type TabsModel struct {
	Active int
}

func (m TabsModel) Update(msg gothic.Msg) (TabsModel, gothic.Cmd) {
	if clicked, ok := msg.(TabClicked); ok {
		m.Active = clicked.Index
	}
	return m, nil
}

func (m TabsModel) View() gothic.Component {
	return html.Button(html.Attr{event.OnClick(TabClicked{})}, html.Text(m.Active))
}

func Tabs() gothic.Component {
	return html.Island(TabsModel{})
}
```

Use `html.Emit(msg)` from a component event to send a message to the parent
application. Components can also define `Init`, `Load`, `Subscriptions`, and
`Destroy`, mirroring the life of the app model.

### Render keyed lists

**In Lustre**, `keyed.ul` pairs each item with a key.

**In Gothic**, `html.For` renders a slice and `html.Keyed` sets the key:

```go
html.Ul(nil, html.For(m.Items, func(item Item, _ int) gothic.Component {
	return html.Keyed(item.ID, html.Li(nil, html.Text(item.Label)))
}))
```

### Effects, fetch, and server calls

**In Lustre**, `init` and `update` return an `Effect(Message)`, and effects
compose with `effect.batch`. Side effects are values the runtime interprets.

**In Gothic**, commands are `func() gothic.Msg` closures. Return `nil` for no
work, compose with `gothic.Batch` and `gothic.Sequence`, and use `gothic.Tick`
or `gothic.Latest` for timers and cancellation. Server work is a typed
procedure call inside a command:

```go
type Procedures interface {
	gothic.RPCService
	IncrementServer(ctx context.Context) (int, error)
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case IncrementOnServer:
		return m, func() gothic.Msg {
			count, err := IncrementServer()
			if err != nil {
				return ServerFailed{Message: err.Error()}
			}
			return ServerIncremented{Count: count}
		}
	}
	return m, nil
}
```

For recurring timers and browser events such as window resize or visibility,
implement `Subscriptions` and return helpers such as `gothic.Every` and
`gothic.OnResize`. See [Procedures](/guide/procedures) and
[Effects and subscriptions](/guide/effects).

### Server rendering and hydration

Lustre projects with SSR generate HTML on the server and then hydrate the same
view in the browser. Gothic compiles the Go view and update loop into a small
JavaScript module, renders the initial model on the server, and hydrates the
page with the serialized model. You mount the app on `net/http`, chi, or
Laravel Go without a separate client build.

## Differences to be aware of

- **Types and messages.** Gleam's sum types map to Go structs and interface
  values matched with a type switch.
- **Effects are closures.** Gothic commands are functions returning a message,
  not effect values composed by a library.
- **View syntax.** Gothic uses exported Go function names such as `html.Div`
  and `html.Static`, with `html.Attr{attr.Class(...), event.OnClick(...)}`.
- **State serialization is JSON.** Use `json:"-"` or a `GothicState()` method to
  control what reaches the browser.
- **Built-in host integration.** Gothic provides SSR, hydration, assets, and
  typed procedures directly, while leaving routing, sessions, auth, and data to
  your backend.

## Where to go next

- [Quickstart](/guide/quickstart)
- [State and commands](/guide/state)
- [Components](/guide/components)
- [Procedures](/guide/procedures)
- [Views reference](/syntax)

Other cheatsheets:

- [For React and Redux developers](/cheatsheets/react)
- [For Bubble Tea developers](/cheatsheets/bubbletea)
