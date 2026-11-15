# Page-scoped state

This example gives each route its own stateful page component:

- `HomePage` owns a draft input.
- `CounterPage` owns a counter and loads a server value.
- `ProfilePage` owns a name and calls the App procedure `Greeting`.

The root `App` owns only the current path and page name. When the route
changes, the old page component unmounts and its model is destroyed. The new
page mounts with a fresh model, and `Load` runs for it.

That keeps page state out of the root model. A page that is not visible has no
state in the DOM, no state script, and no component instance.

## What to try

1. Type a draft on the home page, open Counter, then return home. The draft is
   gone because the page was destroyed.
2. Increment the counter, leave, and return. The count resets, and the server
   start value loads again.
3. Open Profile, type a name, and press Greet. The page component calls the
   App procedure from its own command.
4. Open a deep link such as `/counter` directly. The server renders the page
   and `Load` runs before hydration.

Run it:

```sh
go run .
```

Then open <http://localhost:8080>.
