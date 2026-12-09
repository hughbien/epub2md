// Package model holds the values shared by the CLI shell and the pure conversion packages.
package model

import (
	"errors"
	"fmt"
)

// Options is the parsed command line: one field per flag plus the input file.
// Zero values are the documented defaults.
type Options struct {
	File   string
	Output string
	Images string
	TOC    bool
	Wrap   int
	Quiet  bool
}

// Validate reports whether the options describe a runnable conversion.
func (o Options) Validate() error {
	if o.File == "" {
		return errors.New("missing epub file argument")
	}
	if o.Wrap < 0 {
		return fmt.Errorf("wrap width must not be negative: %d", o.Wrap)
	}
	return nil
}
