package converter

import (
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

func TestStartsMidList(t *testing.T) {
	for marker, want := range map[string]bool{
		"j.": true, "B)": true,
		"a.": false, "i.": false, "1.": false, "•": false, "": false,
	} {
		b := block{Block: gofastcore.Block{Kind: gofastcore.KindListItem, Marker: marker}}
		if got := startsMidList(b); got != want {
			t.Errorf("startsMidList(%q) = %v, want %v", marker, got, want)
		}
	}
}

func TestUnlist(t *testing.T) {
	b := gofastcore.Block{
		Kind:   gofastcore.KindListItem,
		Marker: "j.",
		Text:   "q. public",
		Spans:  []gofastcore.Span{{Start: 3, End: 9}},
	}
	unlist(&b)
	span := b.Spans[0]
	if b.Kind != gofastcore.KindParagraph || b.Text != "j. q. public" || b.Text[span.Start:span.End] != "public" {
		t.Errorf("got %v %q %q", b.Kind, b.Text, b.Text[span.Start:span.End])
	}
}

func TestPrintable(t *testing.T) {
	got := printable("☞ Archive ☜ ✓ done 🎉 ⚠️ café © a → b 漢")
	want := "» Archive « + done   café © a -> b 漢"
	if got != want {
		t.Errorf("printable = %q, want %q", got, want)
	}
}

func TestContentBlocks_ParagraphAcrossPages(t *testing.T) {
	paragraph := func(text string) gofastcore.Block {
		return gofastcore.Block{Kind: gofastcore.KindParagraph, Text: text}
	}
	rest := paragraph(`"weather-tight" enclosure made from a bin.`)
	start := strings.Index(rest.Text, "made from a bin")
	rest.Spans = []gofastcore.Span{{Start: start, End: start + len("made from a bin"), Href: "https://example.com"}}
	doc := &gofastcore.Document{Parts: []gofastcore.Part{
		{Number: 1, Blocks: []gofastcore.Block{
			paragraph("This year I finally got a very basic version running, which involved a"),
			{Kind: gofastcore.KindFooter, Text: "1 of 2"},
		}},
		{Number: 2, Blocks: []gofastcore.Block{
			{Kind: gofastcore.KindHeader, Text: "Title https://example.com/a"},
			rest,
			paragraph("A new paragraph."),
		}},
	}}

	blocks := contentBlocks(doc)
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want the split paragraph and the new one: %+v", len(blocks), blocks)
	}
	joined := blocks[0]
	want := `This year I finally got a very basic version running, which involved a "weather-tight" enclosure made from a bin.`
	if joined.Text != want {
		t.Errorf("text = %q", joined.Text)
	}
	if span := joined.Spans[0]; joined.Text[span.Start:span.End] != "made from a bin" {
		t.Errorf("link moved to %q", joined.Text[span.Start:span.End])
	}
}
