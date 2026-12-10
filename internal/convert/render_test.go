package convert

import (
	"testing"

	"github.com/hbien/epub2md/internal/model"
)

func TestRenderBasic(t *testing.T) {
	book := model.Book{
		Title:  "Book Title",
		Author: "Author Name",
		Chapters: []model.Chapter{
			{Title: "Chapter 1", Path: "c1.xhtml", Content: []byte(`<p>Body one.</p>`)},
			{Title: "", Path: "c2.xhtml", Content: []byte(`<p>Body two.</p>`)},
		},
	}
	want := "# Book Title\nAuthor Name\n\n## Chapter 1\n\nBody one.\n\nBody two.\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderHeadingDemotion(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Title:   "Ch",
			Path:    "c1.xhtml",
			Content: []byte(`<h1>One</h1><h2>Two</h2><h5>Five</h5><h6>Six</h6>`),
		}},
	}
	want := "## Ch\n\n### One\n\n#### Two\n\n###### Five\n\n###### Six\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderBlocks(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Path: "c1.xhtml",
			Content: []byte(`<blockquote><p>quoted</p></blockquote>
				<ul><li>a</li><li>b<ol><li>b1</li></ol></li></ul>
				<pre><code>x := 1</code></pre>`),
		}},
	}
	want := "> quoted\n\n* a\n* b\n  1. b1\n\n```\nx := 1\n```\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderWrap(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Path:    "c1.xhtml",
			Content: []byte(`<p>alpha beta gamma delta</p>`),
		}},
	}
	want := "alpha beta\ngamma\ndelta\n"
	if got := Render(book, model.Options{Wrap: 10}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderImages(t *testing.T) {
	newBook := func() model.Book {
		return model.Book{
			Chapters: []model.Chapter{{
				Path:    "OEBPS/text/c1.xhtml",
				Content: []byte(`<p>Before <img src="../img/p.png" alt="pic"/> after</p>`),
			}},
			Images: map[string][]byte{"OEBPS/img/p.png": []byte("png")},
		}
	}

	tests := []struct {
		name string
		book model.Book
		opts model.Options
		want string
	}{
		{
			name: "emitted when images are extracted",
			book: newBook(),
			opts: model.Options{Images: "book-assets"},
			want: "Before ![pic](OEBPS/img/p.png) after\n",
		},
		{
			name: "dropped without images flag",
			book: newBook(),
			opts: model.Options{},
			want: "Before after\n",
		},
		{
			name: "dropped when missing from manifest",
			book: model.Book{
				Chapters: []model.Chapter{{
					Path:    "OEBPS/text/c1.xhtml",
					Content: []byte(`<p>Before <img src="../img/gone.png" alt="pic"/> after</p>`),
				}},
				Images: map[string][]byte{},
			},
			opts: model.Options{Images: "book-assets"},
			want: "Before after\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Render(tt.book, tt.opts); got != tt.want {
				t.Errorf("Render() =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}

func TestRenderTOC(t *testing.T) {
	book := model.Book{
		TOC: []model.TOCEntry{
			{Title: "Top", Level: 0},
			{Title: "Nested", Level: 1},
			{Title: "", Level: 1},
		},
	}
	want := "## Contents\n* Top\n  * Nested\n"
	if got := Render(book, model.Options{TOC: true}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}

	if got := Render(book, model.Options{}); got != "" {
		t.Errorf("Render() without --toc =\n%q\nwant empty", got)
	}
}

func TestRenderMalformedChapterBodyDropsBody(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Title:   "Broken",
			Path:    "c1.xhtml",
			Content: []byte(`<p>never closed`),
		}},
	}
	if got, want := Render(book, model.Options{}), "## Broken\n"; got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderEmptyBook(t *testing.T) {
	if got := Render(model.Book{}, model.Options{}); got != "" {
		t.Errorf("Render() = %q, want empty", got)
	}
}

func TestRenderLongCodeFence(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Path:    "c1.xhtml",
			Content: []byte("<pre><code>a\n```\nb</code></pre>"),
		}},
	}
	want := "````\na\n```\nb\n````\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderExternalLink(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Path:    "c1.xhtml",
			Content: []byte(`<p>see <a href="https://example.com/x">this</a></p>`),
		}},
	}
	want := "see [this](https://example.com/x)\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}

func TestRenderInlineMarks(t *testing.T) {
	book := model.Book{
		Chapters: []model.Chapter{{
			Path:    "c1.xhtml",
			Content: []byte(`<p>a <em>b</em> <strong>c</strong> <code>d</code></p>`),
		}},
	}
	want := "a *b* **c** `d`\n"
	if got := Render(book, model.Options{}); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
}
