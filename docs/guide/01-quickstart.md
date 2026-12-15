# 01 Quickstart

This chapter gets a working app on screen and walks through the whole loop: a
model, a view, messages, and a server call.

Gothic views are ordinary Go functions using `github.com/metruzanca/gothic/html`.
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

- `app_gothic.js`: compiled `Update`, commands, and DOM bindings.
- `app_gothic.go`: small glue for `go:embed`, module registration, procedure
  registration, and client procedure stubs.

Commit both generated files.

## Your first app

In `app.go`:

```go
package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type Model struct {
	Count   int
	History []string
}

type Increment struct{}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
		m.History = append(m.History, "click")
	}
	return m, nil
}

func (m Model) View() gothic.Component { return App(m) }

func App(model Model) gothic.Component {
	return html.Main(
		html.Attrs{html.Class("app")},
		html.H1(nil, html.Static("Hello, gothic")),
		html.Button(
			html.Attrs{html.OnClick(Increment{})},
			html.Static("Count: "), html.Text(model.Count),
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

Run `gothic generate .` and `go run .`.

## What happened

- `App` is a pure Go function of the model.
- The server renders the initial HTML and serializes the model into the page.
- The generated JavaScript adopts the server DOM, binds events, runs `Update`,
  and patches only the changed nodes.
- `go build` type-checks the view. There is no custom template syntax.

Next: [State and commands](02-state.md).
