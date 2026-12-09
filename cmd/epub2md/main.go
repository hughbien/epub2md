// Command epub2md converts an EPUB file to Markdown.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hbien/epub2md/internal/model"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if _, err := parseFlags(args, stderr); err != nil {
		switch {
		case errors.Is(err, flag.ErrHelp):
			return 0
		case errors.Is(err, errUsage):
			return 2
		default:
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return 0
}

// errUsage marks a bad invocation whose message has already been written to
// stderr, so the caller only has to choose the exit code.
var errUsage = errors.New("usage")

func parseFlags(args []string, stderr io.Writer) (model.Options, error) {
	var opts model.Options

	fs := flag.NewFlagSet("epub2md", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, "usage: epub2md [flags] book.epub\n\nflags:\n")
		fs.PrintDefaults()
	}

	stringVar(fs, &opts.Output, []string{"o", "output"}, "write Markdown to `file` instead of stdout")
	stringVar(fs, &opts.Images, []string{"i", "images"}, "extract images into `dir` (default: drop them)")
	boolVar(fs, &opts.TOC, []string{"t", "toc"}, "emit a table of contents at the top")
	intVar(fs, &opts.Wrap, []string{"w", "wrap"}, "hard-wrap paragraphs at `n` columns (0 = no wrapping)")
	boolVar(fs, &opts.Quiet, []string{"q", "quiet"}, "suppress progress output")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return model.Options{}, err
		}
		return model.Options{}, errUsage
	}

	rest := fs.Args()
	switch len(rest) {
	case 0:
		return model.Options{}, reportUsage(stderr, "missing epub file argument")
	case 1:
		opts.File = rest[0]
	default:
		return model.Options{}, reportUsage(stderr, "expected one epub file, got %d arguments", len(rest))
	}

	if err := opts.Validate(); err != nil {
		return model.Options{}, reportUsage(stderr, "%v", err)
	}
	return opts, nil
}

func reportUsage(stderr io.Writer, format string, args ...any) error {
	_, _ = fmt.Fprintf(stderr, "epub2md: "+format+"\n", args...)
	return errUsage
}

func stringVar(fs *flag.FlagSet, target *string, names []string, usage string) {
	for _, name := range names {
		fs.StringVar(target, name, *target, usage)
	}
}

func boolVar(fs *flag.FlagSet, target *bool, names []string, usage string) {
	for _, name := range names {
		fs.BoolVar(target, name, *target, usage)
	}
}

func intVar(fs *flag.FlagSet, target *int, names []string, usage string) {
	for _, name := range names {
		fs.IntVar(target, name, *target, usage)
	}
}
