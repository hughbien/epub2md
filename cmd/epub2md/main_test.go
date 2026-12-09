package main

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

func TestRunExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"one positional argument", []string{"book.epub"}, 0, ""},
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
			var stderr bytes.Buffer
			code := run(tt.args, &stderr)
			if code != tt.wantCode {
				t.Fatalf("run(%q) = %d, want %d", tt.args, code, tt.wantCode)
			}
			got := stderr.String()
			if tt.wantStderr == "" {
				if got != "" {
					t.Errorf("stderr = %q, want empty", got)
				}
				return
			}
			if !strings.Contains(got, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantStderr)
			}
		})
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
