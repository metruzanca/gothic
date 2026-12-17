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

## Effects and subscriptions

Timers, cancellable commands, command failures, subscriptions, and lifecycle
cleanup are covered in [Effects and subscriptions](07-effects.md).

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
subscription helpers including `gothic.OnStream`, Go duration constants such as
`time.Second`, built-in messages such as `gothic.CommandFailed`,
`gothic.RuntimeError`, `gothic.LoadFailed`, `gothic.StreamFailed`, and
`gothic.Resize`, and command closures. `gothic generate` reports unsupported
expressions with source context.
