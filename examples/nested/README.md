# Nested stateful components

A stateful `Dashboard` component contains three stateful `Counter` children:

- one static child,
- one child inside an `if` branch,
- keyed children in a `for` list.

Each counter keeps its own state. The branch child resets when the branch
closes. List children keep their state while items update. A counter emits its
message straight to the App.

A stateful `Panel` component also accepts caller-owned children:

- one static panel with an input and text,
- one panel inside an `if` branch,
- keyed panels in a `for` list.

The panel owns its open state. The child input and text still read the App
model and dispatch App messages. The panel refreshes its child region whenever
its own state changes.

Run it:

```sh
go run .
```

Then open <http://localhost:8080>.

What to try:

1. Increment the static counter, alpha, and beta.
2. Add a list child and increment it. Existing children keep their state.
3. Toggle the branch child, increment it, then toggle it off and on. Its state
   resets because the branch unmounts.
4. Pick a counter. The App shows the picked label, even though the message came
   from a nested child.
5. Toggle the dashboard. The whole nested tree unmounts and resets.
6. Type in the slotted panel input. Every panel child text updates, including
   the branch and list panels.
7. Toggle a list panel and rotate the list. The open state moves with the key,
   while the child text follows the new item.
