package epub

import (
	"reflect"
	"testing"
)

func TestParseNavTypeTOC(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
  <head><title>Contents</title></head>
  <body>
    <nav epub:type="landmarks" hidden="hidden">
      <ol><li><a href="covers.xhtml">Cover</a></li></ol>
    </nav>
    <nav epub:type="toc" id="toc">
      <h2>Contents</h2>
      <ol>
        <li><a href="chapter-1.xhtml">First via <span>nav</span>
        </a></li>
        <li><span>Group Heading</span>
          <ol>
            <li><a href="chapter-2.xhtml#top">Second</a></li>
          </ol>
        </li>
        <li><a href="chapter-1.xhtml#again">Another point, was kept</a></li>
      </ol>
    </nav>
  </body>
</html>
`)

	want := []tocItem{
		{Title: "First via nav", Src: "chapter-1.xhtml", Level: 0},
		{Title: "Second", Src: "chapter-2.xhtml#top", Level: 1},
		{Title: "Another point, was kept", Src: "chapter-1.xhtml#again", Level: 0},
	}

	got, err := parseNav(data)
	if err != nil {
		t.Fatalf("parseNav() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseNav() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseNavFallbackToFirstNav(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml">
  <body>
    <nav id="toc">
      <ol>
        <li><a href="chapter-1.xhtml">First</a></li>
        <li><a href="chapter-2.xhtml">Second</a></li>
      </ol>
    </nav>
  </body>
</html>
`)

	want := []tocItem{
		{Title: "First", Src: "chapter-1.xhtml", Level: 0},
		{Title: "Second", Src: "chapter-2.xhtml", Level: 0},
	}

	got, err := parseNav(data)
	if err != nil {
		t.Fatalf("parseNav() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseNav() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseNavEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []tocItem
	}{
		{"no nav", `<html><body><p>Nothing here</p></body></html>`, nil},
		{"empty nav", `<html><body><nav epub:type="toc"></nav></body></html>`, nil},
		{"self closing elements", `
			<html xmlns="http://www.w3.org/1999/xhtml">
			  <body>
			    <nav epub:type="toc">
			      <ol>
			        <li><a href="c1.xhtml">One<br/></a></li>
			        <li><img/></li>
			      </ol>
			    </nav>
			  </body>
			</html>`, []tocItem{{Title: "One", Src: "c1.xhtml", Level: 0}}},
		{"list nested without parent item", `
			<nav epub:type="toc">
			  <ol>
			    <li><a href="c1.xhtml">One</a><ol><li><a href="c2.xhtml">Two</a></li></ol></li>
			  </ol>
			</nav>`, []tocItem{
			{Title: "One", Src: "c1.xhtml", Level: 0},
			{Title: "Two", Src: "c2.xhtml", Level: 1},
		}},
		{"comments and directives", `
			<nav epub:type="toc">
			  <!-- a comment -->
			  <ol><li><a href="c1.xhtml">One</a></li></ol>
			</nav>`, []tocItem{{Title: "One", Src: "c1.xhtml", Level: 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNav([]byte(tt.data))
			if err != nil {
				t.Fatalf("parseNav() = %v, want nil", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseNav() =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestParseNavMalformed(t *testing.T) {
	if _, err := parseNav([]byte("<nav epub:type=\"toc\"><ol><li><a href=\"x\">")); err == nil {
		t.Error("parseNav() = nil error, want parse error")
	}
}

func TestParseNavTruncatedDocuments(t *testing.T) {
	// A document ending with an open element is malformed XML: the decoder
	// reports "unexpected EOF", and the toc must be dropped rather than
	// half-parsed.
	tests := []struct {
		name string
		data string
	}{
		{"truncated after nav start", `<nav epub:type="toc"><h2>Contents`},
		{"truncated inside list", `<nav epub:type="toc"><ol><li><a href="c1.xhtml">One`},
		{"truncated inside item", `<nav epub:type="toc"><ol><li><a href="c1.xhtml">One</a><span>Group`},
		{"truncated nested list", `<nav epub:type="toc"><ol><li><a href="c1.xhtml">One</a><ol><li><a href="c2.xhtml">Two</a></li>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNav([]byte(tt.data))
			if err == nil {
				t.Fatalf("parseNav() = %+v, want a parse error", got)
			}
		})
	}
}

func TestParseNavErrorAfterFallback(t *testing.T) {
	if _, err := parseNav([]byte(`<nav id="lng">no anchor</nav><nav id="toc"><ol><li><a href=>`)); err == nil {
		t.Error("parseNav() = nil error, want parse error")
	}
}
