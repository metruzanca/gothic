# For React and Redux developers

Gothic and classic Redux share the same mental model: one store of application
state, actions that describe what happened, pure reducers that compute the next
state, and views that render from state. Gothic calls this pattern
Model-View-Update (also known as The Elm Architecture), inherited from Bubble
Tea. If you have written a typed Redux app, the loop should feel familiar.

## Redux and React to Gothic

| React or Redux | Gothic |
| --- | --- |
| Redux store state | `Model` |
| Action constants and action creators | Message values, usually empty or small Go structs |
| Reducer with `switch (action.type)` | `Update` with a Go type switch |
| `dispatch(action)` from a component | Event attributes such as `event.OnClick(Increment{})` |
| `redux-thunk` or middleware | A command returned from `Update`, or `gothic.Batch` and `gothic.Sequence` |
| `mapStateToProps` or `useSelector` | Fields read directly from the model in `View` |
| JSX elements | `html` element functions with `html.Attr` |
| Props and children | Props structs and `...gothic.Component` children |
| `useState` or `useReducer` | A stateful island component with its own model and update loop |
| `useEffect` and `fetch` | `Init`, commands, subscriptions, and procedures |
| `items.map` with a key | `html.For` with `html.Keyed` |
| React context | Props and messages, with no provider tree |

## The counter in Redux and Gothic

Classic Redux with TypeScript often looks like this, before you even wire up
the store, selectors, and component props:

```ts
type CounterState = { count: number };

const INCREMENT = "INCREMENT";
type IncrementAction = { type: typeof INCREMENT };
type CounterAction = IncrementAction;

const initialState: CounterState = { count: 0 };

function counterReducer(
  state: CounterState = initialState,
  action: CounterAction,
): CounterState {
  switch (action.type) {
    case INCREMENT:
      return { ...state, count: state.count + 1 };
    default:
      return state;
  }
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

Model-View-Update has a little more ceremony than React hooks: messages are
explicit types, and `Update` returns both the next model and a command. Compared
with classic Redux in TypeScript, though, Gothic is much less verbose. There are
no action constants, discriminated union types, object spreads, reducers
wrapped in `combineReducers`, store setup, selectors, or `connect` calls. A Go
struct is the action, a type switch is the reducer, and the returned model is
the next state.

## How do I?

### Render HTML and text

**In React**, you write JSX and interpolate expressions with braces.

**In Gothic**, element functions take an attribute list and children. Use
`html.Static` for constant text and `html.Text` for values that can change:

```go
html.Div(
	html.Attr{attr.Class("card")},
	html.H2(nil, html.Static("Counter")),
	html.P(nil, html.Text(m.Count)),
)
```

### Handle events

**In React**, event props call callbacks that update state or dispatch actions.

**In Gothic**, event attributes carry messages that the runtime dispatches to
`Update`. Handlers that need browser event data use a closure:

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

### Keep state in components

**In React**, local state lives in hooks such as `useState` and `useReducer`.

**In Gothic**, the app model owns application state. For local state that should
reset when a widget unmounts, use a stateful island component with its own
model, `Update`, and `View`:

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

### Render lists

**In React**, you map over items and give each element a `key`.

**In Gothic**, `html.For` renders the list and `html.Keyed` sets its
reconciliation key:

```go
html.Ul(nil, html.For(m.Items, func(item Item, _ int) gothic.Component {
	return html.Keyed(item.ID, html.Li(nil, html.Text(item.Label)))
}))
```

### Fetch data and run effects

**In React**, you use `useEffect` for fetching and syncing with external state.

**In Gothic**, `Init` and `Update` return commands. A command is a
`func() gothic.Msg` closure that does work and returns a message. Commands run
in the browser, and server work goes through typed procedures:

```go
type Loaded struct{ Items []Item }
type LoadFailed struct{ Message string }

func (m Model) Init() gothic.Cmd {
	return func() gothic.Msg {
		items, err := ListItems()
		if err != nil {
			return LoadFailed{Message: err.Error()}
		}
		return Loaded{Items: items}
	}
}
```

`ListItems` is a generated procedure stub. Declare it on your app's procedures
interface and handle `Loaded` and `LoadFailed` in `Update`. Timers use
`gothic.Tick` or `gothic.Every`, and superseded requests use `gothic.Latest`.
See [Procedures](/guide/procedures) and
[Effects and subscriptions](/guide/effects).

## Differences to be aware of

- **State is explicit and central.** There are no hooks or dependency arrays.
  Application state lives in the model, and local widget state lives in an
  island.
- **No virtual DOM.** The server renders HTML and the generated client patches
  text, attributes, branches, and keyed rows directly.
- **No store library or provider tree.** Props and messages carry data down and
  back up.
- **Server calls are typed.** Procedures replace hand-written JSON endpoints
  and fetch boilerplate.
- **Server rendering and hydration are built in.** The same Go view renders the
  first response, then the browser adopts it.
- **No JavaScript build toolchain.** Views, state, and commands are Go. The
  build emits the client module from the same code.

## Where to go next

- [Quickstart](/guide/quickstart)
- [State and commands](/guide/state)
- [Components](/guide/components)
- [Procedures](/guide/procedures)
- [Views reference](/syntax)

Other cheatsheets:

- [For Lustre developers](/cheatsheets/lustre)
- [For Bubble Tea developers](/cheatsheets/bubbletea)
