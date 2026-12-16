# gothic roadmap

> Status: proof of concept on the v0 line. Views are plain Go functions using
> `github.com/metruzanca/gothic/html` and its `attr` and `event` subpackages.
> Stateful components are islands with
> their own models. The Laravel adapter lives in `laravel/`, and examples use chi
> and standard `net/http`.

## Overview

gothic compiles Go applications and views into:

- Go server rendering that runs the hand-written view functions, and
- JavaScript that dispatches messages, runs `Update`, and patches the DOM
  directly.

Goals:

- Fill the gap in HTMX-style workflows: client state, events, and asynchronous
  server calls without leaving Go.
- Keep server rendering and hydration.
- Avoid a virtual DOM.
- Compile to JavaScript, never WebAssembly, with no npm or bundler on the happy
  path.
- Stay host-agnostic and readable to people and AI agents.

## Application model

Following Bubble Tea:

```go
type Msg = any
type Cmd func() Msg

type Model interface {
	Update(Msg) (Model, Cmd)
	View() Component
}
```

- Messages are Go values handled with a type switch.
- Commands perform work and return a message.
- The model owns `Update`.
- Views are plain Go functions returning `gothic.Component`.

## Pipeline

```
app.go + main.go
    |
gothic generate
    |-- app_gothic.js              compiled client module
    |-- app_gothic.go              Go glue and procedure glue
    |-- app_components_gothic.js   stateful islands, when present
    |
go build
```

Server rendering executes the view functions directly. The generator translates
the view subset into the client compiler AST and emits JavaScript.

## Current modules

| Path | Purpose |
|---|---|
| `html/` | Plain Go view builder and server renderer |
| `internal/goview/` | Go view translator for the client compiler |
| `internal/compile/` | View package discovery and artifact generation |
| `generator/appjs/` | Go subset and view to JavaScript compiler |
| `client/runtime/` | Embedded runtime helpers |
| `cmd/gothic/` | `gothic generate` and `gothic dev` |
| `gothic.go` | Model, Cmd, App, Component, documents, assets |
| `route/` | Shared route matching and building |
| `dom/` | Shared attribute formatting |
| `browser/` | Curated client-only browser API |
| `virtual/` | Long-list window math |
| `ui/` | Headless UI primitives |
| `kit/` | Styled components, theme, icons |

## Next

- Broaden the client Go subset and improve generator diagnostics with type
  information.
- Add source maps and richer view builder helpers.
- Keep compound primitives controlled by embeddable app-model state. Gothic has
  no component context by design (see `docs/adr/0001-no-component-context.md`).
- Continue broadening accessible keyboard behavior and popup positioning
  fallbacks.
- Continue migrating hosts and examples as the v0 API settles.

Releases stay on v0 until the API is stable enough for other developers.
