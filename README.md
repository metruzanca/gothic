<p align="center">
  <img src="assets/gothic-wordmark.svg" alt="Gothic" width="260">
</p>

Gothic is for building frontends in Go with a familiar Model-View-Update pattern
inspired by Charmbracelet's Bubble Tea.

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

Your Go views and update loop render on the server and compile to a small
JavaScript module for the browser, so pages load as server-rendered HTML and
then hydrate. Updates patch the DOM directly, with no virtual DOM.

## Procedures

Procedures are typed server functions called from the browser. Declare them on
one interface:

```go
type Procedures interface {
	gothic.RPCService
	IncrementServer(ctx context.Context) (int, error)
}
```

`gothic generate .` creates the typed `IncrementServer()` stub. Call it from
`Update` inside a command:

```go
case IncrementOnServer:
	return m, func() gothic.Msg {
		count, err := IncrementServer()
		if err != nil {
			return ServerFailed{Message: err.Error()}
		}
		return ServerIncremented{Count: count}
	}
```

See the [procedures guide](docs/guide/06-procedures.md) for the server side and
host wiring.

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
- **For humans and AI agents** Explicit data flow, readable output when
  debugging, and errors with source context and hints.

## Examples

Runnable examples live in [`examples/`](examples): Guestbook, components,
nested components, pages, TodoMVC, router, virtualized lists, effects, and
Gothicbook. Most use chi and standard `net/http`; Gothicbook builds a static
site.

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
