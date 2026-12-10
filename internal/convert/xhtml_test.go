package convert

import (
	"reflect"
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

func TestParseParagraphs(t *testing.T) {
	doc := `<html xmlns="http://www.w3.org/1999/xhtml">
	  <head><title>t</title></head>
	  <body>
	    <p>First <em>one</em> paragraph.</p>
	    <p>Second with <a href="http://example.com/x">a link</a> and <strong>bold</strong>.</p>
	    <p class="note" style="color: red">A styled paragraph.</p>
	  </body>
	</html>`

	want := []model.Node{
		{Kind: model.Paragraph, Children: []model.Node{
			{Kind: model.Text, Text: "First "},
			{Kind: model.Emphasis, Children: []model.Node{{Kind: model.Text, Text: "one"}}},
			{Kind: model.Text, Text: " paragraph."},
		}},
		{Kind: model.Paragraph, Children: []model.Node{
			{Kind: model.Text, Text: "Second with "},
			{Kind: model.Link, Href: "http://example.com/x", Children: []model.Node{{Kind: model.Text, Text: "a link"}}},
			{Kind: model.Text, Text: " and "},
			{Kind: model.Strong, Children: []model.Node{{Kind: model.Text, Text: "bold"}}},
			{Kind: model.Text, Text: "."},
		}},
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "A styled paragraph."}}},
	}

	assertTree(t, doc, want)
}

func TestParseHeadings(t *testing.T) {
	doc := `<body><h1>One</h1><h3>Three</h3><h6>Six</h6></body>`

	want := []model.Node{
		{Kind: model.Heading, Level: 1, Children: []model.Node{{Kind: model.Text, Text: "One"}}},
		{Kind: model.Heading, Level: 3, Children: []model.Node{{Kind: model.Text, Text: "Three"}}},
		{Kind: model.Heading, Level: 6, Children: []model.Node{{Kind: model.Text, Text: "Six"}}},
	}

	assertTree(t, doc, want)
}

func TestParseImplicitParagraph(t *testing.T) {
	doc := `<body>loose
	  <em>text</em></body>`

	want := []model.Node{
		{Kind: model.Paragraph, Children: []model.Node{
			{Kind: model.Text, Text: "loose "},
			{Kind: model.Emphasis, Children: []model.Node{{Kind: model.Text, Text: "text"}}},
		}},
	}

	assertTree(t, doc, want)
}

func TestParseLists(t *testing.T) {
	doc := `<ul>
	  <li>alpha</li>
	  <li>beta
	    <ol><li>one</li><li>two</li></ol>
	  </li>
	  <li><p>gamma</p></li>
	</ul>`

	want := []model.Node{
		{Kind: model.List, Children: []model.Node{
			{Kind: model.ListItem, Children: []model.Node{{Kind: model.Text, Text: "alpha"}}},
			{Kind: model.ListItem, Children: []model.Node{
				{Kind: model.Text, Text: "beta "},
				{Kind: model.OrderedList, Children: []model.Node{
					{Kind: model.ListItem, Children: []model.Node{{Kind: model.Text, Text: "one"}}},
					{Kind: model.ListItem, Children: []model.Node{{Kind: model.Text, Text: "two"}}},
				}},
			}},
			{Kind: model.ListItem, Children: []model.Node{{Kind: model.Text, Text: "gamma"}}},
		}},
	}

	assertTree(t, doc, want)
}

func TestParseBlockquote(t *testing.T) {
	doc := `<blockquote>
	  <p>inner one</p>
	  <p>inner two</p>
	</blockquote>`

	want := []model.Node{
		{Kind: model.Blockquote, Children: []model.Node{
			{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "inner one"}}},
			{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "inner two"}}},
		}},
	}

	assertTree(t, doc, want)
}

func TestParsePre(t *testing.T) {
	doc := `<pre><code>def f(x):
    return x</code></pre>`

	want := []model.Node{
		{Kind: model.CodeBlock, Text: "def f(x):\n    return x"},
	}

	assertTree(t, doc, want)
}

func TestParsePreDropsOneLeadingNewline(t *testing.T) {
	doc := `<pre>
	indented
</pre>`

	want := []model.Node{
		{Kind: model.CodeBlock, Text: "\tindented\n"},
	}

	assertTree(t, doc, want)
}

