# Context and Compound Parts Plan

Status: controlled compound parts, stateful children, component server loaders,
and page-scoped state are implemented. The context, scoped dispatch, and portal
milestones remain.

## Summary

Context support is blocked by four architectural gaps, not by a missing API.
The four gaps are real:

1. Stateful components cannot accept children.
2. Children render in the caller's scope, not the provider's.
3. Stateful components are isolated JavaScript islands.
4. There is no scoped dispatch.

The recommended design keeps children caller-owned and introduces a scoped
part contract plus DOM-published context. It avoids moving caller expressions
into the provider's module and avoids a deferred render closure over provider
state.

The implementation order is:

1. Controlled compound parts with pure components.
2. Stateful children and a scoped child region.
3. Context publication and reads.
4. Scoped dispatch and uncontrolled wrappers.
5. Portals.

## Where the current architecture stands

- The App view is expanded at compile time into a single root template.
- Pure components are expanded inline into the caller.
- Stateful components are separate JavaScript islands with their own module,
  model, `Init`, `Update`, `create`, `mount`, `updateProps`, and `destroy`.
- Stateful components cannot accept children. The parser rejects them.
- `emit` inside a stateful component goes to the App dispatch.
- Runtime helpers take `skipComponents` and skip nodes inside
  `data-gothic-component` boundaries. The `*Local` variants do not skip.
- The App module owns child expressions. The component module owns provider
  state.
- The previous slot implementation is in git history. It used a
  `data-gothic-slot` div and was removed in `54a889f`.

## Design decision: separate placement from evaluation

A provider needs to control **where** children appear, not **what** they
evaluate against.

- **Placement is deferred.** The provider's view decides the child region,
  including inside a conditional branch. It receives a child factory from the
  call site.
- **Evaluation stays caller-owned.** The factory closes over the App model,
  loop variables, props, and events, exactly as today.
- **Context is published on the provider's DOM boundary** and read at bind
  time by descendant bindings.

This removes the need to move App expressions into the component module or to
introduce a render closure over provider state. It keeps SSR and hydration
aligned with the existing island model.

### Child contract

A provider call site generates a child object:

```js
const c0Children = {
  build(scope) { /* returns a DOM fragment for client-created instances */ },
  bind(scope) { /* binds events and nested components once */ },
  update(scope) { /* re-runs text, attrs, classes, nested updateProps */ },
};
```

`create` and `mount` receive it. The provider publishes context, renders, then
calls `children.update(root)`.

For a static SSR instance, the children already exist in the DOM, so only
`bind` and `update` run.

The runtime needs a `region(root, marker)` helper so child bindings search only
the child region. Without it, marker ids from the caller module and provider
module can collide, and `skipComponents=false` can match the provider's own
nodes first.

## Minimal scope primitive

Build this as a runtime scope, not a global context stack:

1. A stateful props struct may embed `gothic.Children`. The component view
   renders `{ props.Children }` exactly once.
2. The SSR wrapper renders the child region between comments, for example
   `g:children:open` and `g:children:close`, and renders the caller's
   `gothic.Component` inside it.
3. Each provider wrapper holds an object of published context values, keyed by
   fully qualified Go type name.
4. A consumer reads the nearest ancestor boundary with that key. Nested
   providers override by proximity. No stack and no global registry. Element
   identity is the instance identity.
5. On provider state change, the provider updates its published values, then
   calls the child `update` callback. This is the re-render propagation path.
6. Nested providers that derive context from an outer provider need a
   `refresh()` call from the child update. `refresh()` re-renders the provider's
   own view, republishes, then updates its children. A coarse scoped re-render
   cascade is the right v1. Precise consumer subscriptions can come later.
7. `emitLocal(msg)` walks from the event target to the nearest
   `data-gothic-component` boundary and calls its dispatch. Keep `emit`
   targeting the App so existing behavior does not change.

### Typed intrinsics

Use a named Go struct as the context key. This avoids generics in the client
subset:

```go
type TabsContext struct {
    Active int
}
```

The compiler erases that to a string key in JavaScript. The provider syntax
publishes a `TabsContext` value. The consumer syntax reads one. The server side
stays real Go, so type checking happens there.

Context values must be JSON-serializable if they participate in SSR and
hydration. That is fine for active indexes, orientation, disabled flags, and
message values. Pointer, function, and channel values are client-only or
rejected.

## Controlled compound parts first

If "controlled" means pure parts with App-owned state, this needs no compiler
change. Pure components already accept children and message-valued props, and
pure expansion nests recursively. A controlled `Tabs` can be a pure wrapper
that renders its children, with each trigger receiving its own message and
active flag:

