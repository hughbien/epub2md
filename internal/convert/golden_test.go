package convert

import (
	"flag"
	"os"
	"testing"

	"github.com/hbien/epub2md/internal/epub"
	"github.com/hbien/epub2md/internal/model"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden Markdown files")

// TestGoldenSampleEpub2 is the integration test: a real epub from testdata
// rendered end to end, compared byte for byte against golden Markdown.
func TestGoldenSampleEpub2(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample-epub2.epub")
	if err != nil {
		t.Fatalf("reading sample epub: %v", err)
	}
	book, err := epub.Parse(data)
	if err != nil {
		t.Fatalf("epub.Parse() = %v, want nil", err)
	}

	tests := []struct {
		name   string
		opts   model.Options
		golden string
	}{
		{
			name:   "defaults",
			opts:   model.Options{},
			golden: "../../testdata/golden-sample-epub2.md",
		},
		{
			name:   "toc wrap images",
			opts:   model.Options{TOC: true, Wrap: 60, Images: "book-assets"},
			golden: "../../testdata/golden-sample-epub2-formatted.md",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(book, tt.opts)
			if *updateGolden {
				if err := os.WriteFile(tt.golden, []byte(got), 0o644); err != nil {
					t.Fatalf("writing golden: %v", err)
				}
				return
			}
			want, err := os.ReadFile(tt.golden)
			if err != nil {
				t.Fatalf("reading golden (run go test -update): %v", err)
			}
			if got != string(want) {
				t.Errorf("Render() =\n%q\nwant\n%q", got, want)
			}
		})
	}
}
