# For Bubble Tea developers

Bubble Tea already follows Model-View-Update, and Gothic brings the same loop to
browser frontends. The method names and message flow should look familiar:
`Init` returns a command, `Update` receives a message and returns the next
model and an optional command, and `View` renders the model. The main change is
the target: Bubble Tea writes terminal output, while Gothic builds HTML,
hydrates it in the browser, and patches the DOM.

## Bubble Tea to Gothic

| Bubble Tea | Gothic |
| --- | --- |
| `tea.Model` | `Model` with `gothic.Model` methods |
| `tea.Msg` | `gothic.Msg` |
| `Init() tea.Cmd` | `Init() gothic.Cmd`, optional in Gothic |
| `Update(tea.Msg) (tea.Model, tea.Cmd)` | `Update(gothic.Msg) (gothic.Model, gothic.Cmd)` |
| `View() string` | `View() gothic.Component` |
| `tea.Cmd` | `gothic.Cmd`, a `func() gothic.Msg` closure |
| `tea.Batch` and `tea.Sequence` | `gothic.Batch` and `gothic.Sequence` |
| `tea.Tick` | `gothic.Tick` and `gothic.Latest` |
| `tea.KeyMsg` and mouse messages | DOM event helpers in `html/event` |
| Lip Gloss styles | HTML elements, attributes, and CSS |
| Terminal program options | `gothic.Document`, page handlers, and host server |
| Terminal input and output | Browser events, commands, and typed procedures |

## The counter in Bubble Tea and Gothic

In Bubble Tea:

```go
type Model struct {
	Count int
}

type Increment struct{}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
	}
	return m, nil
}

func (m Model) View() string {
	return fmt.Sprintf("Count: %d", m.Count)
}
```

In Gothic:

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
	return html.Main(nil,
		html.Button(
			html.Attr{event.OnClick(Increment{})},
			html.Static("Count: "),
			html.Text(m.Count),
		),
	)
}
```

The model, message, and update switch are the same shape. `Init` is optional
when the app has no startup command.

## How do I?

### Render the view

**In Bubble Tea**, `View` returns a string, often built with Lip Gloss styles.

**In Gothic**, `View` returns a `gothic.Component` built from `html` functions.
Styling lives in CSS classes or attributes rather than style strings:

```go
html.Section(
	html.Attr{attr.Class("card")},
	html.H2(nil, html.Static("Counter")),
	html.P(nil, html.Text(m.Count)),
)
```

### Handle input

**In Bubble Tea**, input arrives as messages such as `tea.KeyMsg` and is matched
in `Update`.

**In Gothic**, DOM events dispatch messages directly. Handlers that need event
data use a closure over `gothic.Event`:

```go
html.Button(
	html.Attr{event.OnClick(Increment{})},
	html.Static("+"),
)

html.Input(html.Attr{
	attr.Value(m.Draft),
	event.OnInput(func(e gothic.Event) gothic.Msg {
		return DraftChanged{Text: e.TargetValue()}
	}),
})
```

Other helpers include `event.OnChange`, `event.OnEnter`, `event.OnEscape`,
`event.OnFocus`, `event.OnBlur`, and `event.OnKeyNav`. See
[Browser interop](/guide/browser).

### Run commands and timers

**In Bubble Tea**, `tea.Cmd` does work and returns a message.
`tea.Batch` runs commands together, and `tea.Tick` waits before sending a
message.

**In Gothic**, a command is also a `func() gothic.Msg`. Commands run in the
browser, and `gothic.Batch` and `gothic.Sequence` compose them. `gothic.Tick`
waits and returns a message, and `gothic.Latest` cancels a previous command
started at the same call site:

```go
case QueryChanged:
	query := msg.Query
	return m, gothic.Latest(gothic.Tick(300*time.Millisecond, SearchRequested{Query: query}))
```

For repeated work, declare a subscription instead of chaining ticks:

```go
func (m Model) Subscriptions() []gothic.Sub {
	if !m.Polling {
		return nil
	}
	return []gothic.Sub{
		gothic.Every(time.Second, Poll{}),
	}
}
```

Gothic also has browser subscriptions for `gothic.OnResize`,
`gothic.OnVisibility`, and `gothic.OnOnline`. See
[Effects and subscriptions](/guide/effects).

### Do server work

**In Bubble Tea**, commands can call any Go code directly because the program
runs on your machine.

**In Gothic**, commands run in the browser. Server work uses typed procedures.
Declare the procedure on the app interface and call the generated stub inside a
command:

```go
type Procedures interface {
	gothic.RPCService
	Save(ctx context.Context, args Item) (int, error)
}

case SaveClicked:
	return m, func() gothic.Msg {
		id, err := Save(Item{Text: m.Draft})
		if err != nil {
			return SaveFailed{Message: err.Error()}
		}
		return Saved{ID: id}
	}
```

The same stub works from app commands and stateful components. See
[Procedures](/guide/procedures).

### Keep local state in a widget

Bubble Tea apps usually keep one model for the whole program. Gothic supports
that, and also lets a widget own local state as an island with its own model,
`Update`, and `View`:

```go
type CounterModel struct {
	Count int
}

type CounterClicked struct{}

func (m CounterModel) Update(msg gothic.Msg) (CounterModel, gothic.Cmd) {
	if _, ok := msg.(CounterClicked); ok {
		m.Count++
	}
	return m, nil
}

func (m CounterModel) View() gothic.Component {
	return html.Button(
		html.Attr{event.OnClick(CounterClicked{})},
		html.Static("Count: "),
		html.Text(m.Count),
	)
}

func Counter() gothic.Component {
	return html.Island(CounterModel{})
}
```

Use `html.Emit(msg)` to send a message from an island to the parent app.
Unmounting an island cancels its commands and subscriptions.

### Start the app

There is no `tea.NewProgram` or alt-screen mode. A host renders the app into a
page:

```go
app := gothic.NewApp(Model{})
mux.Handle("GET /_gothic/{path...}", gothic.Assets())
mux.Handle("GET /{path...}", gothic.PageHandler(app, gothic.Document{Title: "Counter"}))
```

The server renders the initial model to HTML, serializes the model into the
page, and the generated JavaScript module hydrates it and runs the update loop.
See [Routing and documents](/guide/routing) and
[Backends](/guides/backends).

## Differences to be aware of

- **DOM instead of terminal.** Views return HTML components, styles live in
  CSS, and focus, forms, and scrolling belong to the browser.
- **Events are browser events.** Clicks, input, scroll, and keyboard helpers
  dispatch messages from DOM elements rather than a terminal input loop.
- **Commands run in the browser.** There is no direct filesystem or process
  access. Call server code through procedures.
- **Server rendering and hydration.** The first response contains rendered HTML
  and the serialized model instead of being built only on the client.
- **No program lifecycle to manage.** There is no `tea.Quit`; the host mounts
  the app on a page, and stateful islands come and go with their branches.

## Where to go next

- [Quickstart](/guide/quickstart)
- [State and commands](/guide/state)
- [Components](/guide/components)
- [Procedures](/guide/procedures)
- [Effects and subscriptions](/guide/effects)
- [Views reference](/syntax)

Other cheatsheets:

- [For React and Redux developers](/cheatsheets/react)
- [For Lustre developers](/cheatsheets/lustre)
