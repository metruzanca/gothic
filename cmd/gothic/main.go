// Command gothic generates client JavaScript and Go glue from plain Go views.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/metruzanca/gothic/internal/compile"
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
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gothic <generate [path]|dev [path]>")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gothic:", err)
	os.Exit(1)
}
