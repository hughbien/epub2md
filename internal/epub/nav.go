package epub

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strings"
)

// The EPUB3 table of contents: an XHTML document with a <nav
// epub:type="toc"> element whose nested ordered lists carry the entries.
// There is no DOM in the standard library, so this walks the token stream,
// keeping only links and their nesting.

// tocItem is the parser-neutral table of contents entry that parseNCX and
// parseNav produce; resolveTOC turns it into a model.TOCEntry.
type tocItem struct {
	Title string
	Src   string
	Level int
}

// parseNav locates the table of contents nav and returns its entries. The nav
// carrying epub:type="toc" wins; without one the first nav element is read,
// the spec's fallback for older nav documents.
func parseNav(data []byte) ([]tocItem, error) {
	entries, err := findNav(data, isTOCNav)
	if len(entries) > 0 || err != nil {
		return entries, err
	}
	return findNav(data, isAnyNav)
}

// findNav scans for the first nav element the caller accepts and parses its
// content. Non-nav elements are walked into, not skipped: the toc nav lives
// inside html and body, and skipping those would swallow it.
func findNav(data []byte, accept func(xml.StartElement) bool) ([]tocItem, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, nil
			}
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "nav" {
			continue
		}
		if !accept(start) {
			if err := skipElement(decoder); err != nil {
				return nil, err
			}
			continue
		}
		return parseNavContent(decoder, 0)
	}
}

func isTOCNav(start xml.StartElement) bool {
	for _, attr := range start.Attr {
		if attr.Name.Local == "type" && hasToken(attr.Value, "toc") {
			return true
		}
	}
	return false
}

func isAnyNav(xml.StartElement) bool {
	return true
}

func hasToken(value, token string) bool {
	return slices.Contains(strings.Fields(value), token)
}

// parseNavContent reads a nav element's children to its closing tag: ordered
// lists of entries, with anything else (headings, labels) discarded.
func parseNavContent(decoder *xml.Decoder, level int) ([]tocItem, error) {
	var items []tocItem
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local == "ol" {
				list, err := parseNavList(decoder, level)
				if err != nil {
					return nil, err
				}
				items = append(items, list...)
				continue
			}
			if err := skipElement(decoder); err != nil {
				return nil, err
			}
		case xml.EndElement:
			if element.Name.Local == "nav" {
				return items, nil
			}
		}
	}
}

// parseNavList reads one ordered list's items to its closing tag.
func parseNavList(decoder *xml.Decoder, level int) ([]tocItem, error) {
	var items []tocItem
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local == "li" {
				list, err := parseNavItem(decoder, level)
				if err != nil {
					return nil, err
				}
				items = append(items, list...)
				continue
			}
			if err := skipElement(decoder); err != nil {
				return nil, err
			}
		case xml.EndElement:
			if element.Name.Local == "ol" {
				return items, nil
			}
		}
	}
}

// parseNavItem reads one list item: the first link's text and href, then any
// nested list. Items without a link (grouping labels) contribute only their
// children.
func parseNavItem(decoder *xml.Decoder, level int) ([]tocItem, error) {
	var items []tocItem
	var linked bool
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch element.Name.Local {
			case "a":
				href := attribute(element, "href")
				if href == "" || linked {
					if err := skipElement(decoder); err != nil {
						return nil, err
					}
					continue
				}
				text, err := parseAnchorText(decoder)
				if err != nil {
					return nil, err
				}
				items = append(items, tocItem{Title: text, Src: href, Level: level})
				linked = true
			case "ol":
				list, err := parseNavList(decoder, level+1)
				if err != nil {
					return nil, err
				}
				items = append(items, list...)
			default:
				if err := skipElement(decoder); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if element.Name.Local == "li" {
				return items, nil
			}
		}
	}
}

// parseAnchorText accumulates the character data inside an anchor's start
// tag it was called with and up to that anchor's closing tag, including text
// wrapped in nested elements like span.
func parseAnchorText(decoder *xml.Decoder) (string, error) {
	var text bytes.Buffer
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return "", err
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			text.Write(element)
		}
	}
	return collapseText(text.String()), nil
}

// skipElement discards a started element and everything nested in it, using
// the synthetic EndElement the decoder emits for self-closing tags.
func skipElement(decoder *xml.Decoder) error {
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		switch token.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
	}
	return nil
}

func attribute(start xml.StartElement, name string) string {
	for _, attr := range start.Attr {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}
