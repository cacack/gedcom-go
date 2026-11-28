// Command genonce writes merge's table of the tags a structure may hold at
// most once (merge/once_gen.go) from the vendored specification files (see
// internal/specgrammar). It is run by go generate in the merge package:
//
//	go generate ./merge
//
//	go run ./internal/cmd/genonce [-spec DIR] [-out FILE]
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/cacack/gedcom-go/v3/internal/specgrammar"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run generates the table as flags in args say and returns the exit code,
// writing any error to stderr.
func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("genonce", flag.ContinueOnError)
	flags.SetOutput(stderr)
	spec := flags.String("spec", "../testdata/spec", "directory holding the vendored gedcom-* specification files")
	out := flags.String("out", "once_gen.go", "file to write")
	if err := flags.Parse(args); err != nil {
		return 2
	}

	src, err := specgrammar.GenerateOnce(*spec)
	if err == nil {
		err = os.WriteFile(*out, src, 0o600)
	}
	if err != nil {
		fmt.Fprintln(stderr, "genonce:", err)
		return 1
	}
	return 0
}
