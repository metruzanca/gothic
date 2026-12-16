# Backends

Gothic is the UI part of a full-stack Go app. It renders on the server, hydrates
in the browser, and runs the update loop. A backend host provides routing,
sessions, auth, and data. Gothic does not ship a server or auth layer, so there
are two paths.

## Laravel Go

The [Laravel adapter](https://github.com/metruzanca/gothic/tree/main/laravel)
runs gothic inside a [Laravel Go](https://laravel.com/go) application. Choose
this when you want routing, middleware, sessions, auth, CSRF, validation,
models, mail, and the HTML shell handled for you. Gothic owns the page, the
update loop, and the procedure endpoints. Read the [Laravel guide](/guides/laravel).

## Your own Go backend

For a minimal stack, mount gothic directly on `net/http` or chi and keep your
own routing, sessions, auth, and storage. Here is the chi shape used by the
examples in `examples/`:

```go
r := chi.NewRouter()
r.Handle("/_gothic/*", gothic.Assets())
r.Method(http.MethodPost, "/_gothic/rpc/{name}", gothic.RPC(procedures))
r.Handle("/*", gothic.PageHandler(app, gothic.Document{Title: "My app"}))
```

On the standard library, without chi:

```go
mux := http.NewServeMux()
mux.Handle("GET /_gothic/{path...}", gothic.Assets())
mux.Handle("POST /_gothic/rpc/{name}", gothic.RPC(procedures))
mux.Handle("GET /{path...}", gothic.PageHandler(app, doc))
```

`gothic.Handler(app, procedures, doc)` composes the same three on a stdlib mux.
When you own the HTML shell, `App.Render` writes just the app markup and
`App.RenderDocument` writes a full page.

Procedures are declared in the app and registered with any
`gothic.ProcedureRegistrar`. Collect generated procedures with
`gothic.ProcedureList` when using the built-in RPC handler. With the Laravel
adapter, `gothiclaravel.NewRegistrar(route)` mounts them on the Laravel router.

## What stays yours

Your backend keeps:

- routing and middleware,
- sessions and auth,
- models, validation, and the database,
- mail, queues, and the rest of the server.

Gothic handles:

- server rendering and hydration,
- client state and the update loop,
- typed procedure calls,
- documents, modules, and assets.
