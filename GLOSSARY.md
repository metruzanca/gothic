# Gothic

Gothic is a UI layer that compiles one application and its views into a server
renderer and a client update loop. This glossary fixes the language used to
describe that model.


## Application

**Application (App)**:
One Model-View-Update program: an app model, its root view, its procedures, and
the path it is mounted at.
_Avoid_: Project, site, program

**Root view**:
The app model's `View` method, compiled as the root of the client view tree.
_Avoid_: App view, root component, page, layout

**App model**:
The single model in an application, implementing `Update` and `View`, with an
optional `Init`.
_Avoid_: Store, global state, root state

**State**:
The data carried by a model at one point in time.
_Avoid_: Store, context

**App mount**:
Registering an application on the server at a path so it serves that path and
its descendants.
_Avoid_: Attach, bind, deploy

**Document**:
The HTML shell, including head, metadata, icons, and stylesheets, that wraps a
rendered application or component.
_Avoid_: Page, layout, template

**Procedure**:
A server function declared on the application's `Procedures` interface and
callable from client commands.
_Avoid_: Endpoint, API method, action

**Loader**:
The generated client-side procedure that runs a stateful component's `Load`
when that component mounts after hydration.
_Avoid_: Fetch, initializer, bootstrap

**RPC**:
The JSON-over-HTTP transport the client uses to call procedures.
_Avoid_: API, endpoint, procedure

## Views and components

**View**:
A Go function from a model or props to markup, written with the `html` builder
and its `attr` and `event` subpackages, and compiled for both server and client.
_Avoid_: Template, render function, markup

**Component**:
A named Go view function called from another view.
_Avoid_: Widget, element, control

**Pure component**:
A component whose output depends only on its props, with no model or update
loop of its own.
_Avoid_: Stateless component, functional component, dumb component

**Stateful component**:
A component that owns a component model with its own `Update` and optional
`Init`.
_Avoid_: Smart component, island, widget

**Component model**:
The model owned by a stateful component instance.
_Avoid_: Local state, child state, store

**Instance**:
One mounted occurrence of a stateful component, with its own component model
and lifecycle.
_Avoid_: Island, node, widget

**Mount**:
The start of a stateful component instance's lifecycle, when the instance is
created and first rendered.
_Avoid_: Hydrate, attach, initialize

**Unmount**:
The end of a stateful component instance's lifecycle, when its model is
discarded and late command results are ignored.
_Avoid_: Destroy, detach, teardown

**Dispose**:
Ending an app or component lifetime by aborting in-flight work, clearing
timers, stopping subscriptions, and running the optional `Destroy` method.
_Avoid_: Teardown, cleanup

**Lifetime**:
The cancellation and resource scope owned by one app or one component
instance, spanning its commands, timers, procedure calls, and subscriptions.
_Avoid_: Scope, context

**Props**:
The struct of values passed from a caller to a component.
_Avoid_: Arguments, attributes, parameters

**Children**:
Caller-authored markup passed into a component through `gothic.Children` and
rendered by that component.
_Avoid_: Slot, content, inner markup

**Child region**:
The single position in a component's view where its children are rendered.
_Avoid_: Slot, outlet, portal

**Caller scope**:
The lexical view context that owns a child's expressions, variables, and
events, wherever the child is rendered.
_Avoid_: Parent scope, outer scope, component scope

**Controlled component**:
A component whose state is owned by its caller and passed in through props.
_Avoid_: Stateless component, dumb component

**Uncontrolled component**:
A component that owns its own state and reports changes through messages.
_Avoid_: Self-managed component, independent component

**Compound part**:
One of several components designed to be composed under a shared parent, such
as a tab trigger under a tab group.
_Avoid_: Subcomponent, slot, widget

**Primitive**:
An exported headless component or component family from `ui`.
_Avoid_: Widget, control, base component, kit component

**Kit component**:
A styled component from `kit` that wraps one or more primitives.
_Avoid_: Primitive, styled primitive, widget

**Primitive state**:
The mutable state of one primitive instance, embedded in the app model and
updated by the primitive's `Update` method.
_Avoid_: Context, store, child state

**Headless**:
Shipping markup and behavior without CSS, class names, or visual styling.
_Avoid_: Unstyled, bare

## Data flow

