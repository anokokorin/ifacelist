package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	upOnly   bool
	noHeader bool
}

func parseOptions(args []string) (options, error) {
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	upOnly := fs.Bool("up-only", false, "show only interfaces that are up")
	noHeader := fs.Bool("no-header", false, "omit the header row")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	return options{upOnly: *upOnly, noHeader: *noHeader}, nil
}

func run(args []string, out io.Writer, list func() ([]iface, error)) error {
	opts, err := parseOptions(args)
	if err != nil {
		return err
	}
	records, err := list()
	if err != nil {
		return err
	}
	records = filterUp(records, opts.upOnly)
	return writeTable(out, records, !opts.noHeader)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, collectInterfaces); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
