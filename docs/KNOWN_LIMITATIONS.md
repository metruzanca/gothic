# Known limitations

This page records limits that are deliberate for the current design. They are
not bugs and are not hidden compatibility paths. Each one has a known workaround
or a planned follow-up.

## Page-scoped state

Page apps are stateful components, not independent App packages.

- A page model, props, and view live in the same package as the root App.
- Page components can call the app's procedures, but they cannot declare their
  own.
- There is no keep-alive policy. Navigating away destroys the page model, the
  DOM, and the state script.
- Back navigation starts the page fresh. State is not cached unless the app
  stores it outside the page model.
- The root App still owns the route, the shell, and any state shared by all
  pages.

Workarounds:

- Keep shared state in the root App.
- Persist page state outside the page model, for example in `localStorage` or a
  server session, and restore it in `Load` or `Init`.
- Use the `virtual` module for long lists that should not keep every row in the
  DOM.

## Procedures

Procedures are declared once per app.

- A page or component can call a procedure declared on the app's `Procedures`
  interface.
- A page or component cannot declare its own procedure interface.
- Procedure names share one server registry. Pages do not get separate
  namespaces.

Workaround: group page-specific procedures on the single app interface and
document the naming convention.
Streaming procedures are supported by the standard `gothic.RPC` and
`gothic.Handler` hosts. The Laravel adapter rejects them with
`streaming_not_supported`.


## Component loaders

`Load` initializes a stateful component model from the server.

- `Load` is supported on app-local components only.
- External library components cannot define `Load` yet.
- The app must call the generated `RegisterComponentLoaders(reg)` in `main.go`.
- `Load` replaces the initial `PropsChanged{Initial: true}` seeding.
- On server rendering, `Load` needs the request carried by the host render call (`App.Render`,
  `App.RenderDocument`, or `WriteDocument`). Rendering a component with a bare `context.Background()`
  gives `Load` a nil request.
- If `Load` fails on the client, the initial model is kept, `Init` still runs,
  and `Update` receives `gothic.LoadFailed`. There is no built-in loading or
  error view.

Workarounds:

- Use props and `PropsChanged{Initial: true}` when the data is already available
  to the parent.
- Have the component fetch through a procedure in `Init` and render its own
  loading and error state.
- Keep server loaders on page components in the app package.

## Nested app islands

Cross-package app islands are not implemented.

- A nested app cannot yet live in its own package with its own module and
  procedure namespace.
- There is no app manifest, lazy module loading, or per-app document ownership.
- The current page pattern uses stateful components in the app package.

Workaround: keep page components in the app package. Split independent sections
into separate mounted apps only when a full page load between sections is
acceptable.

## Generated output

- One app model and one `App` view per package.
- View functions compile a Go subset for the browser; see
  [Views reference](SYNTAX.md#client-go-subset).
- There are no source maps. Generated JavaScript is minified by default; use
  `gothic generate --no-minify` or `gothic dev --no-minify` to inspect it.
- There is no formatter for generated JavaScript output.

## UI composition limits

Gothic has no component context by design. State flows from the app model
through explicit values and props and returns as messages, as recorded in
[ADR 0001](adr/0001-no-component-context.md). Compound primitives therefore take
embeddable state values such as `ui.TabsState` and pass the whole state to each
part instead of hiding shared state behind providers.

- Stateful component children must render in one static region.
- Popup positioning uses the native Popover API and CSS anchor positioning;
  browsers without anchor positioning fall back to centered popovers.
- Advanced typeahead and focus management beyond roving arrow-key navigation
  are still being expanded as primitives are refined.

See [context.plan.md](archive/context.plan.md) for the historical alternatives that were considered.
