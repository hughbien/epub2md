# AGENTS.md

The README is the spec: flags, exit codes, output format, package layout. Where this file and
the README disagree, the README wins and should be updated in the same change.

## Commands

```sh
make build   # go build -o epub2md ./cmd/epub2md (binary is gitignored)
make test    # go test ./...
make vet     # go vet ./...
make fmt     # gofmt -l -w .
make lint    # golangci-lint, installed into .bin/ on first run
make ci      # vet + test + lint
make cover   # coverage.out, then go tool cover -func

go test -run TestName ./internal/convert   # single test in one package
go test -race ./...
```

## Layout and boundaries

Data flows one way: `argv` → `model.Options` → `model.Book` → Markdown `string` → output file.

| Path | Role | May do I/O? |
| ---- | ---- | ---- |
| `cmd/epub2md/` | entry point only: `main` hands `os.Args` to `cli.Run` | no |
| `internal/cli/` | shell: flags, files, image extraction, stderr progress, exit codes | yes |
| `internal/model/` | shared values: `Options`, `Book`, `Chapter`, `Node`, `TOCEntry` | no |
| `internal/epub/` | container reading: zip, `container.xml`, OPF, NCX/nav | only `epub.go`, `zip.go` |
| `internal/convert/` | XHTML → `[]model.Node` → Markdown | no |
| `testdata/` | sample epubs and golden Markdown | n/a |

* Core functions take `[]byte`/values and return values; only the shell opens files or writes to
  streams. `encoding/xml` reads from `bytes.NewReader`, so the core never needs an `io.Reader`.
* `internal/model` imports nothing else from this repo.
* Wire structs for OPF, NCX, and nav live beside their parsers in `internal/epub`; nothing outside
  that package imports them, and they never move to `model`.
* `model.Options` is flags-as-data: it must not import `flag`, and no `FlagSet` reaches the core.
  The shell binds with `fs.StringVar(&o.Output, ...)` so tests can build `model.Options{Wrap: 80}`
  literally.
* Side-effect-only flags collapse in the shell: `Quiet` picks `io.Discard` vs `os.Stderr`, `Output`
  picks the destination writer. `Images` is the exception — the renderer needs to know refs are
  emitted and the shell needs the directory.
* `main` is `os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))` and nothing more; `cli.Run`
  takes its writers as parameters and returns the exit code, so tests assert both without
  spawning a process.

## CLI rules

* Exit `2` is usage: flag parse failures other than help (`flag.ErrHelp` is `0`), a missing or
  duplicated positional argument, and any `Options.Validate` error.
* Exit `1` is an invalid or unreadable epub: wrap a sentinel such as `epub.ErrInvalid` with `%w`
  and classify with `errors.Is`.
* `flag` has no alias support: register `-o` and `--output` separately against the same field.
* `flag` stops at the first positional argument; the shell pulls positionals out and resumes
  parsing around them so the README's `book.epub -o out.md` order works.
* Stdlib only. No third-party flag, CLI, or epub libraries.

## EPUB gotchas

* `META-INF/container.xml` is the only fixed path; it yields the OPF location via
  `<rootfile full-path>`. Never hardcode the OPF path.
* Manifest `href`s are relative to the OPF's directory, not the zip root: resolve against
  `path.Dir(opfPath)`.
* Chapters come out in spine order, not file order, and `linear="no"` items are skipped.
* Spine `idref`s can carry fragments (`chapter1.xhtml#sec2`); split on `#` before manifest lookup.
  Internal anchors are dropped, not rewritten.
* Two TOC formats: EPUB2 `toc.ncx` (`navMap`/`navPoint`/`navLabel`) and EPUB3's
  `<nav epub:type="toc">`. `--toc` supports both and emits nothing when neither exists.
* `encoding/xml` is namespace-aware; `dc:title`, `epub:type`, and the OPF default namespace arrive
  as qualified names. Pick `Name.Local` matching or full `Space` matching and stay consistent, or
  titles parse empty without error.
* There is no DOM in the stdlib: walk `Decoder.Token()` by hand. That walker also strips noise —
  `<head>`, `<style>`, `<script>`, inline `style`, `data:` URI images, `epub:*` attributes.
* Filter the manifest by media type (`application/xhtml+xml`, sometimes `text/html`), not by file
  extension.

## Output contract

* UTF-8, LF only, no trailing whitespace. Golden-test this; CRLF fixtures are how it breaks.
* Chapter titles are `## ` headings and the documented chunk-splitting point. Do not change levels.
* Collapse whitespace runs at the HTML → `Node` stage. Pretty-printed XHTML has newlines inside
  `<p>`, and collapsing at the wrapper instead makes `--wrap` double-wrap.
* `--wrap` is a pure `(string, int) → string` in `internal/convert`.
* stdout carries Markdown only; progress and single-line errors go to stderr.

## Testing

* Pure layers need no filesystem: inline raw-string fixtures for XML, `reflect.DeepEqual` for node
  trees, golden files in `testdata/` for Markdown.
* One integration test reads a real sample epub from `testdata/`.
* Shell tests call `cli.Run` with in-memory writers and assert exit codes.