func TestParseExternalAndInternalLinks(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want []model.Node
	}{
		{
			name: "internal anchor drops, text stays",
			doc:  `<p>see <a href="chapter-2.xhtml#top">this</a> text</p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{
				{Kind: model.Text, Text: "see "},
				{Kind: model.Text, Text: "this"},
				{Kind: model.Text, Text: " text"},
			}}},
		},
		{
			name: "fragment-only anchor drops",
			doc:  `<p><a href="#note">note</a></p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "note"}}}},
		},
		{
			name: "empty href drops",
			doc:  `<p><a href="">bare</a></p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "bare"}}}},
		},
		{
			name: "mailto stays",
			doc:  `<p><a href="mailto:a@b.example">write</a></p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{
				{Kind: model.Link, Href: "mailto:a@b.example", Children: []model.Node{{Kind: model.Text, Text: "write"}}},
			}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTree(t, tt.doc, tt.want)
		})
	}
}

func TestParseImages(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want []model.Node
	}{
		{
			name: "kept with alt and source",
			doc:  `<p>Before <img src="../img/p.png" alt="pic"/> after</p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{
				{Kind: model.Text, Text: "Before "},
				{Kind: model.Image, Text: "pic", Href: "../img/p.png"},
				{Kind: model.Text, Text: " after"},
			}}},
		},
		{
			name: "data uri dropped",
			doc:  `<p>a <img src="data:image/png;base64,AAAA"/> b</p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{
				{Kind: model.Text, Text: "a "},
				{Kind: model.Text, Text: " b"},
			}}},
		},
		{
			name: "no source dropped",
			doc:  `<p>a <img alt="broken"/> b</p>`,
			want: []model.Node{{Kind: model.Paragraph, Children: []model.Node{
				{Kind: model.Text, Text: "a "},
				{Kind: model.Text, Text: " b"},
			}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTree(t, tt.doc, tt.want)
		})
	}
}

func TestParseStripsNoise(t *testing.T) {
	doc := `<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml">
  <head><title>ignored</title><style>p { color: red }</style><link rel="stylesheet" href="x.css"/></head>
  <body>
    <script>var x = 1;</script>
    <p>kept</p>
    <!-- a comment -->
    <hr/>
    <p>again</p>
  </body>
</html>`

	want := []model.Node{
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "kept"}}},
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "again"}}},
	}

	assertTree(t, doc, want)
}

func TestParseBreakBecomesSpace(t *testing.T) {
	want := []model.Node{{Kind: model.Paragraph, Children: []model.Node{
		{Kind: model.Text, Text: "a"},
		{Kind: model.Text, Text: " "},
		{Kind: model.Text, Text: "b"},
	}}}
	assertTree(t, `<p>a<br/>b</p>`, want)
}

func TestParseInlineCode(t *testing.T) {
	want := []model.Node{{Kind: model.Paragraph, Children: []model.Node{
		{Kind: model.Text, Text: "run "},
		{Kind: model.CodeInline, Text: "go test"},
		{Kind: model.Text, Text: " now"},
	}}}
	assertTree(t, `<p>run <code>go
	  test</code> now</p>`, want)
}

func TestParseFlattensUnknownContainers(t *testing.T) {
	doc := `<div><section><p>a</p><p>b</p></section></div>`
	want := []model.Node{
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "a"}}},
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "b"}}},
	}
	assertTree(t, doc, want)
}

func TestParseTableRowsAsParagraphs(t *testing.T) {
	doc := `<table><tr><th>H1</th><th>H2</th></tr><tr><td>a</td><td>b</td></tr></table>`
	want := []model.Node{
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "H1 H2"}}},
		{Kind: model.Paragraph, Children: []model.Node{{Kind: model.Text, Text: "a b"}}},
	}
	assertTree(t, doc, want)
}

func TestParseMalformed(t *testing.T) {
	if _, err := Parse([]byte("<p>unclosed <em>nope")); err == nil {
		t.Error("Parse() = nil error, want parse error")
	}
}

func assertTree(t *testing.T, doc string, want []model.Node) {
	t.Helper()
	got, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() =\n%+v\nwant\n%+v", got, want)
	}
}
