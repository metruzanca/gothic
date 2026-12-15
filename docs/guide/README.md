# Guide

Gothic is the UI part of a full-stack Go app. Views are ordinary Go functions
that build HTML with `github.com/metruzanca/gothic/html`. One build renders on
the server and compiles state and views to JavaScript for the browser, with no
WebAssembly and no npm on the happy path.

Bring a backend: [Cathedral](https://github.com/metruzanca/cathedral) is the
minimalist in-house host, [laravel-gothic](https://github.com/metruzanca/laravel-gothic)
runs gothic inside Laravel Go, and any chi or `net/http` server can mount gothic
directly.

This guide is meant to be read in order.

1. [Quickstart](01-quickstart.md)
2. [State and commands](02-state.md)
3. [Components](03-components.md)
4. [Routing and documents](04-routing.md)
5. [Browser interop](05-browser.md)
6. [Long lists](06-long-lists.md)
7. [Architecture](07-architecture.md)

If you prefer to learn by reading code, Cathedral's `examples/` directory has
working apps for every feature in this guide. For the full reference, keep
[SYNTAX.md](../SYNTAX.md) open.
