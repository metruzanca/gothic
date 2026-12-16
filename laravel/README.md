# gothic/laravel

The Laravel Go adapter for [gothic](https://github.com/metruzanca/gothic). It
runs a gothic app inside a [Laravel Go](https://laravel.com/go) application.
Laravel keeps routing, middleware, sessions, CSRF, validation, models, queues,
mail, and the HTML shell. gothic owns the page, the update loop, procedures,
and assets.

The package is named `gothiclaravel` so it can sit beside Laravel's own package:

```go
import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/laravel"
	laravel "go.laravel.com"
)
```

## Install

The module is pre-release and follows gothic `main`:

```sh
go get github.com/metruzanca/gothic/laravel@main
```

Add the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	laravelgothic "github.com/metruzanca/gothic/laravel"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{laravelgothic.New()},
	}
}
```

`New()` registers the packaged layout and serves the client runtime and
generated modules at `/_gothic/`.

## Render a page

```go
func page(r *web.Request) *web.Response {
	head.Merge(r.Context(), head.Head{Title: "Counter"})
	return laravelgothic.Page(r, Model{})
}
```

The packaged view is `gothic::app`. It renders `{{head}}` and the app markup.
Override it by publishing or creating `resources/views/vendor/gothic/app.html`.

Use `Markup` when the application already owns the layout, and `PageWithProps`
to build a page model from typed props.

## Procedures

Register generated procedures on the Laravel router:

```go
RegisterProcedures(laravelgothic.NewRegistrar(route), procedures{})
```

Each procedure becomes `POST /_gothic/rpc/<name>` in the web group, so it gets
the session, CSRF protection, validation, error handling, and tracing. The
package re-exports the core types, errors, and helpers app route code needs:
`Model`, `Msg`, `Cmd`, `Component`, `RPCService`, `Invalid`, `Errorf`,
`Session`, `User`, `RouteURL`, and `Fail`.

A procedure takes one typed argument or none. An argument with a `Rules` method
is validated by Laravel before the procedure runs. Procedures also accept
url-encoded forms for no-JavaScript fallback.

See the [Laravel guide](https://gothic.run/guides/laravel) for the full guide
and the TodoMVC example in `example/todomvc`.

## Development

```sh
(cd laravel && go test ./...)
(cd laravel/example/todomvc && go test ./...)
```

The example module is pre-release and uses a local replace back to this module.
The root `gothic` checkout has a generated-files and test task in `mise.toml`.
