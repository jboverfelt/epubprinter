package converter

import (
	"slices"
	"strings"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/jboverfelt/epubprinter/epub"
)

func escape(s string) string { return epub.Escape(printable(s)) }

// standIns writes symbols the reader has no glyph for with characters it has.
var standIns = strings.NewReplacer(
	"☛", "»", "☞", "»", "➔", "->", "➜", "->", "➤", "»", "☚", "«", "☜", "«",
	"→", "->", "←", "<-", "↔", "<->", "⇒", "=>", "↑", "^", "↓", "v",
	"≤", "<=", "≥", ">=", "≠", "!=", "≈", "~",
	"✓", "+", "✔", "+", "✗", "×", "✘", "×",
)

// printable replaces or removes symbols that would otherwise be drawn as a
// question mark in a diamond. CrossPoint's reading fonts, including ones added
// on the memory card, may have no arrows, dingbats, pictographs or emoji.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		missing := r >= 0x2300 && r <= 0x2bff || r >= 0x1f000 && r <= 0x1faff ||
			r >= 0xfe00 && r <= 0xfe0f // selects the emoji form of a symbol
		if missing {
			return -1
		}
		return r
	}, standIns.Replace(s))
}

// inline returns the text of a block as XHTML, with its links and its bold and
// italic, leaving out the styles in ignore.
//
// Spans may overlap, so the text is cut wherever any span starts or ends, and
// each piece is formatted by the spans that cover it.
func inline(b gofastcore.Block, ignore gofastcore.Style) string {
	cuts := []int{0, len(b.Text)}
	for _, span := range b.Spans {
		cuts = append(cuts, span.Start, span.End)
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)

	var out strings.Builder
	link := "" // the address of the open <a>
	for i := 0; i+1 < len(cuts); i++ {
		start, end := cuts[i], cuts[i+1]
		if start < 0 || end > len(b.Text) {
			continue
		}
		var style gofastcore.Style
		href := ""
		for _, span := range b.Spans {
			if span.Start <= start && end <= span.End {
				style |= span.Style
				if webAddress(span.Href) {
					href = span.Href
				}
			}
		}
		style &^= ignore

		if href != link {
			if link != "" {
				out.WriteString("</a>")
			}
			if href != "" {
				out.WriteString(`<a href="` + epub.Escape(href) + `">`)
			}
			link = href
		}
		piece := escape(b.Text[start:end])
		if style&gofastcore.StyleItalic != 0 {
			piece = "<i>" + piece + "</i>"
		}
		if style&gofastcore.StyleBold != 0 {
			piece = "<b>" + piece + "</b>"
		}
		out.WriteString(piece)
	}
	if link != "" {
		out.WriteString("</a>")
	}
	return out.String()
}

// webAddress reports whether a link leads out of the document. Links within it
// would point at pages that no longer exist.
func webAddress(href string) bool {
	return strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") ||
		strings.HasPrefix(href, "mailto:")
}
