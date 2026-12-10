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
* **The conversion is a pure function.** Reading, writing, and exit codes live in `main`; the
  epub parsing and Markdown rendering stages take bytes and return strings, so they can be
  exercised without a filesystem.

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
* Body headings are demoted two levels so the `# ` title and `## ` chapter boundaries stay unique
  (a chapter's own `<h1>` becomes `###`).
* Chapters without a table-of-contents label start directly with their body.
* `--toc` emits a `## Contents` block before the first chapter, nested by table-of-contents depth.
* Images referenced in body text become `![alt](path)` when `--images` is set; `path` is the
  image's location inside the epub, mirrored under the extraction directory. Without `--images`
  images are dropped.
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

## Architecture

The code follows a functional core / imperative shell split. Everything that can be a
pure function is one: bytes and values in, values out, no I/O, no global state.

```
      side effects                    pure transforms
  ┌───────────────────┐          ┌──────────────────────────────┐
  │ cmd/epub2md       │          │ internal/model               │
  │  argv, files,     │  ─────▶  │ internal/epub  (parsers)     │
  │  stdout, exit     │          │ internal/convert (renderers) │
  └───────────────────┘          └──────────────────────────────┘
```

Data flows one way: `argv` → `model.Options` → `model.Book` → Markdown → output file.

* The shell (`internal/cli`, entered from `cmd/epub2md`) owns flag parsing, opening the epub,
  extracting images, writing output, progress on stderr, and mapping errors to exit codes.
* The core never touches `*os.File` or a `flag.FlagSet`. Parsers take `[]byte` and return
  values; renderers take values and return `string`, so each stage is testable on its own.
* `internal/model` holds the shared representation (the parsed `Options`, the `Book`, the
  intermediate `Node` tree) and depends on nothing else in the repo, which lets the epub and
  convert packages evolve independently.

## Project layout

```
cmd/epub2md/      # main: calls cli.Run, nothing else
internal/cli/     # Shell: flags -> model.Options, I/O, exit codes
internal/model/   # Shared types: Options, Book, Chapter, Node, TOCEntry
internal/epub/    # EPUB container parsing (zip, container.xml, OPF, NCX/nav)
internal/convert/ # XHTML -> Node tree -> Markdown
testdata/         # Sample epubs and golden Markdown output
```

Format-specific wire schemas (`container.xml`, OPF, nav) stay beside their parsers in
`internal/epub`; only the representation shared across packages lives in `internal/model`.

## Development

The Makefile wraps the usual commands (`make help` lists all targets):

```sh
make build   # go build -o epub2md ./cmd/epub2md
make test    # go test ./...
make vet     # go vet ./...
make fmt     # gofmt -l -w .
make lint    # golangci-lint (v2 config in .golangci.yml, installed into .bin/)
make ci      # vet + test + lint
```
