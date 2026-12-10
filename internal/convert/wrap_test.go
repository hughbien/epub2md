package convert

import "testing"

func TestWrap(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		columns int
		want    string
	}{
		{"empty", "", 10, ""},
		{"fits", "short", 10, "short"},
		{"exact", "aa bb", 5, "aa bb"},
		{"disabled", "anything at all", 0, "anything at all"},
		{"negative width", "anything at all", -3, "anything at all"},
		{"greedy", "alpha beta gamma delta", 10, "alpha beta\ngamma\ndelta"},
		{"long word", "extraordinary word", 5, "extraordinary\nword"},
		{"existing lines", "word\nnext words", 5, "word\nnext\nwords"},
		{"single wide word", "supercalifragilistic", 5, "supercalifragilistic"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Wrap(tt.text, tt.columns); got != tt.want {
				t.Errorf("Wrap(%q, %d) = %q, want %q", tt.text, tt.columns, got, tt.want)
			}
		})
	}
}
