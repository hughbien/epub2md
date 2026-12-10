package model

// Book is the parsed epub: spine-ordered chapters, the table of contents and
// the images the manifest lists. The renderer consumes Chapters and TOC; the
// shell consumes Images when it extracts them to a directory.
type Book struct {
	Title    string
	Author   string
	Chapters []Chapter
	TOC      []TOCEntry
	Images   map[string][]byte
}

// Chapter is one spine document in reading order, still raw XHTML. Title is
// its table-of-contents label, empty when the book has no entry for it. Path
// is the document's position inside the zip, the base directory a renderer
// needs to resolve relative image references.
type Chapter struct {
	Title   string
	Path    string
	Content []byte
}

// TOCEntry is one line of the book's table of contents. Level is the nesting
// depth (0 = top) and Href is the chapter document the entry points at, with
// any fragment already dropped.
type TOCEntry struct {
	Title string
	Href  string
	Level int
}
