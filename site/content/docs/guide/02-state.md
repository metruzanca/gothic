# 02 State and commands

The application follows Bubble Tea's Model-View-Update loop:

```go
type Model interface {
	Update(Msg) (Model, Cmd)
	View() Component
}
```

`Msg` is `any`, `Cmd` is `func() Msg`, and `Update` returns the next model and
an optional command. Each app package defines one `Model` type and its root
`View` method.

## Model and messages

Messages are ordinary Go values, usually small structs handled by a type switch:

```go
type Increment struct{}
type Loaded struct{ Text string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case Increment:
		m.Count++
	case Loaded:
		m.Text = msg.Text
	}
	return m, nil
}
```

Views dispatch message values:

```go
html.Button(html.Attr{event.OnClick(Increment{})}, html.Static("Increment"))
html.Input(html.Attr{
	attr.Value(model.Draft),
	event.OnInput(func(e gothic.Event) gothic.Msg {
		return DraftChanged{Text: e.TargetValue()}
	}),
})
```

## Commands

`Init` is optional. Define `func (m Model) Init() gothic.Cmd` when the app has
startup work or an initial command to run after the first render.

A command performs work and returns a message:

```go
func loadItems() gothic.Msg {
	items, err := ListItems()
	if err != nil {
		return LoadFailed{Message: err.Error()}
	}
	return Loaded{Items: items}
}
```

Return it from `Update`, or use a closure to capture state:

```go
return m, func() gothic.Msg {
	if err := AddTodo(m.Draft); err != nil {
		return Failed{Message: err.Error()}
	}
	return loadItems()
}
```

Compose commands with `gothic.Batch` and `gothic.Sequence`. Both run in the
browser. Nil commands are ignored.

### Timers

`gothic.Tick` waits for a duration and then delivers a message:

```go
case QueryChanged:
	query := msg.Query
	return m, gothic.Tick(300*time.Millisecond, SearchRequested{Query: query})
```

Use Go duration constants such as `time.Millisecond`, `time.Second`, and
`time.Minute`. Timers are cancelled when the app or component that started them
is disposed or unmounted.

### Latest commands

`gothic.Latest` cancels the previous command started from the same call site:

```go
return m, gothic.Latest(func() gothic.Msg {
	result, err := Search(query)
	if err != nil {
		return SearchFailed{Message: err.Error()}
	}
	return SearchLoaded{Result: result}
})
```

Use it for debouncing and for requests that must not overwrite newer state.
Aborted procedure calls and timers do not deliver messages.

### Command failures

A command that throws or rejects in the browser does not disappear. The runtime
catches it and delivers a built-in message to `Update`:

```go
case gothic.CommandFailed:
	m.Error = msg.Message
	// msg.Procedure is the RPC name when known.
	// msg.Code is the error code when known.
```

Intentional cancellation from `Latest`, unmount, or dispose is not reported as
a failure. Commands that handle procedure errors themselves and return a normal
message keep working unchanged.

### Subscriptions

Declare external event sources with an optional `Subscriptions` method. The
runtime diffs the returned list after every update and on mount, starting and
stopping sources as needed:

```go
func (m Model) Subscriptions() []gothic.Sub {
	if !m.Polling {
		return nil
	}
	return []gothic.Sub{
		gothic.Every(time.Second, Poll{}),
		gothic.OnVisibility(),
		gothic.OnOnline(),
		gothic.OnResize(),
	}
}
```

- `gothic.Every(d, msg)` delivers `msg` on an interval.
- `gothic.OnVisibility()` delivers `gothic.VisibilityChanged{Visible bool}`.
- `gothic.OnOnline()` delivers `gothic.OnlineChanged{Online bool}`.
- `gothic.OnResize()` delivers `gothic.Resize{Width, Height int}` when it
  starts and whenever the window resizes.

Removing a source from the returned slice stops it immediately. Subscriptions
are owned by the app or component lifetime and stop on unmount or navigation.

### Lifetime and Destroy

Commands, timers, procedures, and subscriptions belong to the app or component
lifetime. When an app is replaced by a client navigation or the page unloads,
or when a component unmounts, the runtime aborts in-flight work, clears timers,
stops subscriptions, and ignores late results.

Define an optional `Destroy` method for resources the runtime does not manage:

```go
func (m Model) Destroy() {
	// Runs once after automatic cleanup on dispose.
}
```

## How updates reach the DOM

The server renders the initial model with the same Go view function the client
compiles. It writes the model into a state script:

```html
<script type="application/json" data-gothic-state="app">...</script>
```

On load the generated module reads that state, adopts the server DOM, and binds
events, attributes, classes, focus, branches, and lists. It runs `Init` when
present, then handles messages by calling `Update`, replacing the model, patching
the DOM, and running any returned command.

Text updates use comment markers around the changed node. Keyed lists are
adopted and reconciled by key. Branches swap only when the condition changes.
There is no virtual DOM.

Stateful components each get a wrapper, a state script, and an island id. They
mount and unmount with their branch or keyed row, and their JavaScript lives in
the generated components module when the app has local stateful components.

## State serialization

The model is serialized into the page with `encoding/json`. Tag fields with
`json:"-"` or implement `GothicState() any` to control what the client receives.

Server calls are declared as procedures on the app. See
[Procedures](06-procedures.md) for the interface, client calls, and server
wiring.

## Client Go subset

`Init`, `Update`, `Subscriptions`, `Destroy`, commands, and view expressions
compile a growing Go subset: field access, indexing, slicing, map literals,
`len`, `delete`, `append`, assignments, `++`/`--`, `if`, range loops, non-type
switches, procedure calls in commands, `gothic.Tick`, `gothic.Latest`,
subscription helpers, Go duration constants such as `time.Second`, built-in
messages such as `gothic.CommandFailed` and `gothic.Resize`, and command
closures. `gothic generate` reports unsupported expressions with source
context.
