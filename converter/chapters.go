package converter

import (
	"fmt"
	"slices"
	"strings"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/jboverfelt/epubprinter/epub"
)

const (
	// E-readers with little memory struggle with long chapters.
	maxChapterBytes = 20_000
	// Less than this before the first heading stays in that heading's chapter.
	minChapterBytes = 1_000
)

// chapterWriter collects XHTML and cuts it into chapters.
type chapterWriter struct {
	book  *epub.Book
	body  strings.Builder
	title string // of the current chapter
	part  int    // counts the pieces of a chapter that was too long
	cut   bool   // whether a chapter has been written
	list  string // tag of the open list, if any
}

// addChapters writes blocks to book, starting a chapter at each top-level
// heading and splitting long chapters between blocks.
func addChapters(book *epub.Book, blocks []block) error {
	split := splitLevel(blocks)
	w := &chapterWriter{book: book, title: book.Title, part: 1}
	images := map[string]string{} // image ID to address in the book
	afterHeading := false

	for _, b := range blocks {
		markup, err := render(book, b.Block, images)
		if err != nil {
			return err
		}
		if markup == "" {
			continue
		}

		// Don't separate a heading from the text that follows it.
		if !afterHeading && w.body.Len()+len(markup) > maxChapterBytes {
			w.flush()
			w.part++
		}
		afterHeading = b.Kind == gofastcore.KindHeading
		if afterHeading && b.Level == split {
			if w.cut || w.body.Len() > minChapterBytes {
				w.flush()
			}
			w.title, w.part = b.Text, 1
		}
		w.write(b.Block, markup)
	}
	w.flush()
	return nil
}

// splitLevel is the heading level that starts a chapter: the highest one, unless
// there is a single such heading, which is the title of the whole document.
func splitLevel(blocks []block) uint8 {
	var levels []uint8
	for _, b := range blocks {
		if b.Kind == gofastcore.KindHeading {
			levels = append(levels, b.Level)
		}
	}
	if len(levels) == 0 {
		return 0
	}
	slices.Sort(levels)
	if len(levels) > 1 && levels[0] != levels[1] {
		return levels[1]
	}
	return levels[0]
}

// write appends the markup of a block, wrapping list items in a list.
func (w *chapterWriter) write(b gofastcore.Block, markup string) {
	list := ""
	if b.Kind == gofastcore.KindListItem {
		list = "ul"
		if b.Ordered {
			list = "ol"
		}
	}
	if list != w.list {
		w.closeList()
		if list != "" {
			w.body.WriteString("<" + list + ">\n")
			w.list = list
		}
	}
	w.body.WriteString(markup)
}

func (w *chapterWriter) closeList() {
	if w.list != "" {
		w.body.WriteString("</" + w.list + ">\n")
		w.list = ""
	}
}

func (w *chapterWriter) flush() {
	w.closeList()
	if w.body.Len() == 0 {
		return
	}
	title := w.title
	if w.part > 1 {
		title = fmt.Sprintf("%s (%d)", title, w.part)
	}
	w.book.AddChapter(printable(title), w.body.String())
	w.body.Reset()
	w.cut = true
}

// render returns the XHTML for a block, adding any image it shows to the book.
// It returns "" for a block with nothing to show.
func render(book *epub.Book, b gofastcore.Block, images map[string]string) (string, error) {
	switch b.Kind {
	case gofastcore.KindImage:
		return renderImage(book, b, images)
	case gofastcore.KindTable:
		return renderTable(b.Table), nil
	}
	if b.Text == "" {
		return "", nil
	}

	switch b.Kind {
	case gofastcore.KindHeading:
		level := min(max(b.Level, 1), 6)
		// Headings are already bold.
		return fmt.Sprintf("<h%d>%s</h%d>\n", level, inline(b, gofastcore.StyleBold), level), nil
	case gofastcore.KindListItem:
		return "<li>" + inline(b, 0) + "</li>\n", nil
	case gofastcore.KindCode:
		return "<pre style=\"white-space: pre-wrap\">" + inline(b, 0) + "</pre>\n", nil
	case gofastcore.KindQuote:
		return "<blockquote><p>" + inline(b, 0) + "</p></blockquote>\n", nil
	default:
		return "<p>" + inline(b, 0) + "</p>\n", nil
	}
}

func renderImage(book *epub.Book, b gofastcore.Block, images map[string]string) (string, error) {
	const minPoints = 12 // smaller images are decoration or tracking pixels
	if b.Image == nil || b.Loc.BBox.X1-b.Loc.BBox.X0 < minPoints || b.Loc.BBox.Y1-b.Loc.BBox.Y0 < minPoints {
		return "", nil
	}
	// Only the first block showing an image carries its data.
	src, ok := images[b.Image.ID]
	if !ok {
		data := fitImage(b.Image.Data)
		if data == nil {
			return "", nil
		}
		var err error
		if src, err = book.AddImage(data); err != nil {
			return "", err
		}
		images[b.Image.ID] = src
	}
	return fmt.Sprintf("<p><img src=\"%s\" alt=\"\" style=\"max-width: 100%%\"/></p>\n", src), nil
}

func renderTable(table *gofastcore.Table) string {
	if table == nil {
		return ""
	}
	var out strings.Builder
	out.WriteString("<table>\n")
	for i, row := range table.Rows {
		tag := "td"
		if i < table.HeaderRows {
			tag = "th"
		}
		out.WriteString("<tr>")
		for _, cell := range row {
			fmt.Fprintf(&out, "<%s>%s</%s>", tag, escape(cell), tag)
		}
		out.WriteString("</tr>\n")
	}
	out.WriteString("</table>\n")
	return out.String()
}