```templ
<Tabs>
    <TabsList>
        <TabsTrigger active={ model.Active == 0 } onclick={ TabClicked{Index: 0} }>One</TabsTrigger>
    </TabsList>
    <TabsPanel hidden={ model.Active != 0 }>Panel one</TabsPanel>
</Tabs>
```

That ships with UI kit work and docs only.

Two things could pull framework work forward:

- **Named slots**, if the layout needs separate regions rather than one child
  area. Avoid them for now.
- **Function-valued props**, if `onchange(index)` is wanted instead of one
  message per part. This is currently unsupported and needs generator work.
  Defer it.

The distinction that matters: if "controlled" means a **stateful** wrapper with
`value` and `onchange`, then it already needs stateful children,
function-valued props, and probably scoped dispatch. In that case it belongs
after the scope primitive.

## Page-scoped state (implemented)

The first state-bloat fix does not need cross-package nested apps. Page models
are stateful components:

- The root App owns only the route and shell state.
- Each page is a stateful component with its own model, `Init`, `Update`, and
  view.
- Switching routes unmounts the old page and destroys its model.
- A page's `Load(ctx, r, props)` initializes server state during SSR.
- When a page mounts after client navigation, the client calls the generated
  loader RPC before `Init`.
- Page components can call the app's procedures, so page logic stays with the
  page while server functions remain declared once.
- `examples/pages` demonstrates route-scoped state, server loaders, and page
  procedure calls.

Still future: cross-package app islands, per-app procedure namespaces, and
keep-alive policies.

## Milestones

### 1. Controlled kit

- Pure compound parts with a single child region.
- Explicit message props per part.
- No compiler changes.
- Update the UI kit, gothicbook, `docs/SYNTAX.md`, and
  `docs/guide/03-components.md`.
- Acceptance: controlled tabs and accordion work with App-owned state, SSR,
  hydration, and no new runtime scope code.

### 2. Stateful children (implemented)

- `gothic.Children` is allowed on stateful props.
- `{ props.Children }` renders exactly once in a static region.
- Call sites generate a `children` object with `build(region)` and
  `bind(region)`. The component stores it and calls `bind` on every render.
- The child region is a `<div data-gothic-children>` wrapper.
- Static positions, conditional branches, and keyed lists are supported.
- Children render inside the component wrapper on the server and hydrate.
- The `Panel` example in `examples/nested` is the test bed.
- No context yet.
- Acceptance: children survive and reset correctly through branches and keyed
  list changes, SSR children hydrate, unmount cleans up, child events still
  dispatch to the caller, and component state changes refresh the child region.
  Verified in the browser, including list rotation by key.

### 3. Context

- Add the typed provider and consumer intrinsics.
- Publish context values on the provider boundary.
- Read the nearest ancestor value at binding time.
- Hydrate context values from the server.
- Re-run child bindings on provider state change.
- Add coarse nested provider refresh.
- Acceptance: nested providers resolve nearest, conditional providers mount and
  unmount cleanly, keyed list providers stay isolated, derived context updates
  when the outer provider changes, and SSR values match hydrated values.

### 4. Scoped dispatch and uncontrolled wrappers

- Add `emitLocal(msg)` and the nearest-boundary walk.
- Keep `emit` as the App channel.
- Move `Tabs`, `Accordion`, and `Disclosure` to uncontrolled wrappers that own
  state and expose compound parts that read context and emit locally.
- Acceptance: `TabsTrigger` changes `Tabs` state without App involvement, and
  `Tabs` still emits to the App when it needs to.

### 5. Portals

- Separate design.
- Needs its own hydration, unmount, and identity rules.
- Do not fold this into the context work.

## Test matrix

Cover these explicitly:

- marker collisions inside the child region
- stale closures when keyed list items are reused
- provider hydration ordering
- nested provider propagation
- conditionally rendered provider slots
- branch re-entry resetting provider identity
- unmount stopping child updates and late command results
- SSR context values that do not round-trip through JSON
- multiple children placements, which must stay a compile error
- a stateful component that declares `gothic.Children` but never renders it
- a component that renders children without declaring `gothic.Children`

## Risks

- The Go-to-JavaScript compiler subset grows again. Context intrinsics must be
  special-cased before general expression lowering.
- Coarse scoped re-rendering can be expensive in deep provider trees. Accept it
  for v1 and measure before adding subscriptions.
- Context values with non-JSON types cannot hydrate and need an explicit error.
- Child factories close over caller locals. Keyed list reuse must refresh the
  factory, not just props.
- Marker ids are only unique per module. Region scoping is mandatory, not an
  optimization.
- The old slot code is a useful reference but should not be restored wholesale.

## Open questions

1. Does "controlled compound parts" mean pure parts with App-owned state, or a
   stateful wrapper with controlled `value` / `onchange`?
2. Should context be a public app-facing API, or an internal scope mechanism
   used only by the UI kit first?
