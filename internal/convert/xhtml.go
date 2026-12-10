// Package convert turns EPUB documents into Markdown in two stages: the
// XHTML stage parses a chapter document into a model.Node tree with layout
// noise stripped away (styles, scripts, internal anchors), and the render
// stage prints that tree as Markdown. Both stages are pure: bytes and values
// in, values and strings out.
package convert

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/hbien/epub2md/internal/model"
)

// Parse parses one chapter document's XHTML into its block node tree. The
// walker has no DOM: it reads the token stream, so malformed documents
// surface as errors and the renderer decides what to do with them.
func Parse(content []byte) ([]model.Node, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	w := walker{decoder: decoder}
	return w.parseFlow("")
}

type walker struct {
	decoder *xml.Decoder
}

// parseFlow reads block-level content until the closing tag stop ("empty:
// end of document") and returns the blocks it holds. Elements the walker
// does not know keep their text: they are read as invisible containers, so
// real-world chapter markup keeps its paragraphs either way.
func (w walker) parseFlow(stop string) ([]model.Node, error) {
	var (
		blocks  []model.Node
		pending []model.Node
	)
	flush := func() {
		pending = trimInlineEdges(pending)
		if len(pending) > 0 {
			blocks = append(blocks, model.Node{Kind: model.Paragraph, Children: pending})
		}
		pending = nil
	}

	for {
		token, err := w.decoder.Token()
		if err != nil {
			if stop == "" && errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			name := element.Name.Local
			switch {
			case !isContentName(name):
				if err := skipElement(w.decoder); err != nil {
					return nil, err
				}
			case name == "hr":
				flush()
			case name == "p":
				kids, err := w.parseInline(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, model.Node{Kind: model.Paragraph, Children: kids})
			case isHeading(name):
				level, _ := headingLevel(name)
				kids, err := w.parseInline(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, model.Node{Kind: model.Heading, Level: level, Children: kids})
			case name == "ul" || name == "ol":
				list, err := w.parseList(name == "ol")
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, list)
			case name == "blockquote":
				inner, err := w.parseFlow(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, model.Node{Kind: model.Blockquote, Children: inner})
			case name == "pre":
				block, err := w.parsePre(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, block)
			case name == "table":
				rows, err := w.parseTable(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, rows...)
			case isInlineName(name):
				pieces, err := w.parseInlineElement(element)
				if err != nil {
					return nil, err
				}
				pending = append(pending, pieces...)
			default:
				inner, err := w.parseFlow(name)
				if err != nil {
					return nil, err
				}
				flush()
				blocks = append(blocks, inner...)
			}
		case xml.EndElement:
			if stop != "" && element.Name.Local == stop {
				flush()
				return blocks, nil
			}
		case xml.CharData:
			pending = append(pending, textNode(string(element)))
		}
	}
	flush()
	return blocks, nil
}

// parseInline reads inline content until the closing tag stop and returns
// the trimmed pieces: text runs, wrappers, links and images in document
// order.
func (w walker) parseInline(stop string) ([]model.Node, error) {
	var pieces []model.Node
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			name := element.Name.Local
			switch {
			case isInlineName(name):
				inner, err := w.parseInlineElement(element)
				if err != nil {
					return nil, err
				}
				pieces = append(pieces, inner...)
			default:
				if err := skipElement(w.decoder); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				return trimInlineEdges(pieces), nil
			}
		case xml.CharData:
			pieces = append(pieces, textNode(string(element)))
		}
	}
}

