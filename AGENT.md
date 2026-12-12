## Rules

- Use [Conventional Commits](https://www.conventionalcommits.org/).
- Releases are initiated by the user only.
- Use `templ` as the language identifier in Markdown code fences for gothic
  code. Do not use `gothic` or `gth` for now.

## No legacy paths

- There is one supported way to do each thing. Do not keep old syntax, APIs, or
  configuration for compatibility.
- When a feature changes, migrate every call site, example, test, and doc in the
  same change, then delete the old code path. Do not add shims, deprecation
  notes, or "older X still works" wording.
- Example: components take a props struct. Individual-prop components are not
  supported and must not be reintroduced.

## Scope

gothic is the UI layer: the parser, generator, client runtime, components,
hydration, documents, `route`, `dom`, the CLI, the language server, and the
mountable render and asset handlers. It owns no router, server, session, auth,
or middleware.

The chi server, middleware, CSRF, health checks, HTTP helpers, `gothicest`,
sessions, auth, and the runnable examples live in
[cathedral](https://github.com/metruzanca/cathedral). Do not add server code
back to this module.

## Repositories

The project is four repositories plus the editor support:

- [cathedral](https://github.com/metruzanca/cathedral): the reference host,
  chi server, sessions, auth, test server, and runnable examples.
- [laravel-gothic](https://github.com/metruzanca/laravel-gothic): the Laravel Go
  integration and its TodoMVC example.
- [gothic.run](https://github.com/metruzanca/gothic.run): the documentation
  site. Its `pages/` directory holds site-owned guides such as
  `/guides/laravel`.
- `tree-sitter-gothic` and `zed-gothic`: editor support, described below.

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

`mise exec -- golangci-lint fmt` applies gofmt and goimports, so it also fixes
import order. CI runs the same commands plus a formatter diff check.

For the nested modules, also run:

```sh
(cd ui && go test ./...)
(cd browser && go test ./...)
(cd virtual && go test ./...)
```

Regenerate `.gth` artifacts with `go run ./cmd/gothic generate ./ui` when source
changes affect the generated files.

Commit generated files (`*_gothic.go` and `*_gothic.js`) next to their `.gth`
source. Generated Go uses `//go:embed` for its sibling JavaScript, so the
generated files must exist at build time.

## Editor repositories

Editor support is split across two sibling repositories:

- [tree-sitter-gothic](https://github.com/metruzanca/tree-sitter-gothic): the
  tree-sitter grammar for `.gth` files. It is forked from
  `vrischmann/tree-sitter-templ`.
- [zed-gothic](https://github.com/metruzanca/zed-gothic): the Zed extension. It
  pins a grammar revision and launches `gothic lsp`.

The language server lives in this repository at `internal/lsp` and starts with
`gothic lsp`.

When view syntax changes, update `parser`, `generator`, and the language server
together. Then update the grammar and its corpus tests. After pushing the
grammar, bump the pinned revision in `zed-gothic`.

Editor verification, when those repositories are checked out beside this one:

```sh
(cd ../tree-sitter-gothic && npx tree-sitter test)
(cd ../zed-gothic && cargo build --target wasm32-wasip1 --release)
```

## Releases

See [docs/RELEASING.md](docs/RELEASING.md) for the module release process.
