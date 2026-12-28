// Package converter turns web pages printed to PDF into EPUB books.
//
// go-fast-pdf rebuilds the paragraphs, headings and lists of a PDF. This package
// picks a title and author, finds code blocks and writes the chapters.
package converter

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	gofastpdf "github.com/go-fast-docs/go-fast-pdf"
	"github.com/jboverfelt/epubprinter/epub"
)

// defaultAuthor is used when a document doesn't say who wrote it.
const defaultAuthor = "epubprinter"

// Limits on what one print job may cost, chosen for a small computer.
const (
	pdfTimeout      = time.Minute
	maxPDFBytes     = 100 << 20
	maxDecodedBytes = 256 << 20
)

// ConvertPDF converts a PDF into a book. The title is kept unless it is generic.
func ConvertPDF(data []byte, title string) (*epub.Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), pdfTimeout)
	defer cancel()

	options := &gofastcore.Options{
		Spans:  true, // bold, italic and links
		Images: gofastcore.ImagesData,
		Limits: gofastcore.Limits{MaxInputBytes: maxPDFBytes, MaxDecodedBytes: maxDecodedBytes},
	}
	doc, err := gofastpdf.Extract(ctx, bytes.NewReader(data), int64(len(data)), options)
	if err != nil {
		return nil, fmt.Errorf("read PDF: %w", err)
	}

	blocks := contentBlocks(doc)
	if len(blocks) == 0 {
		return nil, errors.New("PDF has no text or images")
	}
	if err := markCode(data, blocks); err != nil {
		return nil, fmt.Errorf("find code blocks: %w", err)
	}

	if GenericTitle(title) {
		found := doc.Metadata.Title
		if GenericTitle(found) {
			found = cmp.Or(runningTitle(doc), largestHeading(blocks))
		}
		title = cmp.Or(found, title, "PDF Document")
	}
	var author string
	if len(doc.Metadata.Authors) > 0 {
		author = doc.Metadata.Authors[0]
	}

	author = cmp.Or(author, byline(blocks), defaultAuthor)
	book := &epub.Book{Title: printable(title), Author: printable(author)}
	if err := addChapters(book, blocks); err != nil {
		return nil, err
	}
	return book, nil
}

// block is a block of the document and the page it is on.
type block struct {
	gofastcore.Block
	page int
}

// contentBlocks returns the blocks to put in the book: everything but running
// headers and footers and hidden content, with paragraphs that were split
// across pages joined up and false list items turned back into paragraphs.
func contentBlocks(doc *gofastcore.Document) []block {
	var blocks []block
	for part, b := range doc.AllBlocks() {
		if b.Kind.Furniture() || b.DisplayWhole()&gofastcore.DisplayHidden != 0 {
			continue
		}
		next := block{*b, part.Number}
		if n := len(blocks); startsMidList(next) && (n == 0 || blocks[n-1].Kind != gofastcore.KindListItem) {
			unlist(&next.Block)
		}
		if n := len(blocks); n > 0 && continuesParagraph(blocks[n-1], next) {
			join(&blocks[n-1].Block, next.Block)
			blocks[n-1].page = part.Number
			continue
		}
		blocks = append(blocks, next)
	}
	return blocks
}

// startsMidList reports whether b is a list item marked with a letter that no
// list starts with, like the initial in a signature "j. q. public".
func startsMidList(b block) bool {
	if b.Kind != gofastcore.KindListItem {
		return false
	}
	letter := strings.ToLower(strings.TrimRight(b.Marker, ".)"))
	return len(letter) == 1 && letter >= "b" && letter <= "z" && letter != "i"
}

// unlist makes a list item a paragraph that begins with its marker.
func unlist(b *gofastcore.Block) {
	offset := len(b.Marker) + 1
	spans := make([]gofastcore.Span, len(b.Spans))
	for i, span := range b.Spans {
		span.Start += offset
		span.End += offset
		spans[i] = span
	}
	b.Kind, b.Text, b.Spans = gofastcore.KindParagraph, b.Marker+" "+b.Text, spans
}

// continuesParagraph reports whether next is the rest of paragraph prev.
func continuesParagraph(prev, next block) bool {
	if prev.Kind != gofastcore.KindParagraph || next.Kind != gofastcore.KindParagraph {
		return false
	}
	if next.Continued {
		return true
	}
	// The library misses some splits, such as before a quotation mark. A long
	// paragraph that stops mid-sentence at the end of a page carries on.
	return next.page == prev.page+1 && len(prev.Text) > 60 &&
		!strings.ContainsAny(prev.Text[len(prev.Text)-1:], `.!?:"`) &&
		!strings.HasSuffix(prev.Text, "”")
}

func join(b *gofastcore.Block, next gofastcore.Block) {
	offset := len(b.Text) + 1
	b.Text += " " + next.Text
	for _, span := range next.Spans {
		span.Start += offset
		span.End += offset
		b.Spans = append(b.Spans, span)
	}
}
