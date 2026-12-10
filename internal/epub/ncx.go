package epub

import (
	"encoding/xml"
	"strings"
)

// The EPUB2 table of contents: a toc.ncx document whose navMap holds nested
// navPoints, each with a navLabel/text and a content/@src.

type ncxDocument struct {
	NavMap ncxNavMap `xml:"navMap"`
}

type ncxNavMap struct {
	Points []ncxPoint `xml:"navPoint"`
}

type ncxPoint struct {
	Labels  []ncxLabel `xml:"navLabel"`
	Content ncxContent `xml:"content"`
	Points  []ncxPoint `xml:"navPoint"`
}

type ncxLabel struct {
	Text string `xml:"text"`
}

type ncxContent struct {
	Src string `xml:"src,attr"`
}

func parseNCX(data []byte) ([]tocItem, error) {
	var doc ncxDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return ncxItems(doc.NavMap.Points, 0), nil
}

// ncxItems flattens the navPoint tree in document order, incrementing the
// level with each nesting step.
func ncxItems(points []ncxPoint, level int) []tocItem {
	items := make([]tocItem, 0, len(points))
	for _, point := range points {
		items = append(items, tocItem{
			Title: ncxTitle(point.Labels),
			Src:   point.Content.Src,
			Level: level,
		})
		items = append(items, ncxItems(point.Points, level+1)...)
	}
	return items
}

func ncxTitle(labels []ncxLabel) string {
	for _, label := range labels {
		if title := collapseText(label.Text); title != "" {
			return title
		}
	}
	return ""
}

// collapseText trims markup text and folds internal whitespace runs, the
// pretty-printing newlines inside a label or link.
func collapseText(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
