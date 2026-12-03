// Command gothic generates Go and JavaScript from .gth source files and serves
// the Gothic language server.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/metruzanca/gothic/internal/compile"
	"github.com/metruzanca/gothic/internal/lsp"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "generate":
		root := "."
		if len(os.Args) > 2 {
			root = os.Args[2]
		}
		if err := compile.Generate(root, os.Stdout); err != nil {
			fail(err)
		}
	case "dev":
		if err := runDev(context.Background(), os.Args[2:]); err != nil {
			fail(err)
		}
	case "lsp":
		if err := lsp.Run(context.Background(), os.Stdin, os.Stdout); err != nil {
			fail(err)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gothic <generate [path]|dev [path]|lsp>")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gothic:", err)
	os.Exit(1)
}
