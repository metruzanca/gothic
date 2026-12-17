# Gothic views reference

Gothic views are ordinary Go functions built from three packages:

```go
import (
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)
```

`html` builds elements and holds the `html.Attr` list. `attr` builds individual
attributes, and `event` builds event bindings.

There is no custom template syntax. `go build`, `go vet`, and gopls check view
code normally.

## Root view

An app package defines `type Model`, `Update`, and a `View` method that returns
the root element. `Init` is optional:

```go
func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("app")},
		html.Text(m.Count),
	)
}
```

The root element must be an `html` element. The model follows Bubble Tea's
Model-Update pattern: `Msg` is `any`, `Cmd` is `func() Msg`.

## Elements and text

Constructors mirror HTML tags: `html.Div`, `html.Section`, `html.Header`,
`html.Footer`, `html.Main`, `html.Nav`, `html.Aside`, `html.Ul`, `html.Ol`,
`html.Li`, `html.P`, `html.Span`, `html.Strong`, `html.Em`, `html.A`,
`html.Button`, `html.Label`, `html.Input`, `html.Img`, `html.H1` to `html.H4`,
`html.Article`, `html.Pre`, `html.Code`, `html.Blockquote`, `html.Hr`,
`html.Table`, `html.Thead`, `html.Tbody`, `html.Tr`, `html.Th`, `html.Td`, and
`html.Tag` for custom tags.

- `html.Static("text")`: constant text with no client binding.
- `html.Text(expr)`: dynamic text bound to the client.

Text is HTML-escaped.

## Attributes

Pass `html.Attr{...}` as the first argument:

- `attr.Class("app")` and `attr.ClassIf(cond, "active")`
- `attr.Attr("name", "value")` for constant attributes
- `attr.Bind("name", value)` for dynamic attributes
- `attr.Value(v)`, `attr.Checked(v)`, `attr.Focus(v)`, `attr.Scroll(v)`
- `attr.Route()`, `attr.Visit()` on anchors

Dynamic `aria-*` and `data-*` values are omitted when empty.

## Events

Events dispatch Go message values. Handlers that need event data use a closure
receiving `gothic.Event`:

```go
event.OnClick(PostClicked{})
event.OnInput(func(e gothic.Event) gothic.Msg {
	return DraftChanged{Text: e.TargetValue()}
})
event.OnChange(func(e gothic.Event) gothic.Msg {
	return Toggled{Checked: e.TargetChecked()}
})
event.OnEnter(AddClicked{})
event.OnEscape(CancelEdit{})
event.OnBlur(SaveEdit{})
event.OnFocus(Opened{})
event.OnKeyNav(TabKey{Key: event.EventKey()})
event.OnKeyNavFunc(func(e gothic.Event) gothic.Msg { return Key{Key: e.Key()} })
event.OnScroll(func(e gothic.Event) gothic.Msg { return Scrolled{Top: e.TargetScrollTop()} })
event.OnMouseEnter(...), event.OnMouseLeave(...), event.OnMouseDown(...)
```

Direct-message helpers also exist when an event needs no event data.

## Conditionals, lists, and keys

```go
html.If(cond, thenComponent, elseComponent)

html.For(items, func(item T, index int) gothic.Component {
	return html.Keyed(item.ID, html.Li(nil, html.Text(item.Label)))
})
```

`html.Keyed` gives a list item or component its reconciliation key. Keyed
lists reuse DOM nodes by key.

## Pure components

A pure component is a Go function taking a props struct and returning an
`html` component. Components that accept children take a variadic
`children ...gothic.Component` parameter and render them with
`html.Children(children...)`. Props structs declare `gothic.Children` when they
accept children:

```go
func Badge(props BadgeProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attr{attr.Class("badge")},
		html.Text(props.Text),
		html.Children(children...),
	)
}
```

Call it with a props literal and optional children:

```go
Badge(BadgeProps{Text: model.Status}, html.Static("!"))
```

Pure components expand into the caller at compile time.

## Stateful components

