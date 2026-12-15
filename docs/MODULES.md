# Modules

Gothic is the UI part of a full-stack Go app, split into small Go modules
with independent versions. Core gothic contains the compiler, client runtime,
views, components, hydration, documents, `route`, `dom`, and the render and
asset handlers. It owns no server, router, session, or auth: bring Laravel Go
with laravel-gothic, Cathedral, or a chi or `net/http` server of your own.

| Module | Import path | Tag prefix | Depends on |
|---|---|---|---|
| Gothic | `github.com/metruzanca/gothic` | `vX.Y.Z` | standard library |
| UI kit | `github.com/metruzanca/gothic/ui` | `ui/vX.Y.Z` | core |
| Browser | `github.com/metruzanca/gothic/browser` | `browser/vX.Y.Z` | standard library |
| Virtual | `github.com/metruzanca/gothic/virtual` | `virtual/vX.Y.Z` | standard library |

Current releases:

| Module | Version |
|---|---|
| Core | `v0.6.0` |
| UI kit | `ui/v0.5.0` |
| Browser | `browser/v0.1.0` |
| Virtual | `virtual/v0.1.0` |

## Core

```sh
go get github.com/metruzanca/gothic
```

The compiler, the client runtime, `Component`, `Model`, `Cmd`, `Msg`, `App`,
`Document`, the `route` package, and the `dom` helpers. This is the only
required module.

A host serves three things:

- `App.Render` for the app markup, or `App.RenderDocument` for a full page.
- `gothic.Assets()` for the runtime, generated modules, and the dev client.
- Generated procedures through a `gothic.ProcedureRegistrar`.

## UI kit

```sh
go get github.com/metruzanca/gothic/ui
```

Headless compound primitives: `Button`, `Field`, `Checkbox`, `Switch`,
`Tabs`, `Accordion`, and a stateful `Combobox`. The kit ships markup and
behavior, not CSS. Style parts with `data-part` and state with `data-*`.

Add the package to an app with:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

## Browser

```sh
go get github.com/metruzanca/gothic/browser
```

A curated, client-only surface for alerts, logging, titles, localStorage,
clipboard, focus, reload, navigation, and element measurement. Calls lower to
browser APIs in the generated JavaScript.

## Virtual

```sh
go get github.com/metruzanca/gothic/virtual
```

Headless window math for long lists. Use `WindowFor` for fixed rows and
`VariableWindow` or `WindowForRows` for measured rows. The view stays in your
app.

## Hosts

The server, sessions, auth, test server, and runnable examples live in
[cathedral](https://github.com/metruzanca/cathedral). The Laravel Go
integration lives in
[laravel-gothic](https://github.com/metruzanca/laravel-gothic).

## Local development

Use an untracked `go.work` file for local consumer development. Do not commit
`replace github.com/metruzanca/gothic => ...` lines in `go.mod`; they break CI
and Railway builds. `ui/go.work` points at the checkout for work inside the
gothic repository.

Hosts that consume gothic while it is unreleased should pin a pseudo-version
from `main` until the next core release.

## Versioning

Each module has its own tag:

- core: `vX.Y.Z`
- UI: `ui/vX.Y.Z`
- browser: `browser/vX.Y.Z`
- virtual: `virtual/vX.Y.Z`

Tags are never moved or deleted. If a release is wrong, publish a new patch
version. Release core first when core changes, then the modules that depend on
it.
