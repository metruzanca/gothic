# Guide

Gothic is the UI part of a full-stack Go app. Views are ordinary Go functions
that build HTML with `github.com/metruzanca/gothic/html` and its `attr` and
`event` subpackages. One build renders on
the server and compiles state and views to JavaScript for the browser, with no
WebAssembly and no npm on the happy path.

Bring a backend: [gothic/laravel](https://github.com/metruzanca/gothic/tree/main/laravel)
runs gothic inside Laravel Go when you want sessions, auth, CSRF, validation,
and routing handled for you. Otherwise mount gothic on chi or `net/http` and
keep your own minimal Go stack.

This guide is meant to be read in order.

1. [Quickstart](01-quickstart.md)
2. [State and commands](02-state.md)
3. [Components](03-components.md)
4. [Routing and documents](04-routing.md)
5. [Browser interop](05-browser.md)
6. [Procedures](06-procedures.md)
7. [Effects and subscriptions](07-effects.md)

If you prefer to learn by reading code, the repository's `examples/` directory
has working apps for every feature in this guide. For the full reference, keep
[SYNTAX.md](../SYNTAX.md) open.
