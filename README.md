# epubprinter

An IPP (Internet Printing Protocol) server that accepts print jobs over the network, converts each to an EPUB file and writes it to an output directory. It is made for printing web pages from Firefox, especially on Android, which sends them as PDF. PDF is the only format accepted.

The output directory is intended to be served by `dir2opds` and consumed by an Xteink X3 running CrossPoint Reader.

## Features

- Rebuilds headings, paragraphs, lists, tables, code blocks, links and images from the PDF, and removes print headers and footers
- Shrinks images to the Xteink X3 screen and splits long chapters
- Takes the title and author from the document, so the reader's library is readable
- Pure Go, no cgo and no external programs, so it runs on gokrazy
- Output filenames: `<timestamp>_<title>_<8 hex digits>.epub`

## Installation

```sh
CGO_ENABLED=0 go install github.com/jboverfelt/epubprinter@latest
```

Or, from a checkout:

```sh
CGO_ENABLED=0 go build -o epubprinter .
```

## Usage

```sh
./epubprinter --output /path/to/output [--listen :631] [--printer-name name] [--verbose]
```

Flags:

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--listen` | `-l` | `:631` | Address to listen on |
| `--output` | `-o` | *(required)* | Output directory for EPUB files |
| `--printer-name` | | `epubprinter` | Name of the IPP printer |
| `--save-input` | | *(off)* | Also save received documents to this directory, for troubleshooting |
| `--verbose` | `-v` | `false` | Enable verbose logging |

## Printing a web page

From a print dialog, select an IPP printer pointed at this server. On macOS/Linux with CUPS, the server is reachable via `ipp://<host>:631`.

The printer is not auto-discovered — you must add it manually using the hostname/IP and port (e.g. `ipp://<host>:631/ipp/print`).

Test with the included test client:

```sh
# Start the server (default port 631; or set EPUBPRINTER_URL)
./epubprinter --output /tmp/epub --verbose

# In another terminal
go run ./cmd/testclient testdata/article.pdf
```

Or with `ipptool`, which comes with CUPS:

```sh
ipptool -f testdata/article.pdf ipp://localhost:631/ipp/print print-job.test
```

## EPUB output

The title is the print job's name unless that is generic (Firefox sends "Firefox"), in which case it comes from the document. The author is the one recorded in the document, else a byline near the top, else "epubprinter".

Each print job produces one `.epub` file in the output directory:

```
2024-01-15T10-30-00Z_MyBlogPost_a3f4b2c1.epub
```

Serve the directory with `dir2opds` to browse the EPUBs on an xteink x3 running CrossPoint Reader.

## Development

```sh
go test ./...
```

| Package | Contents |
|---------|----------|
| `ipp` | The printer: IPP requests, job state, output files |
| `converter` | PDF to book |
| `epub` | EPUB writer |
| `config` | Command line flags |

Two libraries are used:

- [`goipp`](https://github.com/OpenPrinting/goipp) encodes and decodes IPP messages.
- [`go-fast-pdf`](https://github.com/go-fast-docs/go-fast-pdf) (with `go-fast-core`) extracts document structure from PDF. It is young and before version 1.0, so run the tests and print a real page after upgrading it.

## License

[GNU Affero General Public License](LICENSE), version 3 or later.