**Message (Msg)**:
Any Go value delivered to a model's `Update`, and the unit of change in an
application.
_Avoid_: Event, action, signal

**Event**:
A DOM event binding in a view that produces a message.
_Avoid_: Handler, listener, callback

**Action**:
A message supplied to a component through props and emitted back to the
application by that component.
_Avoid_: Callback, event, signal

**Command (Cmd)**:
A client-side unit of work that produces a message when it finishes.
_Avoid_: Task, effect, job

**Command failure**:
The message the runtime delivers when a command throws or rejects, represented
by `gothic.CommandFailed`.
_Avoid_: Error event, crash

**Runtime error**:
The message the runtime delivers when `Update` throws, represented by
`gothic.RuntimeError`. Render errors are reported directly instead of delivered
as messages.
_Avoid_: Panic, crash

**Load failure**:
The message a stateful component receives when its loader RPC fails,
represented by `gothic.LoadFailed`.
_Avoid_: Loader error event

**Subscription**:
A declarative external event source returned by a model's `Subscriptions`
method, started and stopped as model state changes.
_Avoid_: Watcher, listener, stream

**Streaming procedure**:
A procedure whose server method returns a receive channel of message structs
and whose client stub returns `gothic.Stream` for `gothic.OnStream`. Channel
elements reach `Update` as messages and stream failures arrive as
`gothic.StreamFailed`.
_Avoid_: Socket, connection, subscription (alone)

**Dispatch**:
Delivering a message to a model's update loop.
_Avoid_: Send, emit, fire

**Emit**:
The command a stateful component uses to send a message to the application.
_Avoid_: Dispatch, bubble, forward

**Update loop**:
The repeated cycle of receiving a message, running `Update`, replacing the
model, updating the DOM, and running the returned command.
_Avoid_: Event loop, render loop

**Update**:
The model method that handles one message and returns the next model and an
optional command.
_Avoid_: Reducer, handler

**Init**:
The optional model method that returns the command to run when a model starts.
_Avoid_: Constructor, setup, start

**PropsChanged**:
The message a stateful component receives when its props change, with
`Initial` marking the first delivery.
_Avoid_: Props update, re-render signal

**Location**:
The current URL path, query, and hash, delivered to the application as
`LocationChanged`.
_Avoid_: Route, URL state, path

**Route pattern**:
A slash-separated path template with `:` captures, matched by the `route`
package.
_Avoid_: Route, path, URL

**Route link**:
An internal anchor marked `route` that changes the location without a page
load.
_Avoid_: Link, anchor, navigation

**Page component**:
A stateful component that owns the state for one route and is replaced when
the route changes.
_Avoid_: Page, screen, view

**Shell**:
The persistent part of the root view that surrounds the current page component.
_Avoid_: Layout, chrome, frame

**Request-scoped model**:
An app model built from the incoming request so a deep link server-renders the
right state.
_Avoid_: Per-request model, dynamic model

## Rendering and delivery

**Hydration**:
The client process of adopting server-rendered DOM, restoring serialized
state, and binding dynamic parts instead of rebuilding the page.
_Avoid_: Rehydration, takeover, boot

**Adoption**:
The first hydration step: attaching to existing server-rendered nodes instead
of creating new ones.
_Avoid_: Reuse, takeover

**Generated module**:
The JavaScript file emitted next to the Go view package and served by the
application.
_Avoid_: Bundle, client script, module (alone)

**Go module**:
One independently versioned set of Go packages in the project, such as core,
`ui`, or `browser`.
_Avoid_: Package, library, module (alone)

**State script**:
The JSON script element that carries a model's serialized state into the page
for hydration.
_Avoid_: State blob, initial data, payload

**Marker**:
A comment or structural node emitted into server HTML so the client can find
and patch one dynamic value.
_Avoid_: Anchor, sentinel, placeholder

**Client Go subset**:
The portion of Go that the compiler can lower to JavaScript in `Init`,
`Update`, `Subscriptions`, `Destroy`, commands, and views.
_Avoid_: Dialect, client language, mini Go

**Headless test surface**:
The `__gothicTest` export of a generated module loaded without a document,
exposing `model`, `send`, `flush`, and `dispose` for tests.
_Avoid_: Mock DOM, test harness

**Renderable**:
A Go value that writes HTML to an `io.Writer`, represented in code by
`gothic.Component`.
_Avoid_: Component, view, template
