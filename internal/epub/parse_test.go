package epub

import (
	"encoding/base64"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

const dotPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func readSample(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/" + name)
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return data
}

func TestParseSampleEpub2(t *testing.T) {
	book, err := Parse(readSample(t, "sample-epub2.epub"))
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}

	if book.Title != "A Fake Book" {
		t.Errorf("Title = %q, want %q", book.Title, "A Fake Book")
	}
	if book.Author != "Ima Writer" {
		t.Errorf("Author = %q, want %q", book.Author, "Ima Writer")
	}

	// Spine order, not alphabetical file order; the linear="no" item is out.
	wantPaths := []string{
		"OEBPS/text/chapter-2.xhtml",
		"OEBPS/text/chapter-1.xhtml",
		"OEBPS/text/chapter-3.xhtml",
	}
	wantTitles := []string{"Chapter Two", "Chapter One", "Chapter Three"}
	if len(book.Chapters) != len(wantPaths) {
		t.Fatalf("got %d chapters, want %d", len(book.Chapters), len(wantPaths))
	}
	for i, chapter := range book.Chapters {
		if chapter.Path != wantPaths[i] {
			t.Errorf("chapters[%d].Path = %q, want %q", i, chapter.Path, wantPaths[i])
		}
		if chapter.Title != wantTitles[i] {
			t.Errorf("chapters[%d].Title = %q, want %q", i, chapter.Title, wantTitles[i])
		}
		if !strings.Contains(string(chapter.Content), "<h1>") {
			t.Errorf("chapters[%d].Content = %q, want XHTML with a heading", i, chapter.Content)
		}
	}
	if !strings.Contains(string(book.Chapters[0].Content), "../images/dot.png") {
		t.Errorf("first chapter content misses the image reference: %q", book.Chapters[0].Content)
	}

	wantTOC := []model.TOCEntry{
		{Title: "Chapter Two", Href: "OEBPS/text/chapter-2.xhtml", Level: 0},
		{Title: "Chapter Two, Part 1", Href: "OEBPS/text/chapter-2.xhtml", Level: 1},
		{Title: "Chapter One", Href: "OEBPS/text/chapter-1.xhtml", Level: 0},
		{Title: "Chapter Three", Href: "OEBPS/text/chapter-3.xhtml", Level: 0},
	}
	if !reflect.DeepEqual(book.TOC, wantTOC) {
		t.Errorf("TOC =\n%+v\nwant\n%+v", book.TOC, wantTOC)
	}

	png, _ := base64.StdEncoding.DecodeString(dotPNG)
	if len(book.Images) != 1 {
		t.Fatalf("got %d images, want 1", len(book.Images))
	}
	if !reflect.DeepEqual(book.Images["OEBPS/images/dot.png"], png) {
		t.Errorf("Images does not hold the chapter image at OEBPS/images/dot.png")
	}
}

func TestParseSampleEpub3(t *testing.T) {
	book, err := Parse(readSample(t, "sample-epub3.epub"))
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}

	if book.Title != "Nav Book" {
		t.Errorf("Title = %q, want %q", book.Title, "Nav Book")
	}
	if book.Author != "Nora Nav" {
		t.Errorf("Author = %q, want %q", book.Author, "Nora Nav")
	}

	// The nav table of contents wins over the NCX one present in this book.
	wantPaths := []string{"chapter-1.xhtml", "chapter-2.xhtml"}
	wantTitles := []string{"First via nav", "Second via nav"}
	if len(book.Chapters) != len(wantPaths) {
		t.Fatalf("got %d chapters, want %d", len(book.Chapters), len(wantPaths))
	}
	for i, chapter := range book.Chapters {
		if chapter.Path != wantPaths[i] {
			t.Errorf("chapters[%d].Path = %q, want %q", i, chapter.Path, wantPaths[i])
		}
		if chapter.Title != wantTitles[i] {
			t.Errorf("chapters[%d].Title = %q, want %q", i, chapter.Title, wantTitles[i])
		}
	}

	wantTOC := []model.TOCEntry{
		{Title: "First via nav", Href: "chapter-1.xhtml", Level: 0},
		{Title: "Second via nav", Href: "chapter-2.xhtml", Level: 1},
	}
	if !reflect.DeepEqual(book.TOC, wantTOC) {
		t.Errorf("TOC =\n%+v\nwant\n%+v", book.TOC, wantTOC)
	}

	if len(book.Images) != 0 {
		t.Errorf("got %d images, want 0", len(book.Images))
	}
}

func TestParseInvalid(t *testing.T) {
	validOPF := `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/">Titles</dc:title></metadata>
  <manifest>
    <item id="c1" href="chapter-1.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>
`
	validContainer := `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
`
	tests := []struct {
		name string
		data []byte
	}{
		{"not a zip", []byte("this is not a zip file")},
		{"zip without container", buildZip(t, map[string][]byte{"unrelated.txt": []byte("text")})},
		{"container without rootfile", buildZip(t, map[string][]byte{
			"META-INF/container.xml": []byte(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles/></container>`),
			"content.opf":            []byte(validOPF),
		})},
		{"malformed container", buildZip(t, map[string][]byte{
			"META-INF/container.xml": []byte("<container><unclosed"),
		})},
		{"container points at missing package document", buildZip(t, map[string][]byte{
			"META-INF/container.xml": []byte(validContainer),
		})},
		{"malformed package document", buildZip(t, map[string][]byte{
			"META-INF/container.xml": []byte(validContainer),
			"content.opf":            []byte("<package><unclosed"),
		})},
		{"spine references missing document", buildZip(t, map[string][]byte{
			"META-INF/container.xml": []byte(validContainer),
			"content.opf":            []byte(validOPF),
		})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.data)
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("Parse() error = %v, want it to wrap ErrInvalid", err)
			}
		})
	}
}

func TestParseSkipsUnspineableItems(t *testing.T) {
	data := buildZip(t, map[string][]byte{
		"META-INF/container.xml": []byte(`<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
`),
		"content.opf": []byte(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/">Skip</dc:title></metadata>
  <manifest>
    <item id="c1" href="chapter-1.xhtml" media-type="application/xhtml+xml"/>
    <item id="pic" href="img/pic.png" media-type="image/png"/>
  </manifest>
  <spine>
    <itemref idref="ghost"/>
    <itemref idref="pic"/>
    <itemref idref="c1"/>
    <itemref idref="c1"/>
  </spine>
</package>
`),
		"chapter-1.xhtml": []byte(`<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><body><h1>One</h1></body></html>
`),
		"img/pic.png": []byte("pretend png bytes"),
	})

	book, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}
	if len(book.Chapters) != 1 {
		t.Fatalf("got %d chapters, want 1: %+v", len(book.Chapters), book.Chapters)
	}
	if book.Chapters[0].Path != "chapter-1.xhtml" {
		t.Errorf("chapters[0].Path = %q, want %q", book.Chapters[0].Path, "chapter-1.xhtml")
	}
	if len(book.Images) != 1 {
		t.Fatalf("got %d images, want 1", len(book.Images))
	}
}
