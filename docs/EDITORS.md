# Editor support

Gothic ships an editor-agnostic language server and a tree-sitter grammar. The
Zed extension bundles both.

## Language server

Install the CLI and run the server over stdio:

```sh
go install github.com/metruzanca/gothic/cmd/gothic@latest
gothic lsp
```

The server supports:

- diagnostics from the same compiler used by `gothic generate`,
- document symbols for views and Go declarations,
- folding ranges.

Diagnostics use unsaved buffer contents, so errors update before you save.

## Zed

The extension lives at [metruzanca/zed-gothic](https://github.com/metruzanca/zed-gothic).
It provides syntax highlighting, brackets, indentation, outline, and the
language server.

Until the extension is in the registry, install it as a dev extension:

1. Install the CLI with `go install github.com/metruzanca/gothic/cmd/gothic@latest`.
2. Make sure `gothic` is on `PATH`.
3. In Zed, run `zed: install dev extension` and select the `zed-gothic`
   checkout.

The extension resolves the server from `PATH`. If `gothic` is not found, it
reports an install hint.

## Grammar

The grammar lives at
[metruzanca/tree-sitter-gothic](https://github.com/metruzanca/tree-sitter-gothic).
It inherits the Go grammar and adds `view` declarations and Gothic markup.
Neovim, Helix, and other tree-sitter clients can use it directly.

## Other editors

VS Code and Neovim clients are not built yet. They can reuse `gothic lsp` and
the tree-sitter grammar.