// parseInlineElement consumes one inline element and returns the pieces it
// stands for: a wrapper node when the markup carries meaning, its children
// bare when it only adds style, nothing at all for special cases like
// internal links.
func (w walker) parseInlineElement(start xml.StartElement) ([]model.Node, error) {
	switch name := start.Name.Local; name {
	case "br":
		return []model.Node{textNode(" ")}, nil

	case "img":
		src := strings.TrimSpace(attribute(start, "src"))
		if src == "" || strings.HasPrefix(src, "data:") {
			return nil, nil
		}
		return []model.Node{{
			Kind: model.Image,
			Text: collapseWhitespace(attribute(start, "alt")),
			Href: src,
		}}, nil

	case "a":
		kids, err := w.parseInline(name)
		if err != nil {
			return nil, err
		}
		href := strings.TrimSpace(attribute(start, "href"))
		if isExternalLink(href) {
			return []model.Node{{Kind: model.Link, Href: href, Children: kids}}, nil
		}
		return kids, nil

	case "em", "i":
		return w.parseInlineWrapper(name, model.Emphasis)
	case "strong", "b":
		return w.parseInlineWrapper(name, model.Strong)
	case "code", "kbd", "samp", "tt":
		kids, err := w.parseInline(name)
		if err != nil {
			return nil, err
		}
		return []model.Node{{Kind: model.CodeInline, Text: inlinePlainText(kids)}}, nil

	default:
		// span, q, mark, small and friends carry text through unchanged.
		return w.parseInline(name)
	}
}

func (w walker) parseInlineWrapper(stop string, kind model.NodeKind) ([]model.Node, error) {
	kids, err := w.parseInline(stop)
	if err != nil {
		return nil, err
	}
	return []model.Node{{Kind: kind, Children: kids}}, nil
}

// parseList reads an ordered or bullet list and returns its node; item-level
// markup that is not a list item is discarded.
func (w walker) parseList(ordered bool) (model.Node, error) {
	kind, stop := model.List, "ul"
	if ordered {
		kind, stop = model.OrderedList, "ol"
	}
	list := model.Node{Kind: kind}
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return model.Node{}, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch name := element.Name.Local; name {
			case "li":
				item, err := w.parseItem(name)
				if err != nil {
					return model.Node{}, err
				}
				list.Children = append(list.Children, item)
			default:
				if err := skipElement(w.decoder); err != nil {
					return model.Node{}, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				return list, nil
			}
		}
	}
}

// parseItem reads one list item: its inline content first, then any nested
// list it groups. Paragraphs the item holds are flattened into its text.
func (w walker) parseItem(stop string) (model.Node, error) {
	item := model.Node{Kind: model.ListItem}
	var inline []model.Node
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return model.Node{}, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			name := element.Name.Local
			switch {
			case name == "ul" || name == "ol":
				nested, err := w.parseList(name == "ol")
				if err != nil {
					return model.Node{}, err
				}
				item.Children = append(item.Children, inline...)
				inline = nil
				item.Children = append(item.Children, nested)
			case name == "p":
				kids, err := w.parseInline(name)
				if err != nil {
					return model.Node{}, err
				}
				inline = append(inline, kids...)
			case isInlineName(name):
				pieces, err := w.parseInlineElement(element)
				if err != nil {
					return model.Node{}, err
				}
				inline = append(inline, pieces...)
			default:
				if err := skipElement(w.decoder); err != nil {
					return model.Node{}, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				item.Children = append(item.Children, trimInlineEdges(inline)...)
				return item, nil
			}
		case xml.CharData:
			inline = append(inline, textNode(string(element)))
		}
	}
}

// parsePre reads a preformatted block, keeping its text verbatim; nested
// markup inside it (typically code) contributes text only.
func (w walker) parsePre(stop string) (model.Node, error) {
	var buf bytes.Buffer
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return model.Node{}, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if !isContentName(element.Name.Local) {
				if err := skipElement(w.decoder); err != nil {
					return model.Node{}, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				return model.Node{
					Kind: model.CodeBlock,
					Text: strings.TrimPrefix(buf.String(), "\n"),
				}, nil
			}
		case xml.CharData:
			buf.Write(element)
		}
	}
}

