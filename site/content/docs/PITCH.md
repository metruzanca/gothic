# gothic

**Plain Go views. Server-rendered HTML. Surgical client-side DOM updates. No JavaScript tax.**

gothic is the UI part of a full-stack Go app. It brings the pieces you would
otherwise use Next.js for: server rendering, hydration, client state, typed
server functions, documents, and assets, added to the backend you already run.

## The gap

HTMX makes server-driven UI simple until an interface needs client state, a
dropdown, inline editing, or a progress indicator. Then you reach for
JavaScript and a second codebase. gothic closes that gap without introducing a
second language or a template syntax.

## What gothic is

Views are ordinary Go functions using `github.com/metruzanca/gothic/html` for elements, `html/attr` for attributes, and `html/event` for events.
Application state follows Bubble Tea's Model-View-Update loop. One build renders
on the server and compiles `Init`, `Update`, commands, and the view to
JavaScript for the browser. There is no WebAssembly, no virtual DOM, and no npm
on the happy path.

```go
func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("app")},
		html.Input(html.Attr{
			attr.Value(m.Draft),
			event.OnInput(func(e gothic.Event) gothic.Msg {
				return DraftChanged{Text: e.TargetValue()}
			}),
			event.OnEnter(PostClicked{}),
		}),
		html.Button(html.Attr{event.OnClick(PostClicked{})}, html.Static("Post")),
		html.Ul(nil, html.For(m.Messages, func(message Message, i int) gothic.Component {
			return html.Keyed(i, html.Li(nil, html.Text(message.Text)))
		})),
	)
}
```

## The pipeline

```
app.go + main.go
    |
gothic generate
    |-- app_gothic.js   compiled Init/Update/commands, render, dispatch
    |-- app_gothic.go   embed, module registration, procedures, client stubs
    |
go build
    |-- one binary serves HTML, runtime, modules, and procedures
```

## Why plain Go

- Standard `go build`, `go vet`, and gopls check views.
- No custom grammar, tree-sitter parser, or language server to maintain.
- Components are Go functions and Go types.
- Explicit event messages and explicit data flow are easy for people and agents
  to read.

## How it fits together

- **Go-first views.** A small `html` builder renders on the server and compiles
  to JavaScript for the browser.
- **Shared view AST, two targets.** Server output and client bindings stay in
  step through deterministic markers.
- **Compiled DOM bindings.** Updates patch text, attributes, branches, and
  keyed lists directly.
- **Full hydration.** The client adopts server HTML instead of rebuilding it.
- **Typed procedures.** Server functions become generated Go registrars and
  typed client calls.
- **Host-agnostic.** Bring Laravel Go with `gothic/laravel`, or any chi or
  `net/http` server you own.

## Status

Early, working proof of concept. Server rendering, hydration, the update loop,
typed procedures, pure and stateful components, conditionals, keyed lists,
routing helpers, documents, a UI kit, and browser interop work end to end.
