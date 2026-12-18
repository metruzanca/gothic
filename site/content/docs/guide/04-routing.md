# 04 Routing and documents

## Client routing

Define a `LocationChanged` message and mark anchors with `attr.Route()`:

```go
type LocationChanged struct {
	Path  string
	Query string
	Hash  string
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	if loc, ok := msg.(LocationChanged); ok {
		m.Path = loc.Path
		m.Page = pageForPath(loc.Path)
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.A(
		html.Attr{attr.Attr("href", "/about"), attr.Route()},
		html.Static("About"),
	)
}
```

The client dispatches `LocationChanged` on load, on link clicks, and on
`popstate`. The server chooses the initial state from the request.

## Path patterns

`route.Params` and `route.Build` work on server and client:

```go
params := route.Params("/todos/:id", msg.Path)
href, err := route.Build("/todos/:id", "id", "42")
```

`:name` captures one non-empty segment, `:name?` is an optional trailing
segment, and `*name` as the final segment captures the rest of the path.
`Params` takes a decoded path such as `r.URL.Path`; the client decodes location
path segments before dispatching `LocationChanged`. `Build` returns an encoded
path.

## Soft page visits

Mark an anchor with `attr.Visit()` to fetch the next page and swap the app
without a full document load. Back and forward fetch the page again. Use
`attr.Route()` for client-side state and `attr.Visit()` for server data.

## Programmatic navigation

Use the `browser` package from `Init`, `Update`, or commands:

```go
browser.Navigate("/about")
browser.Replace("/about")
browser.Back()
```

## Documents

`App.RenderDocument` renders a full HTML document:

```go
app := gothic.NewApp(NewModel())
err := app.RenderDocument(w, r, gothic.Document{
	Title:       "Gothicbook",
	Description: "A tiny design system demo.",
	Styles:      []string{"/style.css"},
})
```

`App.Render` writes only the markup fragment when the host owns the HTML shell.
Serve `gothic.Assets()` at `/_gothic/` for the runtime, generated modules, and
the dev client.

## Generated modules

`gothic generate .` writes the compiled client module beside `app.go`. The
generated Go glue embeds that module with `//go:embed`, registers it, and
registers procedures and component loaders. The module script URL is
content-hashed, and the client runtime resolves its own imports relative to the
generated module. `/_gothic/` is reserved for the framework paths.