// parseTable reads rows as plain paragraphs: each row becomes one line of
// its cell texts, the only faithful low-fidelity form of a table here.
func (w walker) parseTable(stop string) ([]model.Node, error) {
	var paragraphs []model.Node
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch name := element.Name.Local; name {
			case "tr":
				cells, err := w.parseRow("tr")
				if err != nil {
					return nil, err
				}
				paragraphs = append(paragraphs, model.Node{
					Kind:     model.Paragraph,
					Children: []model.Node{textNode(strings.Join(cells, " "))},
				})
			default:
				if err := skipElement(w.decoder); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				return paragraphs, nil
			}
		}
	}
}

func (w walker) parseRow(stop string) ([]string, error) {
	var cells []string
	for {
		token, err := w.decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch name := element.Name.Local; name {
			case "td", "th":
				kids, err := w.parseInline(name)
				if err != nil {
					return nil, err
				}
				cells = append(cells, inlinePlainText(kids))
			default:
				if err := skipElement(w.decoder); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == stop {
				return cells, nil
			}
		}
	}
}

func isContentName(name string) bool {
	switch name {
	case "head", "title", "style", "script", "meta", "link", "base", "object", "svg", "form":
		return false
	}
	return true
}

func isInlineName(name string) bool {
	switch name {
	case "a", "abbr", "b", "bdi", "bdo", "br", "cite", "code", "dfn",
		"em", "i", "img", "kbd", "mark", "q", "s", "samp", "small",
		"span", "strong", "sub", "sup", "tt", "u", "var":
		return true
	}
	return false
}

func isHeading(name string) bool {
	_, ok := headingLevel(name)
	return ok
}

func headingLevel(name string) (int, bool) {
	if len(name) != 2 || name[0] != 'h' {
		return 0, false
	}
	level := int(name[1] - '0')
	if level < 1 || level > 6 {
		return 0, false
	}
	return level, true
}

// isExternalLink tells anchor targets worth keeping apart from epub-internal
// navigation. Internal anchors die: they point outside the document that
// carries them.
func isExternalLink(href string) bool {
	return strings.HasPrefix(href, "http://") ||
		strings.HasPrefix(href, "https://") ||
		strings.HasPrefix(href, "mailto:")
}

// textNode builds an inline text node, collapsing whitespace runs to single
// spaces but keeping the boundary spaces that separate inline elements from
// their neighbors.
func textNode(text string) model.Node {
	return model.Node{Kind: model.Text, Text: collapseWhitespace(text)}
}

func collapseWhitespace(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		if text == "" {
			return ""
		}
		return " "
	}
	var out strings.Builder
	if isSpaceByte(text[0]) {
		out.WriteByte(' ')
	}
	out.WriteString(strings.Join(fields, " "))
	if isSpaceByte(text[len(text)-1]) {
		out.WriteByte(' ')
	}
	return out.String()
}

func isSpaceByte(b byte) bool {
	return strings.IndexByte(" \t\n\v\f\r", b) >= 0
}

// trimInlineEdges drops blank text runs at the piece boundaries; interior
// blank runs stay, they separate neighboring elements.
func trimInlineEdges(pieces []model.Node) []model.Node {
	start, end := 0, len(pieces)
	isBlank := func(node model.Node) bool {
		return node.Kind == model.Text && strings.TrimSpace(node.Text) == ""
	}
	for start < end && isBlank(pieces[start]) {
		start++
	}
	for end > start && isBlank(pieces[end-1]) {
		end--
	}
	return pieces[start:end]
}

// inlinePlainText renders inline pieces as plain text, for places Markdown
// cannot express better: table cells and inline code.
func inlinePlainText(pieces []model.Node) string {
	var out strings.Builder
	for _, piece := range pieces {
		if piece.Kind == model.Text {
			out.WriteString(piece.Text)
			continue
		}
		if len(piece.Children) > 0 {
			out.WriteString(inlinePlainText(piece.Children))
			continue
		}
		out.WriteString(piece.Text)
	}
	return collapseWhitespace(out.String())
}
