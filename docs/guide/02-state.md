# 02 State and commands

The application follows Bubble Tea's Model-View-Update loop:

```go
type Model interface {
	Init() Cmd
	Update(Msg) (Model, Cmd)
	View() Component
}
```

`Msg` is `any`, `Cmd` is `func() Msg`, and `Update` returns the next model and
an optional command.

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
html.Button(html.Attrs{html.OnClick(Increment{})}, html.Static("Increment"))
html.Input(html.Attrs{
	html.Value(model.Draft),
	html.OnInput(func(e gothic.Event) gothic.Msg {
		return DraftChanged{Text: e.TargetValue()}
	}),
})
```

## Commands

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

## Procedures

Declare server functions on an interface embedding `gothic.RPCService`:

```go
type Procedures interface {
	gothic.RPCService
	Ping(ctx context.Context) (string, error)
	AddTodo(ctx context.Context, args AddTodoArgs) error
}
```

`gothic generate` emits `RegisterProcedures` and client stubs. Register the
implementation in your host. Calls are sent as same-origin JSON to
`/_gothic/rpc/<Name>`.

## State serialization

The model is serialized into the page with `encoding/json`. Tag fields with
`json:"-"` or implement `GothicState() any` to control what the client receives.

## Client Go subset

`Init`, `Update`, commands, and view expressions compile a growing Go subset:
field access, indexing, slicing, map literals, `len`, `delete`, `append`,
assignments, `++`/`--`, `if`, range loops, non-type switches, procedure calls,
and command closures. `gothic generate` reports unsupported expressions with
source context.
