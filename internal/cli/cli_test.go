package cli

import (
	"bytes"
	"encoding/base64"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

const (
	sampleEpub = "../../testdata/sample-epub2.epub"
	goldenMD   = "../../testdata/golden-sample-epub2.md"
	dotPNG     = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
)

func TestRunUsageExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"help via short flag", []string{"-h"}, 0, "usage:"},
		{"help via long flag", []string{"--help"}, 0, "usage:"},
		{"no positional argument", []string{}, 2, "missing epub file argument"},
		{"two positional arguments", []string{"a.epub", "b.epub"}, 2, "expected one epub file, got 2 arguments"},
		{"unknown short flag", []string{"-x", "book.epub"}, 2, "flag provided but not defined"},
		{"unknown long flag", []string{"--bogus", "book.epub"}, 2, "flag provided but not defined"},
		{"non-numeric wrap", []string{"-w", "wide", "book.epub"}, 2, "invalid value"},
		{"negative wrap", []string{"-w", "-1", "book.epub"}, 2, "wrap width must not be negative"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("Run(%q) = %d, want %d", tt.args, code, tt.wantCode)
			}
			if got := stderr.String(); !strings.Contains(got, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantStderr)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
		})
	}
}

func TestRunConvertsEpub(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{sampleEpub}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, want 0; stderr: %s", code, stderr.String())
	}
	want, err := os.ReadFile(goldenMD)
	if err != nil {
		t.Fatalf("reading golden: %v", err)
	}
	if stdout.String() != string(want) {
		t.Errorf("stdout =\n%q\nwant\n%q", stdout.String(), want)
	}
	if got := stderr.String(); !strings.Contains(got, "epub2md: wrote 3 chapters to stdout") {
		t.Errorf("stderr = %q, want the progress line", got)
	}
}

func TestRunWritesOutputFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "book.md")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{sampleEpub, "-o", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, want 0; stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("reading output file: %v", err)
	}
	want, err := os.ReadFile(goldenMD)
	if err != nil {
		t.Fatalf("reading golden: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("output file does not match the golden document")
	}
	if !strings.Contains(stderr.String(), "to "+out) {
		t.Errorf("stderr = %q, want the destination in the progress line", stderr.String())
	}
}

func TestRunQuiet(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{sampleEpub, "--quiet"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty with --quiet", stderr.String())
	}
}

func TestRunExtractsImages(t *testing.T) {
	assets := filepath.Join(t.TempDir(), "assets")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{sampleEpub, "-i", assets, "-q"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, want 0; stderr: %s", code, stderr.String())
	}

	got, err := os.ReadFile(filepath.Join(assets, "OEBPS", "images", "dot.png"))
	if err != nil {
		t.Fatalf("reading extracted image: %v", err)
	}
	want, err := base64.StdEncoding.DecodeString(dotPNG)
	if err != nil {
		t.Fatalf("decoding fixture png: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("extracted image does not match the fixture bytes")
	}
	if !strings.Contains(stdout.String(), "![dot](OEBPS/images/dot.png)") {
		t.Errorf("stdout misses the image reference: %q", stdout.String())
	}
}

func TestRunMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"missing.epub"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "missing.epub") {
		t.Errorf("stderr = %q, want it to name the file", stderr.String())
	}
	if strings.Contains(strings.TrimSuffix(stderr.String(), "\n"), "\n") {
		t.Errorf("stderr = %q, want a single line", stderr.String())
	}
}

