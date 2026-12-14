# gothic

**One language. Server-rendered HTML. Surgical client-side DOM updates. No JavaScript tax.**

gothic is the UI part of a full-stack Go app. It brings the pieces you would
otherwise use Next.js for, server rendering, hydration, client state, typed
server functions, documents, and assets, and lets you add them to the Go
backend you already run. Keep your server, router, sessions, auth, and
database. Use [Laravel Go](https://github.com/metruzanca/laravel-gothic) with
laravel-gothic, use [Cathedral](https://github.com/metruzanca/cathedral) as a
minimalist in-house host, or attach gothic to a chi or `net/http` server of
your own.

## The gap

HTMX made server-driven UI mainstream again. You render HTML on the server, swap
fragments, and skip most of the SPA stack.

Then the interface needs a counter, a dropdown, a form that updates state
without a round trip, or a progress indicator driven by a request. HTMX stops
short. You reach for JavaScript, then Alpine.js, then a build chain, and
suddenly the "one language" server app has a second language and a second
toolchain.

gothic closes that gap. Client interactivity becomes part of the component
language, compiled from the same source as your server render. The server, the
router, sessions, and auth are the host's job, so gothic can sit inside the
framework you already run.

## What gothic is

gothic uses a superset of Go, similar to
[templ](https://github.com/a-h/templ) and inspired by
[Bubble Tea](https://github.com/charmbracelet/bubbletea), to add syntax sugar
for views and state the way React and Svelte do in JavaScript. It compiles to
two targets, with no WebAssembly:

- **Go** that renders HTML on the server, and
- **JavaScript** that dispatches messages, runs `Update`, and performs
  fine-grained DOM updates in the browser.

No virtual DOM. No hand-written client modules. No npm on the happy path.

```go
// pingpong.gth, Go prelude
type Model struct{ Messages []string }

type PingClicked struct{}
type PongReceived struct{ Text string }
type PingFailed struct{ Message string }

type Procedures interface {
	gothic.RPCService
	Ping(ctx context.Context) (string, error)
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case PingClicked:
		m.Messages = append(m.Messages, "ping")
		return m, callPing
	case PongReceived:
		m.Messages = append(m.Messages, msg.Text)
	case PingFailed:
		m.Messages = append(m.Messages, msg.Message)
	}
	return m, nil
}

func callPing() gothic.Msg {
	pong, err := Ping()
	if err != nil {
		return PingFailed{Message: err.Error()}
	}
	return PongReceived{Text: pong}
}
```

```templ
// pingpong.gth, view
view App(model Model) {
	<div>
		<button onclick={ PingClicked{} }>Ping</button>
		<ul>
			for _, m := range model.Messages {
				<li>{ m }</li>
			}
		</ul>
	</div>
}
```

Application logic is ordinary Go built on Bubble Tea's Model-View-Update
pattern. Events dispatch messages. `Update` returns the next model and an
optional command. The view is a pure function of the model. Procedures are
declared as Go interfaces that embed `gothic.RPCService`, so there is no `rpc`
keyword. Clicking Ping appends `ping` immediately, runs the command, receives
`pong` or an error message, and updates the DOM. There is no `await`, no
JavaScript array syntax, and no separate client dialect.

## The pipeline

```
pingpong.gth + main.go
    |
gothic generate
    |-- pingpong_gothic.go   prelude + server render + View + procedure registrar
    |-- pingpong_gothic.js   compiled Init/Update/commands, render, dispatch
    |
go build / go run
    |-- the host serves the HTML, the runtime, the modules, and procedures
```

One binary. One build. The generated JavaScript is embedded with `go:embed` and
served by `gothic.Assets()`, with no separate deploy step.

## Why no virtual DOM

Generated code creates static DOM once and binds only the dynamic parts. State
changes patch the exact text node, attribute, or list that depends on them.
There is no tree diff to read around, no reconciliation to debug. The output is
small, readable, and close to the DOM you already know.

The client runtime stays tiny: text, list, branch, attribute, event, and RPC
helpers.

## How it fits together

- **Go-first syntax.** Loop headers, interpolations, and event expressions are
  parsed with Go's own parser. Embedded code reads like Go, not JavaScript.
- **Shared AST, two walkers.** The Go backend and the JavaScript backend consume
  the same parse tree, so server and client output cannot drift apart.
- **Compiled DOM bindings.** The compiler knows which expression feeds which
  text node, which condition owns which branch, and which key owns which list
  item. Updates patch those directly.
- **Full hydration.** The server emits markers. The client adopts the existing
  DOM instead of rebuilding it, so first paint is server HTML and interactivity
  attaches without a flash.
- **Typed procedures.** Server functions become generated Go registrars and
  typed client calls. The host decides where the routes live. The client uses
  same-origin JSON.
- **`net/http` at the core.** `App.Render` writes a markup fragment,
  `App.RenderDocument` writes a full page, and `gothic.Assets()` serves the
  runtime and modules. Any mux can mount them.

## What already works

Every feature below has tests in this repository.

- `gothic generate` emits Go and JavaScript.
- The application is Bubble Tea-style MVU: `Model`, `Msg`, `Cmd`, `Init`,
  `Update`, and a generated `View`.
- Messages are ordinary Go values. Commands are `func() Msg`.
- The host renders the initial model with hydration markers and serialized
  state.
- The client adopts the server DOM, binds events, runs `Update`, and patches
  text, attributes, branches, and keyed lists.
- Pure components compose views with typed props, in the same file or separate
  files, including children and caller-scoped events.
- Stateful components own their model, `Init`, `Update`, and view; they mount,
  update props, emit actions, run commands, and unmount.
- Page components own route-scoped state and are replaced when the route
  changes.
- `LocationChanged` and `route` links provide path-based URL state with
  pushState, back, and forward.
- Path patterns and parameters work through the `route` package on the server
  and in the browser.
- The separately versioned UI kit ships headless primitives: Button, Field,
  Checkbox, Switch, Tabs, Accordion, and a stateful Combobox.
- The `browser` module covers alerts, logging, titles, localStorage, clipboard,
  focus, reload, navigation, and element measurement.
- The `virtual` module keeps a 5,000 row model inside a small DOM window.
- Parse and compiler errors show the file, line, source excerpt, caret, and a
  hint.
- `gothic dev` watches sources, regenerates, rebuilds, and soft-reloads while
  keeping the model, form values, focus, scroll, and component state.
- Editor support ships as `gothic lsp`, the tree-sitter grammar, and the Zed
  extension.

The host side, including sessions, auth, middleware, health checks, and the
runnable examples, lives in Cathedral. The Laravel integration lives in
laravel-gothic.

## What comes next

1. Typed procedure argument validation, shared with the host.
2. `go/packages` type information for stronger compiler checks.
3. Manifest, content hashing, formatter, and source maps.
4. A server-routed page mode for hosts that want an Inertia-style page visit.

## Why this can work

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) proves
  Model-View-Update is idiomatic and production-ready in Go.
- [templ](https://templ.guide) proves server-rendered components with excellent
  tooling can win.
- Svelte, Solid, and Gea prove compile-time surgical DOM updates beat virtual
  DOM diffing for size and speed.
- Alpine and HTMX prove developers want reactivity without adopting a frontend
  framework.
- `go:embed` and modern ES modules remove the need for a bundler in the default
  path.

gothic is the missing combination: Bubble Tea's state model, templ-style views,
compiled DOM updates, and a single Go binary, hosted by the framework you
already use.

## Status

Early, honest, and working. The pipeline is real, the UI tests pass, and the
design decisions are documented. gothic grows its own compiler and may vendor
small, attributed pieces of templ code when they save real work. It does not
hard fork templ.

If you want a Go web UI where the client is not a second codebase, this is that
bet.
