<p align="center">
  <img src="assets/gothic-wordmark.svg" alt="Gothic" width="260">
</p>

Gothic is the UI part of a full-stack Go app. It gives you the pieces you would
otherwise use Next.js for: server rendering, hydration, client state, typed
server functions, documents, and assets. Add it to the backend you already run.

## A taste

```go
package app

import (
	"github.com/metruzanca/gothic"
	. "github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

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
	return Main(
		Attr{attr.Class("app")},
		H1(nil, Static("Hello, gothic")),
		Button(
			Attr{event.OnClick(Increment{})},
			Static("Count: "), Text(m.Count),
		),
	)
}
```

## How it works

Views are ordinary Go functions that build HTML with `github.com/metruzanca/gothic/html`, with attributes and events in `html/attr` and `html/event`.
One build renders on the server and compiles `Init`, `Update`, commands, and the
view to JavaScript for the browser. There is no custom template syntax, no
WebAssembly, and no npm on the happy path.

`go build` checks views like any other Go code. `gothic generate .` emits only
the client JavaScript module and a small Go glue file for embed registration,
procedure registration, and client procedure stubs.

Render it from any handler:

```go
s := gothic.NewApp(Model{})

mux.Handle("GET /_gothic/{path...}", gothic.Assets())
mux.HandleFunc("GET /{path...}", func(w http.ResponseWriter, r *http.Request) {
	if err := s.RenderDocument(w, r, gothic.DefaultDocument()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
})
```

## Keep your backend

Keep your server, router, sessions, auth, and database. Gothic is not a server,
a router, or an auth system. There are two ways to integrate it:

- **Laravel Go** with `gothic/laravel`: Laravel handles routing, sessions, auth,
  CSRF, validation, and the HTML shell; gothic renders the pages and runs the
  update loop.
- **Your own Go backend**: mount gothic on any chi or `net/http` server with
  `gothic.Handler`, `gothic.PageHandler`, and `gothic.Assets`. You own routing,
  sessions, auth, and persistence.

## Goals

- **Full-stack UI in Go** Server rendering, hydration, client state, and
  server calls from one language.
- **Plain Go views** Standard Go tooling, type checking, and editor support.
- **No virtual DOM** Compiled bindings patch text, attributes, branches, and
  keyed lists directly.
- **For humans and AI agents** Explicit data flow, readable output, and errors
  with source context and hints.

## Components

Pure components are regular Go functions taking props and returning a
`gothic.Component`:

```go
func Badge(props BadgeProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attr{attr.Class("badge")},
		html.Text(props.Text),
		html.Children(children...),
	)
}
```

Stateful components are islands: a model type with `Init`, `Update`, `Load`,
and `View` methods, plus a constructor that calls `html.Island` or
`html.IslandProps`.

## Examples

Runnable examples live in [`examples/`](examples): Guestbook, components,
nested components, pages, TodoMVC, router, virtualized lists, effects, and
Gothicbook. Each uses chi and standard `net/http`.

## Laravel

The Laravel Go adapter lives in [`laravel/`](laravel). It is a separate Go module
(`github.com/metruzanca/gothic/laravel`) with package name `gothiclaravel`.

## Learn more

Guide:

- [Quickstart](docs/guide/01-quickstart.md)
- [State and commands](docs/guide/02-state.md)
- [Components](docs/guide/03-components.md)
- [Routing and documents](docs/guide/04-routing.md)
- [Browser interop](docs/guide/05-browser.md)
- [Procedures](docs/guide/06-procedures.md)
- [Effects and subscriptions](docs/guide/07-effects.md)

Reference:

- [Views reference](docs/SYNTAX.md)
- [Modules](docs/MODULES.md)
- [Known limitations](docs/KNOWN_LIMITATIONS.md)
- [Roadmap](docs/PLAN.md)
- [Releasing](docs/RELEASING.md)
