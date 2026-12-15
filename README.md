<p align="center">
  <img src="assets/gothic-wordmark.svg" alt="Gothic" width="260">
</p>

Gothic is the UI part of a full-stack Go app. It gives you the pieces you would
otherwise use Next.js for: server rendering, hydration, client state, typed
server functions, documents, and assets, added to the backend you already run.

Views are ordinary Go functions that build HTML with `github.com/metruzanca/gothic/html`.
One build renders on the server and compiles `Init`, `Update`, commands, and the
view to JavaScript for the browser. There is no custom template syntax, no
WebAssembly, and no npm on the happy path.

Keep your server, router, sessions, auth, and database. Gothic is not a server,
a router, or an auth system. Bring the backend you already run:

- **Laravel Go** with [laravel-gothic](https://github.com/metruzanca/laravel-gothic).
- **Cathedral**, the in-house minimalist chi host with sessions, auth, and
  runnable examples.
- **Your own backend**: mount gothic on any chi or `net/http` server with
  `gothic.Handler`, `gothic.PageHandler`, and `gothic.Assets`.

## Goals

- **Full-stack UI in Go** Server rendering, hydration, client state, and
  server calls from one language.
- **Plain Go views** Standard Go tooling, type checking, and editor support.
- **No virtual DOM** Compiled bindings patch text, attributes, branches, and
  keyed lists directly.
- **For humans and AI agents** Explicit data flow, readable output, and errors
  with source context and hints.

## A taste

```go
package app

import (
	"context"

	"github.com/metruzanca/gothic"
	. "github.com/metruzanca/gothic/html"
)

type Model struct {
	Count       int
	ServerCount int
	History     []string
}

type Increment struct{}
type IncrementServerClicked struct{}
type ServerIncremented struct{ Count int }
type ServerFailed struct{ Message string }

type Procedures interface {
	gothic.RPCService
	IncrementServer(ctx context.Context) (int, error)
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case Increment:
		m.Count++
		m.History = append(m.History, "client")
	case IncrementServerClicked:
		return m, func() gothic.Msg {
			count, err := IncrementServer()
			if err != nil {
				return ServerFailed{Message: err.Error()}
			}
			return ServerIncremented{Count: count}
		}
	case ServerIncremented:
		m.ServerCount = msg.Count
		m.History = append(m.History, "server")
	case ServerFailed:
		m.History = append(m.History, msg.Message)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return App(m)
}

func App(model Model) gothic.Component {
	return Main(
		Attrs{Class("app")},
		H1(nil, Static("Hello, gothic")),
		Div(
			Attrs{Class("counters")},
			Button(
				Attrs{OnClick(Increment{})},
				Static("Client count: "), Text(model.Count),
			),
			Button(
				Attrs{OnClick(IncrementServerClicked{})},
				Static("Server count: "), Text(model.ServerCount),
			),
		),
	)
}
```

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

## Components

Pure components are regular Go functions taking props and returning a
`gothic.Component`:

```go
func Badge(props BadgeProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attrs{html.Class("badge")},
		html.Text(props.Text),
		html.Children(children...),
	)
}
```

Stateful components are islands: a model type with `Init`, `Update`, `Load`,
and `View` methods, plus a constructor that calls `html.Island` or
`html.IslandProps`. The UI kit under `ui/` shows pure and stateful components
in plain Go.

## Development

`gothic dev .` watches Go files, regenerates, rebuilds, and soft-reloads the
browser while keeping model, form, focus, scroll, and stateful component state.

## UI kit

```sh
go get github.com/metruzanca/gothic/ui
```

See [ui/README.md](ui/README.md) and the Gothicbook demo in
[cathedral/examples/gothicbook](https://github.com/metruzanca/cathedral/tree/main/examples/gothicbook).

## Hosts

- [Cathedral](https://github.com/metruzanca/cathedral): reference host,
  sessions, auth, and examples.
- [laravel-gothic](https://github.com/metruzanca/laravel-gothic): Laravel Go
  integration.

## Learn more

Guide:

- [Quickstart](docs/guide/01-quickstart.md)
- [State and commands](docs/guide/02-state.md)
- [Components](docs/guide/03-components.md)
- [Routing and documents](docs/guide/04-routing.md)
- [Browser interop](docs/guide/05-browser.md)
- [Long lists](docs/guide/06-long-lists.md)
- [Architecture](docs/guide/07-architecture.md)

Reference:

- [Views reference](docs/SYNTAX.md)
- [Modules](docs/MODULES.md)
- [Known limitations](docs/KNOWN_LIMITATIONS.md)
- [Roadmap](docs/PLAN.md)
- [Releasing](docs/RELEASING.md)
