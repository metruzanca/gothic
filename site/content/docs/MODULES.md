# Modules

Gothic is the UI part of a full-stack Go app, split into small Go modules
with independent versions. Core gothic contains the compiler, client runtime,
views, components, hydration, documents, `route`, `dom`, and the render and
asset handlers. It owns no server, router, session, or auth: bring Laravel Go
with `gothic/laravel`, or a chi or `net/http` server of your own.

| Module | Import path | Tag prefix | Depends on |
|---|---|---|---|
| Gothic | `github.com/metruzanca/gothic` | `vX.Y.Z` | standard library |
| UI primitives | `github.com/metruzanca/gothic/ui` | `ui/vX.Y.Z` | core |
| Kit | `github.com/metruzanca/gothic/kit` | `kit/vX.Y.Z` | core, ui |
| Browser | `github.com/metruzanca/gothic/browser` | `browser/vX.Y.Z` | standard library |
| Virtual | `github.com/metruzanca/gothic/virtual` | `virtual/vX.Y.Z` | standard library |
| Laravel | `github.com/metruzanca/gothic/laravel` | `laravel/vX.Y.Z` | core, Laravel Go |

Current releases:

| Module | Version |
|---|---|
| Core | `v0.6.0` |
| UI primitives | `ui/v0.5.0` |
| Kit | unreleased |
| Browser | `browser/v0.1.0` |
| Virtual | `virtual/v0.1.0` |
| Laravel | pre-release |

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

## UI primitives

```sh
go get github.com/metruzanca/gothic/ui
```

Headless primitives: `Button`, `Field`, `Form`, `Input`, `Checkbox`, `Switch`, `Tabs`,
`Accordion`, `Combobox`, `Popover`, `Dialog`, `Menu`, `Select`, and `Tooltip`.
State lives in embeddable values in the app model, such as `ui.TabsState` and
`ui.CheckboxState`; parts take the state value first and pick what they need.
Primitives ship markup and behavior, not CSS or icons.

Add the package to an app with:

```go
//gothic:components github.com/metruzanca/gothic/ui
```

## Kit

```sh
go get github.com/metruzanca/gothic/kit
```

Styled components, a themed stylesheet compiled with rocketwind, and default
icons from lucide-go. Kit consumes `ui` state types and messages directly.
Include the embedded stylesheet with `kit.StylesheetURL()` in
`gothic.Document.Styles`.

Add both component packages to an app with:

```go
//gothic:components github.com/metruzanca/gothic/ui
//gothic:components github.com/metruzanca/gothic/kit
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

## Laravel

`github.com/metruzanca/gothic/laravel` (package `gothiclaravel`) runs gothic
inside a Laravel Go application. Laravel owns routing, sessions, auth, CSRF,
validation, and persistence. The module lives in `laravel/` and has its own
release tag prefix, `laravel/vX.Y.Z`.

## Examples

Runnable examples live in `examples/`. They use chi and the gothic mountable
handlers instead of a custom host. Gothicbook is a nested static-site module deployed to the
Gothic UI Railway service.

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
- Kit: `kit/vX.Y.Z`
- browser: `browser/vX.Y.Z`
- virtual: `virtual/vX.Y.Z`

Tags are never moved or deleted. If a release is wrong, publish a new patch
version. Release core first when core changes, then the modules that depend on
it.
