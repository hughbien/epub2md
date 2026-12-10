package epub

import (
	"reflect"
	"testing"
)

func TestParseNCX(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
  <head>
    <meta name="dtb:uid" content="urn:uuid:fake"/>
  </head>
  <docTitle><text>A Fake Book</text></docTitle>
  <navMap>
    <navPoint id="np-1" playOrder="1">
      <navLabel><text>
        A Misspelled Ttile
      </text></navLabel>
      <content src="text/chapter-1.xhtml"/>
      <navPoint id="np-1-1" playOrder="2">
        <navLabel><text>A Nested Point</text></navLabel>
        <content src="text/chapter-1.xhtml#part-1"/>
      </navPoint>
    </navPoint>
    <navPoint id="np-2" playOrder="3">
      <navLabel><text/><text>The Real One</text></navLabel>
      <content src="text/chapter-2.xhtml"/>
    </navPoint>
    <navPoint id="np-3" playOrder="4">
      <navLabel/>
      <content src="text/chapter-3.xhtml"/>
    </navPoint>
  </navMap>
</ncx>
`)

	want := []tocItem{
		{Title: "A Misspelled Ttile", Src: "text/chapter-1.xhtml", Level: 0},
		{Title: "A Nested Point", Src: "text/chapter-1.xhtml#part-1", Level: 1},
		{Title: "The Real One", Src: "text/chapter-2.xhtml", Level: 0},
		{Title: "", Src: "text/chapter-3.xhtml", Level: 0},
	}

	got, err := parseNCX(data)
	if err != nil {
		t.Fatalf("parseNCX() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseNCX() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseNCXEmptyNavMap(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
  <navMap/>
</ncx>
`)

	got, err := parseNCX(data)
	if err != nil {
		t.Fatalf("parseNCX() = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("parseNCX() = %+v, want empty", got)
	}
}

func TestParseNCXMalformed(t *testing.T) {
	if _, err := parseNCX([]byte("<ncx><navMap>")); err == nil {
		t.Error("parseNCX() = nil error, want parse error")
	}
}
