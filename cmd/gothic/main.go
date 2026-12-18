// Command gothic generates client JavaScript and Go glue from plain Go views.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/metruzanca/gothic/internal/compile"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "generate":
		if err := runGenerate(os.Args[2:], os.Stdout); err != nil {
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

func runGenerate(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	noMinify := fs.Bool("no-minify", false, "write readable JavaScript without minification")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: gothic generate [--no-minify] [path]")
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	return compile.Generate(root, out, compile.Options{NoMinify: *noMinify})
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gothic <generate [--no-minify] [path]|dev [--no-minify] [path]>")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gothic:", err)
	os.Exit(1)
}
