package epub

import (
	"archive/zip"
	"bytes"
	"reflect"
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

func TestParseOPF(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/" version="3.0" unique-identifier="uid">
  <metadata>
    <dc:title>Dracula</dc:title>
    <dc:creator>Bram Stoker</dc:creator>
    <meta property="dcterms:modified">2020-01-01T00:00:00Z</meta>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="text/chapter-1.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="text/chapter-2.xhtml" media-type="text/html; charset=utf-8"/>
    <item id="cover" href="cover.jpg" media-type="image/jpeg"/>
  </manifest>
  <spine toc="nav">
    <itemref idref="c1"/>
    <itemref idref="c2" linear="no"/>
  </spine>
</package>
`)

	want := opfPackage{
		Metadata: opfMetadata{Titles: []string{"Dracula"}, Creators: []string{"Bram Stoker"}},
		Manifest: opfManifest{Items: []opfItem{
			{ID: "nav", Href: "nav.xhtml", MediaType: "application/xhtml+xml", Properties: "nav"},
			{ID: "c1", Href: "text/chapter-1.xhtml", MediaType: "application/xhtml+xml"},
			{ID: "c2", Href: "text/chapter-2.xhtml", MediaType: "text/html; charset=utf-8"},
			{ID: "cover", Href: "cover.jpg", MediaType: "image/jpeg"},
		}},
		Spine: opfSpine{ItemRefs: []opfItemRef{
			{IDRef: "c1"},
			{IDRef: "c2", Linear: "no"},
		}},
	}

	got, err := parseOPF(data)
	if err != nil {
		t.Fatalf("parseOPF() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseOPF() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseOPFEmpty(t *testing.T) {
	got, err := parseOPF([]byte(`<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf"/>`))
	if err != nil {
		t.Fatalf("parseOPF() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, opfPackage{}) {
		t.Errorf("parseOPF() = %+v, want zero value", got)
	}
}

func TestMediaTypes(t *testing.T) {
	tests := []struct {
		value   string
		base    string
		chapter bool
	}{
		{"application/xhtml+xml", "application/xhtml+xml", true},
		{"text/html", "text/html", true},
		{"text/html; charset=utf-8", "text/html", true},
		{"  APPLICATION/XHTML+XML  ", "application/xhtml+xml", true},
		{"application/x-dtbncx+xml", "application/x-dtbncx+xml", false},
		{"image/png", "image/png", false},
		{"", "", false},
	}
	for _, tt := range tests {
		if got := mediaType(tt.value); got != tt.base {
			t.Errorf("mediaType(%q) = %q, want %q", tt.value, got, tt.base)
		}
		if got := isChapterMedia(mediaType(tt.value)); got != tt.chapter {
			t.Errorf("isChapterMedia(%q) = %t, want %t", tt.value, got, tt.chapter)
		}
	}
}

func TestIsNavProperty(t *testing.T) {
	tests := []struct {
		properties string
		want       bool
	}{
		{"nav", true},
		{"nav toc", true},
		{"toc nav", true},
		{"schema:none", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isNavProperty(tt.properties); got != tt.want {
			t.Errorf("isNavProperty(%q) = %t, want %t", tt.properties, got, tt.want)
		}
	}
}

func TestParseContainer(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"namespaced", `
			<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
			  <rootfiles>
			    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
			    <rootfile full-path="other.opf"/>
			  </rootfiles>
			</container>`, "OEBPS/content.opf"},
		{"no namespace", `<container><rootfiles><rootfile full-path="op.opf"/></rootfiles></container>`, "op.opf"},
		{"no rootfile", `<container><rootfiles/></container>`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseContainer([]byte(tt.data))
			if err != nil {
				t.Fatalf("parseContainer() = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("parseContainer() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseContainerMalformed(t *testing.T) {
	for _, data := range []string{"<container><unclosed", ""} {
		if _, err := parseContainer([]byte(data)); err == nil {
			t.Errorf("parseContainer(%q) = nil error, want parse error", data)
		}
	}
}

func TestResolveHref(t *testing.T) {
	tests := []struct {
		baseDir string
		href    string
		want    string
	}{
		{"OEBPS", "text/chapter-1.xhtml", "OEBPS/text/chapter-1.xhtml"},
		{"OEBPS/text", "../images/dot.png", "OEBPS/images/dot.png"},
		{"", "chapter-1.xhtml", "chapter-1.xhtml"},
		{"", "/absolute.xhtml", "absolute.xhtml"},
		{"OEBPS", "chapter-1.xhtml#part-2", "OEBPS/chapter-1.xhtml"},
		{"OEBPS", " chapter-1.xhtml ", "OEBPS/chapter-1.xhtml"},
		{"OEBPS", "", ""},
		{".", "chapter-1.xhtml", "chapter-1.xhtml"},
		{"OEBPS", "./text/../x.xhtml", "OEBPS/x.xhtml"},
	}
	for _, tt := range tests {
		if got := resolveHref(tt.baseDir, tt.href); got != tt.want {
			t.Errorf("resolveHref(%q, %q) = %q, want %q", tt.baseDir, tt.href, got, tt.want)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty([]string{"  ", "title", "other"}); got != "title" {
		t.Errorf("firstNonEmpty() = %q, want %q", got, "title")
	}
	if got := firstNonEmpty(nil); got != "" {
		t.Errorf("firstNonEmpty(nil) = %q, want empty", got)
	}
}

func TestChapterTitles(t *testing.T) {
	toc := []model.TOCEntry{
		{Title: "First", Href: "a.xhtml", Level: 0},
		{Title: "First, again", Href: "a.xhtml", Level: 1},
		{Title: "", Href: "b.xhtml"},
		{Title: "Second", Href: "b.xhtml", Level: 1},
	}
	got := chapterTitles(toc)
	if got["a.xhtml"] != "First" {
		t.Errorf("chapterTitles()[a.xhtml] = %q, want %q", got["a.xhtml"], "First")
	}
	if got["b.xhtml"] != "Second" {
		t.Errorf("chapterTitles()[b.xhtml] = %q, want %q", got["b.xhtml"], "Second")
	}
	if _, ok := got["c.xhtml"]; ok {
		t.Error("chapterTitles() has an entry for c.xhtml, want none")
	}
}

func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip.Create(%s) failed: %v", name, err)
		}
		if _, err := w.Write(files[name]); err != nil {
			t.Fatalf("zip write %s failed: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip.Close() failed: %v", err)
	}
	return buf.Bytes()
}
