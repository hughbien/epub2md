package model

import (
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr string
	}{
		{"defaults", Options{File: "book.epub"}, ""},
		{"all options set", Options{
			File:   "book.epub",
			Output: "book.md",
			Images: "book-assets",
			TOC:    true,
			Wrap:   80,
			Quiet:  true,
		}, ""},
		{"zero values", Options{}, "missing epub file argument"},
		{"missing file", Options{Wrap: 80}, "missing epub file argument"},
		{"negative wrap", Options{File: "book.epub", Wrap: -1}, "wrap width must not be negative: -1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Errorf("Validate() = nil, want %q", tt.wantErr)
				return
			}
			if err.Error() != tt.wantErr {
				t.Errorf("Validate() = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}
