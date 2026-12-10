// Package epub reads EPUB container files. Parse turns raw epub bytes into a
// model.Book: the zip layout, container.xml, the OPF package (metadata,
// manifest, spine) and both table-of-contents formats, EPUB2's NCX and EPUB3's
// nav. Chapters come out in spine order; everything is read from memory, so
// the shell only opens the file itself.
package epub

import (
	"archive/zip"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/hbien/epub2md/internal/model"
)

// ErrInvalid marks bytes that are not a readable epub: a broken zip, a missing
// container or package document, or documents the spine references but the zip
// does not contain. Every other error the package returns wraps it, so callers
// classify with errors.Is.
var ErrInvalid = errors.New("invalid epub")

const (
	xhtmlMediaType = "application/xhtml+xml"
	htmlMediaType  = "text/html"
	ncxMediaType   = "application/x-dtbncx+xml"
)

// Parse reads an epub held in memory and returns its book value.
func Parse(data []byte) (model.Book, error) {
	files, err := openZip(data)
	if err != nil {
		return model.Book{}, invalidf("cannot read zip archive: %v", err)
	}

	containerData, err := readZipFile(files, "META-INF/container.xml")
	if err != nil {
		return model.Book{}, invalidf("no META-INF/container.xml: %v", err)
	}
	opfRel, err := parseContainer(containerData)
	if err != nil {
		return model.Book{}, invalidf("cannot parse META-INF/container.xml: %v", err)
	}
	opfPath := resolveHref("", opfRel)
	if opfPath == "" {
		return model.Book{}, invalidf("META-INF/container.xml has no rootfile")
	}

	opfData, err := readZipFile(files, opfPath)
	if err != nil {
		return model.Book{}, invalidf("missing package document %s: %v", opfPath, err)
	}
	pkg, err := parseOPF(opfData)
	if err != nil {
		return model.Book{}, invalidf("cannot parse %s: %v", opfPath, err)
	}

	toc := bookTOC(files, pkg, path.Dir(opfPath))
	chapters, err := bookChapters(files, pkg, path.Dir(opfPath), toc)
	if err != nil {
		return model.Book{}, err
	}

	return model.Book{
		Title:    firstNonEmpty(pkg.Metadata.Titles),
		Author:   firstNonEmpty(pkg.Metadata.Creators),
		Chapters: chapters,
		TOC:      toc,
		Images:   bookImages(files, pkg, path.Dir(opfPath)),
	}, nil
}

// bookChapters builds the chapter list in spine order. Items the manifest
// does not list, non-XHTML media types and linear="no" items are skipped; a
// document already seen is as well, so spines that walk the same file twice do
// not duplicate chapters.
func bookChapters(files map[string]*zip.File, pkg opfPackage, baseDir string, toc []model.TOCEntry) ([]model.Chapter, error) {
	byID := make(map[string]opfItem, len(pkg.Manifest.Items))
	for _, item := range pkg.Manifest.Items {
		byID[item.ID] = item
	}
	titles := chapterTitles(toc)

	chapters := make([]model.Chapter, 0, len(pkg.Spine.ItemRefs))
	seen := make(map[string]bool)
	for _, ref := range pkg.Spine.ItemRefs {
		id, _, _ := strings.Cut(ref.IDRef, "#")
		item, ok := byID[id]
		if !ok || ref.Linear == "no" || !isChapterMedia(mediaType(item.MediaType)) {
			continue
		}
		docPath := resolveHref(baseDir, item.Href)
		if docPath == "" || seen[docPath] {
			continue
		}
		content, err := readZipFile(files, docPath)
		if err != nil {
			return nil, invalidf("spine references missing document %s", docPath)
		}
		seen[docPath] = true
		chapters = append(chapters, model.Chapter{
			Title:   titles[docPath],
			Path:    docPath,
			Content: content,
		})
	}
	return chapters, nil
}

