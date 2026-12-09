# epub2md

A small Go CLI app that converts an `.epub` file to Markdown.

## Why

Built to be one stage in an agent pipeline: epub in → clean Markdown out → summarize.

EPUB is just zipped XHTML. Most epub-to-text tools either lose structure (headings, lists,
blockquotes) or drag along noise (inline styles, base64 images, nav cruft). `epub2md` keeps the
document structure an LLM needs for summarization and drops everything else.

## Design principles

* **Single binary, no dependencies at runtime.** EPUB parsing is built on the standard library
  (`archive/zip`, `encoding/xml`).
* **Markdown-first output.** Headings, paragraphs, lists, blockquotes, links, and code stay.
  Inline styles, fonts, and layout go.
* **Readable for machines and humans.** Chapter boundaries become `## `-level sections downstream
  chunking is trivial.
* **No network, ever.** Everything happens on local files.

## Install

```sh
go install github.com/hbien/epub2md@latest
```

Or build from source:

```sh
git clone https://github.com/hbien/epub2md
cd epub2md
go build -o epub2md ./cmd/epub2md
```

## Usage

```sh
# Convert to stdout
epub2md book.epub

# Convert to a file
epub2md book.epub -o book.md

# Keep images (extracted to an output dir, referenced relatively)
epub2md book.epub -o book.md --images ./book-assets
```

### Flags

| Flag | Long       | Default | Description                                          |
| ---- | ---------- | ------- | ---------------------------------------------------- |
| `-o` | `--output` | stdout  | Output file path                                     |
| `-i` | `--images` | off     | Directory to extract images into (off = drop images) |
| `-t` | `--toc`    | false   | Emit a table of contents at the top of the document  |
| `-w` | `--wrap`   | 0       | Hard-wrap paragraphs at N columns (0 = no wrapping)  |
| `-q` | `--quiet`  | false   | Suppress progress output on stderr                   |
| `-h` | `--help`   | off     | Display help message                                 |

### Exit codes

| Code | Meaning                          |
| ---- | -------------------------------- |
| 0    | Success                          |
| 1    | Invalid or unreadable epub       |
| 2    | Bad usage (missing arg, etc.)    |

## Output format

```markdown
# Book Title
Book synopsis by Author Name

## Chapter 1: The Beginning

Body text as clean Markdown paragraphs...

* Lists stay lists
* Blockquotes stay blockquotes

## Chapter 2: ...
```

* Chapters are emitted in spine order (reading order, not file order).
* Each chapter starts with its original title as a heading when available.
* Anchor links and internal cross-references are dropped (they are useless outside the epub shell).

## Use in an agent skill

This tool is designed to be scripted, not interactive:

```sh
epub2md "$1" -o /tmp/book.md --quiet && summarize /tmp/book.md
```

Notes for pipeline authors:

- Output is UTF-8, LF line endings, no trailing whitespace.
- Chapters are titled with `##` headers, a reliable split point for chunking long books.
- Errors go to stderr as a single line, safe to surface to an agent.

## Project layout

```
cmd/epub2md/      # CLI entry point and flag handling
internal/epub/    # EPUB container parsing (zip, container.xml, OPF, NCX/nav)
internal/convert/ # XHTML -> Markdown conversion
```

## Development

```sh
go build -o epub2md ./cmd/epub2md
go test ./...
go vet ./...
```
