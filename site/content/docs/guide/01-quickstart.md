# 01 Quickstart

This chapter gets a working app on screen and walks through the whole loop: a
model, a view, and messages.

Gothic views are ordinary Go functions using `github.com/metruzanca/gothic/html` for elements, `html/attr` for attributes, and `html/event` for events.
One build renders on the server and compiles state and views to JavaScript for
the browser.

## Create a project

```sh
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/metruzanca/gothic
go install github.com/metruzanca/gothic/cmd/gothic@latest
```

Write `app.go` with the model, messages, `Update`, and view functions, and
`main.go` with the host server. `gothic generate .` writes:

- `app_gothic.js`: compiled `Init`, `Update`, commands, DOM bindings, and
  render code.
- `app_gothic.go`: small glue for `//go:embed`, module registration, procedure
  registration, and client procedure stubs.

Commit both generated files. Generated JavaScript is minified by default. Pass
`--no-minify` to `gothic generate` or `gothic dev` when you need to read the
generated code while debugging.

## Your first app

In `app.go`:

```go
package main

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

In `main.go`, mount the app on a standard library mux:

```go
package main

import (
	"log"
	"net/http"

	"github.com/metruzanca/gothic"
)

func main() {
	app := gothic.NewApp(Model{})
	mux := http.NewServeMux()
	mux.Handle("GET /_gothic/{path...}", gothic.Assets())
	mux.HandleFunc("GET /{path...}", func(w http.ResponseWriter, r *http.Request) {
		if err := app.RenderDocument(w, r, gothic.DefaultDocument()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Run `gothic generate .` and `go run .`. During development, `gothic dev .`
watches Go files, regenerates, rebuilds, and soft-reloads the browser while
keeping model, form, focus, scroll, and stateful component state.

## What happened

- `View` is a pure Go method of the model.
- The server renders the initial HTML from the hand-written Go view, adds
  hydration markers, and serializes the model into a state script in the page.
- The generated JavaScript module adopts the server DOM instead of rebuilding
  it, binds events, runs `Init` when the model defines it, and dispatches
  messages to `Update`.
- On each message, `Update` returns the next model and an optional command. The
  runtime patches only the changed text, attributes, branches, and keyed list
  rows. There is no virtual DOM.
- `go build`, `go vet`, and gopls check views as ordinary Go. `gothic generate`
  reports subset or hydration errors with file, line, source excerpt, and a
  hint.

Next: [State and commands](02-state.md).
