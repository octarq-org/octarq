package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/octarq-org/octarq/server/internal/scaffold"
)

func runNewCommand(args []string) int {
	fs := flag.NewFlagSet("octarq new", flag.ContinueOnError)
	var opts scaffold.AppOptions
	fs.StringVar(&opts.Dir, "dir", "", "output directory (default: <app>)")
	fs.StringVar(&opts.Module, "module", "", "Go module path (default: github.com/you/<app>)")
	fs.StringVar(&opts.Version, "octarq-version", "", "octarq module version for go.mod (default: "+scaffold.DefaultOctarqVersion+")")
	fs.BoolVar(&opts.Force, "force", false, "overwrite a non-empty output directory")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: octarq new <app> [flags]")
		fmt.Fprintln(os.Stderr, "\nScaffolds a standalone octarq application repository.")
		fmt.Fprintln(os.Stderr)
		fs.PrintDefaults()
	}

	var name string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name = args[0]
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 0 {
			fs.Usage()
			return 2
		}
	} else {
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() != 1 {
			fs.Usage()
			return 2
		}
		name = fs.Arg(0)
	}
	opts.Name = name

	created, err := scaffold.GenerateApp(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "octarq new: %v\n", err)
		return 1
	}
	dir := opts.Dir
	if dir == "" {
		dir = strings.TrimSpace(opts.Name)
	}
	fmt.Printf("Scaffolded app %q in %s/\n", strings.TrimSpace(opts.Name), dir)
	for _, f := range created {
		fmt.Printf("  %s\n", f)
	}
	fmt.Printf("\nNext:\n  cd %s && go mod tidy && go build ./cmd/server\n", dir)
	return 0
}
