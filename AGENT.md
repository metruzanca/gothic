## Rules

- Use [Conventional Commits](https://www.conventionalcommits.org/).
- Releases are initiated by the user only.
- Use `go` as the language identifier in Markdown code fences.

## No legacy paths

- There is one supported way to do each thing. Do not keep old syntax, APIs, or
  configuration for compatibility.
- When a feature changes, migrate every call site, example, test, and doc in the
  same change, then delete the old code path. Do not add shims, deprecation
  notes, or "older X still works" wording.
- Views are plain Go functions using `github.com/metruzanca/gothic/html`.

## Scope

gothic is the UI layer: the view compiler, client runtime, components,
hydration, documents, `route`, `dom`, the CLI, and the mountable render and
asset handlers. It owns no router, server, session, auth, or middleware.

The chi server, middleware, CSRF, health checks, HTTP helpers, `gothicest`,
sessions, auth, and runnable examples live in
[cathedral](https://github.com/metruzanca/cathedral). Do not add server code
back to this module.

## Repositories

- [cathedral](https://github.com/metruzanca/cathedral): reference host and examples.
- [laravel-gothic](https://github.com/metruzanca/laravel-gothic): Laravel Go integration.
- [gothic.run](https://github.com/metruzanca/gothic.run): documentation site.

For local checkouts, check commands, generated artifact paths, and the
multi-repo workflow, read [docs/REPOS.md](docs/REPOS.md).

## Verification

Before committing, run:

```sh
mise exec -- golangci-lint fmt
mise exec -- golangci-lint run ./...
go build ./...
go vet ./...
go test -count=1 ./...
node --check client/runtime/gothic.js
node --check client/dev/dev.js
```

For the nested modules, also run:

```sh
(cd ui && go test ./...)
(cd browser && go test ./...)
(cd virtual && go test ./...)
```

Regenerate view artifacts with `go generate ./...` or
`go run ./cmd/gothic generate <path>` when view code changes. Commit generated
`*_gothic.go` and `*_gothic.js` files next to their Go source. Generated Go is
small glue for `//go:embed`, module registration, procedure registrars, and
client procedure stubs.

## Releases

See [docs/RELEASING.md](docs/RELEASING.md).