// bookTOC reads the table of contents, EPUB3's nav first and EPUB2's NCX as
// fallback. Neither format existing, nor an unparsable one, is fine: the book
// then simply has none.
func bookTOC(files map[string]*zip.File, pkg opfPackage, baseDir string) []model.TOCEntry {
	if doc := tocDocument(files, pkg, baseDir, isNavManifestItem); doc != nil {
		if entries, err := parseNav(doc); err == nil {
			return resolveTOC(baseDir, entries)
		}
	}
	if doc := tocDocument(files, pkg, baseDir, isNCXManifestItem); doc != nil {
		if entries, err := parseNCX(doc); err == nil {
			return resolveTOC(baseDir, entries)
		}
	}
	return nil
}

// tocDocument reads the first manifest item a caller accepts as a table of
// contents document. Returns nil when no item matches or the zip does not
// hold it, which leaves the book without a table of contents.
func tocDocument(files map[string]*zip.File, pkg opfPackage, baseDir string, accept func(opfItem) bool) []byte {
	for _, item := range pkg.Manifest.Items {
		if !accept(item) {
			continue
		}
		if doc, err := readZipFile(files, resolveHref(baseDir, item.Href)); err == nil {
			return doc
		}
	}
	return nil
}

func isNavManifestItem(item opfItem) bool {
	if !isNavProperty(item.Properties) {
		return false
	}
	media := mediaType(item.MediaType)
	return media == xhtmlMediaType || media == htmlMediaType
}

func isNCXManifestItem(item opfItem) bool {
	return mediaType(item.MediaType) == ncxMediaType
}

// bookImages collects every manifest image item, keyed by its position in the
// zip. Image items the zip does not hold are skipped: broken pictures must
// not fail the whole conversion.
func bookImages(files map[string]*zip.File, pkg opfPackage, baseDir string) map[string][]byte {
	images := make(map[string][]byte)
	for _, item := range pkg.Manifest.Items {
		if !strings.HasPrefix(mediaType(item.MediaType), "image/") {
			continue
		}
		data, err := readZipFile(files, resolveHref(baseDir, item.Href))
		if err != nil {
			continue
		}
		images[resolveHref(baseDir, item.Href)] = data
	}
	return images
}

// chapterTitles picks one label per chapter document: the first table of
// contents entry mentioning it, in document order.
func chapterTitles(toc []model.TOCEntry) map[string]string {
	titles := make(map[string]string, len(toc))
	for _, entry := range toc {
		if entry.Href != "" && entry.Title != "" {
			if _, ok := titles[entry.Href]; !ok {
				titles[entry.Href] = entry.Title
			}
		}
	}
	return titles
}

func mediaType(value string) string {
	base, _, _ := strings.Cut(value, ";")
	return strings.ToLower(strings.TrimSpace(base))
}

func isNavProperty(properties string) bool {
	return slices.Contains(strings.Fields(properties), "nav")
}

func isChapterMedia(media string) bool {
	return media == xhtmlMediaType || media == htmlMediaType
}

func firstNonEmpty(values []string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// resolveHref strips a href's fragment and joins it onto the base directory:
// the OPF's directory for manifest links, the zip root for container links.
func resolveHref(baseDir, href string) string {
	if base, _, found := strings.Cut(href, "#"); found {
		href = base
	}
	href = strings.TrimSpace(href)
	if href == "" {
		return ""
	}
	href = strings.TrimPrefix(href, "/")
	return path.Join(path.Clean(baseDir), href)
}

func resolveTOC(baseDir string, items []tocItem) []model.TOCEntry {
	entries := make([]model.TOCEntry, 0, len(items))
	for _, item := range items {
		entries = append(entries, model.TOCEntry{
			Title: item.Title,
			Href:  resolveHref(baseDir, item.Src),
			Level: item.Level,
		})
	}
	return entries
}

// invalidf wraps ErrInvalid into a single-line message, turning every read or
// parse failure into the one error class the shell maps to exit code 1.
func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}
