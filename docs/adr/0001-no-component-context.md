# No component context

Gothic has one data flow: state lives in the app model, flows down through props
and explicit state values, and changes return as messages. We do not provide a
component context provider or consumer. Context introduces a second, hidden
channel between components and weakens the Elm-style model that keeps Gothic
predictable for humans and agents. Shared state for compound primitives is an
explicit value embedded in the app model and passed to the parts that need it.
Self-contained widgets may own transient local state in their component model
and report meaningful changes as messages.
