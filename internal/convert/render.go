package convert

import (
	"fmt"
	"path"
	"strings"

	"github.com/hbien/epub2md/internal/model"
)

// Render builds the Markdown document for a parsed book: front matter, the
// optional table of contents, then every chapter in spine order. Chapters
// whose XHTML cannot be parsed contribute their header only; body headings
// sit below the reserved "# " and "## " levels so chunking stays reliable.
func Render(book model.Book, opts model.Options) string {
	ctx := renderContext{
		images:     book.Images,
		emitImages: opts.Images != "",
		wrap:       opts.Wrap,
	}

	var out mdWriter
	var front []string
	if title := strings.TrimSpace(book.Title); title != "" {
		front = append(front, "# "+title)
	}
	if author := strings.TrimSpace(book.Author); author != "" {
		front = append(front, author)
	}
	out.block(front)

	if opts.TOC {
		out.block(tocLines(book.TOC))
	}

	for _, chapter := range book.Chapters {
		if title := strings.TrimSpace(chapter.Title); title != "" {
			out.block([]string{"## " + title})
		}
		nodes, err := Parse(chapter.Content)
		if err != nil {
			continue
		}
		ctx.baseDir = path.Dir(chapter.Path)
		out.block(renderFlow(nodes, ctx))
	}
	return finishMarkdown(out.String())
}

func tocLines(entries []model.TOCEntry) []string {
	if len(entries) == 0 {
		return nil
	}
	lines := make([]string, 0, len(entries)+1)
	lines = append(lines, "## Contents")
	for _, entry := range entries {
		if title := strings.TrimSpace(entry.Title); title != "" {
			lines = append(lines, strings.Repeat("  ", entry.Level)+"* "+title)
		}
	}
	return lines
}

// renderContext carries what one render pass needs: the image manifest and
// whether refs are wanted, the chapter directory image sources resolve
// against, and the wrap width.
type renderContext struct {
	images     map[string][]byte
	baseDir    string
	emitImages bool
	wrap       int
}

func renderFlow(nodes []model.Node, ctx renderContext) []string {
	var lines []string
	for _, node := range nodes {
		block := renderBlock(node, ctx)
		if len(block) == 0 {
			continue
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, block...)
	}
	return lines
}

func renderBlock(node model.Node, ctx renderContext) []string {
	switch node.Kind {
	case model.Paragraph:
		text := normalizeInline(renderInline(node.Children, ctx))
		return wrapLines(text, ctx.wrap)

	case model.Heading:
		text := normalizeInline(renderInline(node.Children, ctx))
		if text == "" {
			return nil
		}
		return []string{demotedHeadingMarker(node.Level) + " " + text}

	case model.Blockquote:
		inner := renderFlow(node.Children, ctx)
		lines := make([]string, 0, len(inner))
		for _, line := range inner {
			if line == "" {
				lines = append(lines, ">")
				continue
			}
			lines = append(lines, "> "+line)
		}
		return lines

	case model.List, model.OrderedList:
		return renderList(node, ctx, "")

	case model.CodeBlock:
		return codeFence(node.Text)

	default:
		return nil
	}
}

// demotedHeadingMarker shifts authored heading levels by two: the document's
// own h1 belongs below the book title(#) and chapter(##) levels, and never
// above the Markdown six-heading cap.
func demotedHeadingMarker(level int) string {
	level += 2
	if level > 6 {
		level = 6
	}
	return strings.Repeat("#", level)
}

