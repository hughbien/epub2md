// Package cli is the imperative shell around the pure stages: it parses
// flags into model.Options, reads the epub file, runs epub parsing and
// Markdown rendering, writes the result and extracted images, and maps every
// failure to an exit code. All I/O arrives as writers or happens on the file
// named by the flags, so tests never spawn a process.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/hbien/epub2md/internal/convert"
	"github.com/hbien/epub2md/internal/epub"
	"github.com/hbien/epub2md/internal/model"
)

// Run is the whole command: argv without the program name in, exit code out.
// Usage problems exit 2, an unreadable or invalid epub exits 1, success 0.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if err != nil {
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

	progress := stderr
	if opts.Quiet {
		progress = io.Discard
	}
	if err := execute(opts, stdout, progress); err != nil {
		_, _ = fmt.Fprintln(progress, err)
		if opts.Quiet {
			_, _ = fmt.Fprintln(stderr, err)
		}
		return 1
	}
	return 0
}

// execute converts one epub: read, parse, render, write. Errors carry the
// "epub2md:" prefix so they read as one stderr line no matter the source.
func execute(opts model.Options, stdout, progress io.Writer) error {
	data, err := os.ReadFile(opts.File)
	if err != nil {
		return fmt.Errorf("epub2md: %w", err)
	}
	book, err := epub.Parse(data)
	if err != nil {
		return fmt.Errorf("epub2md: %s: %w", opts.File, err)
	}

	markdown := convert.Render(book, opts)

	if opts.Images != "" {
		if err := extractImages(book.Images, opts.Images); err != nil {
			return err
		}
	}

	destination := "stdout"
	out := stdout
	if opts.Output != "" {
		file, err := os.Create(opts.Output)
		if err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
		if err := writeAll(file, markdown); err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
		if err := file.Close(); err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
		destination = opts.Output
	} else {
		if err := writeAll(out, markdown); err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
	}

	_, _ = fmt.Fprintf(progress, "epub2md: wrote %d chapters to %s\n", len(book.Chapters), destination)
	return nil
}

func writeAll(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	return err
}

// extractImages mirrors the book's image manifest into dir, keeping each
// image at its zip-relative path so the Markdown references stay valid.
// Paths that would escape dir are skipped: a hostile epub never writes
// outside the directory the user asked for.
func extractImages(images map[string][]byte, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("epub2md: %w", err)
	}
	for name, data := range images {
		rel := path.Clean(name)
		if rel == "." || path.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, "../") {
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("epub2md: %w", err)
		}
	}
	return nil
}

// errUsage marks a bad invocation whose message has already been written to
// stderr, so the caller only has to choose the exit code.
var errUsage = errors.New("usage")

// flagNames holds each option's names, shorthand first. Parsing and the help
// printer both read it, so the aliases cannot drift apart.
var flagNames = struct {
	Output, Images, TOC, Wrap, Quiet []string
}{
	Output: []string{"o", "output"},
	Images: []string{"i", "images"},
	TOC:    []string{"t", "toc"},
	Wrap:   []string{"w", "wrap"},
	Quiet:  []string{"q", "quiet"},
}

func parseFlags(args []string, stderr io.Writer) (model.Options, error) {
	var opts model.Options

	fs := flag.NewFlagSet("epub2md", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, "usage: epub2md [flags] book.epub\n\nflags:\n")
		printFlagDefaults(stderr, fs)
	}

	stringVar(fs, &opts.Output, flagNames.Output, "write Markdown to `file` instead of stdout")
	stringVar(fs, &opts.Images, flagNames.Images, "extract images into `dir` (default: drop them)")
	boolVar(fs, &opts.TOC, flagNames.TOC, "emit a table of contents at the top")
	intVar(fs, &opts.Wrap, flagNames.Wrap, "hard-wrap paragraphs at `n` columns (0 = no wrapping)")
	boolVar(fs, &opts.Quiet, flagNames.Quiet, "suppress progress output")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return model.Options{}, flag.ErrHelp
		}
		return model.Options{}, errUsage
	}

	// The flag package stops at the first non-flag argument; the README's
	// usage allows flags after the file name, so positionals are pulled out
	// as they appear and parsing resumes around them.
	var positional []string
	remaining := args
	for {
		if err := fs.Parse(remaining); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return model.Options{}, flag.ErrHelp
			}
			return model.Options{}, errUsage
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		remaining = rest[1:]
	}

	switch len(positional) {
	case 0:
		return model.Options{}, reportUsage(stderr, "missing epub file argument")
	case 1:
		opts.File = positional[0]
	default:
		return model.Options{}, reportUsage(stderr, "expected one epub file, got %d arguments", len(positional))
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

// printFlagDefaults prints the flag list. Unlike flag.PrintDefaults, the
// description lives on the long name only; the shorthand row just points at
// its long form.
func printFlagDefaults(stderr io.Writer, fs *flag.FlagSet) {
	aliases := make(map[string]string)
	for _, names := range [][]string{
		flagNames.Output, flagNames.Images, flagNames.TOC, flagNames.Wrap, flagNames.Quiet,
	} {
		aliases[names[0]] = names[1]
	}
	fs.VisitAll(func(f *flag.Flag) {
		name, usage := flag.UnquoteUsage(f)
		line := "  -" + f.Name
		if name != "" {
			line += " " + name
		}
		if long, ok := aliases[f.Name]; ok {
			_, _ = fmt.Fprintln(stderr, line+" shorthand for -"+long)
			return
		}
		_, _ = fmt.Fprintf(stderr, "%s\n    \t%s\n", line, strings.ReplaceAll(usage, "\n", "\n    \t"))
	})
}
