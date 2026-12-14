# Guide

Gothic is the UI part of a full-stack Go app. A `.gth` file is a superset of Go,
similar to Templ, that adds syntax sugar for views and state. One build compiles
to Go that renders the page on the server and JavaScript that updates it in the
browser, with no WebAssembly, covering the app pieces you would reach for
Next.js to get.
Bring a backend: [Cathedral](https://github.com/metruzanca/cathedral) is the
minimalist in-house host,
[laravel-gothic](https://github.com/metruzanca/laravel-gothic) runs gothic
inside Laravel Go, and any chi or `net/http` server can mount gothic directly.

This guide is meant to be read in order. Each chapter builds on the previous
one and ends with a working example.

1. [Quickstart](01-quickstart.md)
2. [State and commands](02-state.md)
3. [Components](03-components.md)
4. [Routing and documents](04-routing.md)
5. [Browser interop](05-browser.md)
6. [Long lists](06-long-lists.md)
7. [Architecture](07-architecture.md)

If you prefer to learn by reading code, Cathedral's `examples/` directory has
working apps for every feature in this guide. If you want the full grammar in
one place, keep [SYNTAX.md](../SYNTAX.md) open.
