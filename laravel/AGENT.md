# gothic/laravel

The adapter that runs a gothic app inside a Laravel Go application.

- Package name: `gothiclaravel`. Module path: `github.com/metruzanca/gothic/laravel`.
- The `gothic` import in app code is the core module. Route and handler code
  imports this package as `laravelgothic` or `gothiclaravel`; the Laravel
  framework stays `laravel "go.laravel.com"`.
- `Page` renders into the packaged `gothic::app` view, which renders `{{head}}`.
- Generated procedures register through `gothic.ProcedureRegistrar`.
  `NewRegistrar(route)` mounts one `POST /_gothic/rpc/<name>` route per
  procedure in the Laravel web group.
- Assets live at `/_gothic/` in the bare group.
- Run tests from the root gothic checkout with `mise run check`, or directly
  with `go test ./...` in `laravel/` and `laravel/example/todomvc/`.
