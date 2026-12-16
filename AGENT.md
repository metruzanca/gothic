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
- Views are plain Go functions using `github.com/metruzanca/gothic/html` for elements, `github.com/metruzanca/gothic/html/attr` for attributes, and `github.com/metruzanca/gothic/html/event` for events.

## Scope

gothic is the UI layer: the view compiler, client runtime, components,
hydration, documents, `route`, `dom`, the CLI, and the mountable render and
asset handlers. It owns no router, server, session, auth, or middleware.

This repository also contains the Laravel adapter in `laravel/`, runnable
examples in `examples/`, and the documentation site in `site/`. Core gothic
still owns no router, session, auth, or persistence; examples use chi and
standard `net/http`, and Laravel owns the backend in `laravel/`.

For local checkouts, generated artifact paths, and the repository layout, read
[docs/REPOS.md](docs/REPOS.md). The docs site has its own instructions in
[site/AGENT.md](site/AGENT.md).

## Verification

Before committing, run `mise run check`. It formats, lints, builds, vets, and
tests the core module and the nested modules, checks the client JavaScript, and
verifies the UI generated files are up to date.

Regenerate view artifacts with `go generate ./...` or
`go run ./cmd/gothic generate <path>` when view code changes. Commit generated
`*_gothic.go` and `*_gothic.js` files next to their Go source. Generated Go is
small glue for `//go:embed`, module registration, procedure registrars, and
client procedure stubs.

## Releases

See [docs/RELEASING.md](docs/RELEASING.md).