// renderList renders one list, headIndent prefixing every line it emits;
// nested lists indent one space pair further.
func renderList(list model.Node, ctx renderContext, headIndent string) []string {
	ordered := list.Kind == model.OrderedList
	var lines []string
	for i, item := range list.Children {
		if item.Kind != model.ListItem {
			continue
		}
		marker := "* "
		if ordered {
			marker = fmt.Sprintf("%d. ", i+1)
		}
		var nested []model.Node
		var inline []model.Node
		for _, child := range item.Children {
			switch child.Kind {
			case model.List, model.OrderedList:
				nested = append(nested, child)
			case model.Paragraph:
				inline = append(inline, child.Children...)
			default:
				inline = append(inline, child)
			}
		}

		itemLines := wrapLines(normalizeInline(renderInline(inline, ctx)), ctx.wrap-len(headIndent+marker))
		for j, line := range itemLines {
			prefix := headIndent + marker
			if j > 0 {
				prefix = headIndent + strings.Repeat(" ", len(marker))
			}
			lines = append(lines, prefix+line)
		}
		for _, sub := range nested {
			lines = append(lines, renderList(sub, ctx, headIndent+"  ")...)
		}
	}
	return lines
}

// renderInline prints inline nodes into one string: markers around wrappers,
// image references resolved through the image manifest, skips in the spaces.
func renderInline(nodes []model.Node, ctx renderContext) string {
	var out strings.Builder
	for _, node := range nodes {
		switch node.Kind {
		case model.Text:
			out.WriteString(node.Text)
		case model.Emphasis:
			out.WriteString("*" + renderInline(node.Children, ctx) + "*")
		case model.Strong:
			out.WriteString("**" + renderInline(node.Children, ctx) + "**")
		case model.CodeInline:
			out.WriteString("`" + strings.TrimSpace(node.Text) + "`")
		case model.Link:
			out.WriteString("[" + renderInline(node.Children, ctx) + "](" + node.Href + ")")
		case model.Image:
			if ref := imageRef(node, ctx); ref != "" {
				out.WriteString("![" + node.Text + "](" + ref + ")")
			}
		case model.Paragraph:
			out.WriteString(normalizeInline(renderInline(node.Children, ctx)))
		default:
			if len(node.Children) > 0 {
				out.WriteString(renderInline(node.Children, ctx))
			}
		}
	}
	return out.String()
}

// imageRef resolves an image node's source against the chapter directory
// into the book's image manifest; images without a manifest entry drop
// rather than render broken links.
func imageRef(node model.Node, ctx renderContext) string {
	if !ctx.emitImages || node.Href == "" {
		return ""
	}
	name := path.Join(path.Clean(ctx.baseDir), path.Clean(node.Href))
	if _, ok := ctx.images[name]; ok {
		return name
	}
	return ""
}

func wrapLines(text string, columns int) []string {
	if text == "" {
		return nil
	}
	if columns <= 0 {
		return []string{text}
	}
	return strings.Split(Wrap(text, columns), "\n")
}

// codeFence renders a verbatim block; trailing whitespace never survives
// (the final pass strips it) and a fence that appears in the content grows
// the fence instead of ending it.
func codeFence(content string) []string {
	fence := "```"
	for strings.Contains(content, fence) {
		fence += "`"
	}
	content = strings.Trim(content, "\n")
	if content == "" {
		return []string{fence, fence}
	}
	lines := strings.Split(content, "\n")
	return append([]string{fence}, append(lines, fence)...)
}

// normalizeInline flattens an inline render into single-spaced prose: after
// dropped images or skipped elements remain doubled spaces, and paragraph
// text has no place for either.
func normalizeInline(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// finishMarkdown normalizes the assembled document: no trailing whitespace,
// no blank lines at the end beyond the closing newline.
func finishMarkdown(md string) string {
	if md == "" {
		return ""
	}
	lines := strings.Split(md, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	end := len(lines)
	for end > 0 && lines[end-1] == "" {
		end--
	}
	return strings.Join(lines[:end], "\n") + "\n"
}

// mdWriter collects blocks, separating consecutive ones with one blank line
// and leaving a clean end for finishMarkdown.
type mdWriter struct {
	out       strings.Builder
	needBlank bool
}

func (w *mdWriter) block(lines []string) {
	if len(lines) == 0 {
		return
	}
	if w.needBlank {
		w.out.WriteString("\n")
	}
	w.needBlank = false
	for _, line := range lines {
		w.out.WriteString(line + "\n")
	}
	w.needBlank = true
}

func (w *mdWriter) String() string {
	return w.out.String()
}
