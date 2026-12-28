package converter

import (
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

func TestConvertPDF_SinglePage(t *testing.T) {
	book, err := ConvertPDF(readTestdata(t, "sample.pdf"), "test")
	if err != nil {
		t.Fatal(err)
	}
	section := writeAndRead(t, book)["EPUB/xhtml/section0001.xhtml"]
	if !strings.Contains(section, "Hello from PDF") {
		t.Errorf("PDF text is missing: %s", section)
	}
}

func TestConvertPDF_InvalidData(t *testing.T) {
	if _, err := ConvertPDF([]byte("not a pdf"), ""); err == nil {
		t.Error("expected an error")
	}
}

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
