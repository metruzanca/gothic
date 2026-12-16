# Effects

Shows timers, cancellable commands, subscriptions, and command failures.

```sh
go run .
```

- Typing in the search field restarts a 300ms `gothic.Tick` wrapped in
  `gothic.Latest`, then calls the `Search` procedure and cancels superseded
  calls.
- Starting the clock declares a `gothic.Every` subscription from
  `Model.Subscriptions`. Stopping it removes the timer through the runtime
  subscription diff.
- Running the failing check calls the `Check` procedure without handling its
  error. The runtime catches the rejected command and dispatches
  `gothic.CommandFailed` to `Update`.