A stateful component is a model type with `Update`, optional `Init`, optional
`Load`, and a `View` method, plus a constructor function calling `html.Island` or
`html.IslandProps`. Component names come from the model type by trimming the
`Model` suffix: `PanelModel` is `Panel`.

```go
type PanelModel struct{ Open bool }

func (m PanelModel) Update(msg gothic.Msg) (PanelModel, gothic.Cmd) {
	if _, ok := msg.(PanelToggled); ok {
		m.Open = !m.Open
	}
	return m, nil
}

func (m PanelModel) View(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.Section(
		html.Attr{attr.Class("panel")},
		html.H2(nil, html.Text(props.Title)),
		html.Slot(children...),
	)
}

func Panel(props PanelProps, children ...gothic.Component) gothic.Component {
	return html.IslandProps(PanelModel{}, props, children...)
}
```

Props structs for stateful components that accept children declare
`gothic.Children` and their `View` method renders `html.Slot(children...)` once
in a static position. Components use `html.Emit(msg)` in event expressions to
send a message to the parent application.

Stateful components mount when rendered, own their state, and unmount with
their branch or keyed row. Each component gets a state script in the page.
`Init` is optional and runs on mount when defined; props changes dispatch
`gothic.PropsChanged`.

## Load

A stateful component model can implement `Load` to seed state during server
rendering and through a generated loader RPC on client navigation:

```go
func (m PageModel) Load(ctx context.Context, r *http.Request) (PageModel, error)
func (m PageModel) Load(ctx context.Context, r *http.Request, props PageProps) (PageModel, error)
```

Call `RegisterComponentLoaders(reg)` in the host to register the generated
loaders when the app has local components with `Load`.

## Procedures

Declare server procedures on an interface embedding `gothic.RPCService`:

```go
type Procedures interface {
	gothic.RPCService
	Post(ctx context.Context, args PostArgs) (Message, error)
}
```

The generator emits `RegisterProcedures` and client stubs. Procedure calls work
from commands. Commands are `func() gothic.Msg` closures returned by `Init` or
`Update`; use `gothic.Batch` and `gothic.Sequence` to compose them. Procedures
that return a receive channel are streaming procedures whose generated stub
returns `gothic.Stream` for use with `gothic.OnStream` in `Subscriptions`.
For the client call pattern and server wiring with `gothic.ProcedureList` and
the Laravel adapter, see [Procedures](guide/06-procedures.md) in the guide.

No-JS forms can post url-encoded fields to `/_gothic/rpc/<Name>` when the
procedure takes one struct argument. Fields starting with `_` are reserved.

## Routing

Client navigation uses a `LocationChanged` message and `attr.Route()` on
anchors. `route.Params` and `route.Build` work on the server and client.
`attr.Visit()` performs a soft server page visit. Programmatic navigation uses
the `browser` package.

## Documents and browser interop

`App.RenderDocument` renders a full document with `gothic.Document`. `App.Render`
writes the markup fragment when the host owns the HTML shell. `browser` exposes
a small client-only API for alerts, logging, titles, localStorage, clipboard,
focus, reload, navigation, and measurements.

## Client Go subset

`Init`, `Update`, `Subscriptions`, `Destroy`, commands, and view expressions
compile a growing Go subset: field access, indexing and two-index slicing, map
literals and indexing, `len`, `delete`, `append`, assignments, `++`/`--`, `if`,
range loops over slices and maps with `break`/`continue`, non-type switches,
procedure calls in commands, `gothic.Tick`, `gothic.Latest`, subscription
helpers including `gothic.OnStream`, Go duration constants, built-in messages
such as `gothic.RuntimeError`, `gothic.LoadFailed`, and `gothic.StreamFailed`,
and command closures.
Three-index slices, `&^=`, labels, `goto`, `fallthrough`, and variable
declarations in view expressions are not supported.

## Diagnostics and tooling

View functions are Go functions, so `go build`, `go vet`, and gopls type-check
them. `gothic generate` reports subset or hydration errors with file, line,
column, source excerpt, and a hint.