func TestRunInvalidEpub(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "broken.epub")
	if err := os.WriteFile(broken, []byte("not an epub at all"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := Run([]string{broken}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "invalid epub") {
		t.Errorf("stderr = %q, want it to mention invalid epub", stderr.String())
	}
	if strings.Contains(strings.TrimSuffix(stderr.String(), "\n"), "\n") {
		t.Errorf("stderr = %q, want a single line", stderr.String())
	}
}

func TestParseFlagsShortAndLongForms(t *testing.T) {
	want := model.Options{
		File:   "book.epub",
		Output: "out.md",
		Images: "assets",
		TOC:    true,
		Wrap:   80,
		Quiet:  true,
	}

	short, err := parseFlags([]string{
		"-o", "out.md", "-i", "assets", "-t", "-w", "80", "-q", "book.epub",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseFlags(short) = %v, want nil", err)
	}
	if !reflect.DeepEqual(short, want) {
		t.Errorf("parseFlags(short) = %+v, want %+v", short, want)
	}

	long, err := parseFlags([]string{
		"--output", "out.md", "--images", "assets", "--toc", "--wrap", "80",
		"--quiet", "book.epub",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseFlags(long) = %v, want nil", err)
	}
	if !reflect.DeepEqual(long, want) {
		t.Errorf("parseFlags(long) = %+v, want %+v", long, want)
	}
}

func TestParseFlagsDefaults(t *testing.T) {
	got, err := parseFlags([]string{"book.epub"}, io.Discard)
	if err != nil {
		t.Fatalf("parseFlags() = %v, want nil", err)
	}
	want := model.Options{File: "book.epub"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseFlags() = %+v, want %+v", got, want)
	}
}

func TestParseFlagsHelp(t *testing.T) {
	_, err := parseFlags([]string{"-h"}, io.Discard)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("parseFlags(-h) = %v, want flag.ErrHelp", err)
	}
}

func TestParseFlagsUsageErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{"no file", nil, "epub2md: missing epub file argument"},
		{"unknown flag", []string{"--nope", "book.epub"}, "flag provided but not defined"},
		{"bad wrap value", []string{"-w", "wide", "book.epub"}, "invalid value \"wide\" for flag -w"},
		{"negative wrap", []string{"-w", "-1", "book.epub"}, "epub2md: wrap width must not be negative: -1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer

			opts, err := parseFlags(tt.args, &stderr)
			if !errors.Is(err, errUsage) {
				t.Fatalf("parseFlags(%q) error = %v, want errUsage", tt.args, err)
			}
			if opts != (model.Options{}) {
				t.Errorf("parseFlags(%q) options = %+v, want zero value", tt.args, opts)
			}
			if got := stderr.String(); !strings.Contains(got, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantStderr)
			}
		})
	}
}

func TestParseFlagsInterspersed(t *testing.T) {
	// README usage puts flags after the file name; flag.Parse stops at the
	// first positional, so parseFlags has to keep going around it.
	got, err := parseFlags([]string{"book.epub", "-o", "out.md", "-t"}, io.Discard)
	if err != nil {
		t.Fatalf("parseFlags() = %v, want nil", err)
	}
	want := model.Options{File: "book.epub", Output: "out.md", TOC: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseFlags() = %+v, want %+v", got, want)
	}

	var stderr bytes.Buffer
	if _, err := parseFlags([]string{"a.epub", "-t", "b.epub"}, &stderr); !errors.Is(err, errUsage) {
		t.Errorf("parseFlags(two files around a flag) error = %v, want errUsage", err)
	}
}

func TestHelpListsAliasesOnce(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(-h) = %d, want 0", code)
	}
	help := stderr.String()

	wants := []string{
		"  -i dir shorthand for -images\n",
		"  -images dir\n    \textract images into dir (default: drop them)\n",
		"  -q shorthand for -quiet\n",
		"  -quiet\n    \tsuppress progress output\n",
		"  -w n shorthand for -wrap\n",
		"  -wrap n\n    \thard-wrap paragraphs at n columns (0 = no wrapping)\n",
	}
	for _, want := range wants {
		if !strings.Contains(help, want) {
			t.Errorf("help misses %q; got:\n%s", want, help)
		}
	}
	if strings.Contains(help, "  -i dir\n    \t") || strings.Contains(help, "  -q\n    \t") {
		t.Errorf("shorthand still carries a description; got:\n%s", help)
	}
	if strings.Count(help, "extract images into dir") != 1 {
		t.Errorf("description repeated; got:\n%s", help)
	}
}
