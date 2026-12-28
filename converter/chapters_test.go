package converter

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/jboverfelt/epubprinter/epub"
)

// readZip returns the contents of every file in a ZIP.
func readZip(t *testing.T, path string) map[string]string {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open EPUB zip: %v", err)
	}
	defer func() { _ = r.Close() }()

	files := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		files[f.Name] = string(data)
	}
	return files
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// writeAndRead writes a book and returns the contents of its files.
func writeAndRead(t *testing.T, book *epub.Book) map[string]string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.epub")
	if err := book.WriteFile(path); err != nil {
		t.Fatalf("write EPUB: %v", err)
	}
	return readZip(t, path)
}

// testdata/article.pdf was printed by Firefox from a three-page article with a
// repeating footer.
func TestConvertPDF_Article(t *testing.T) {
	book, err := ConvertPDF(readTestdata(t, "article.pdf"), "Firefox")
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "A Test Article" {
		t.Errorf("title = %q", book.Title)
	}

	var all strings.Builder
	images := 0
	for name, content := range writeAndRead(t, book) {
		if strings.HasPrefix(name, "EPUB/xhtml/") {
			all.WriteString(content)
		}
		if strings.HasPrefix(name, "EPUB/images/") {
			images++
		}
	}
	text := all.String()

	for _, want := range []string{
		"<h1>A Test Article About Printing</h1>",
		"<h2>Section number 3</h2>",
		"An <b>important</b> and <i>slanted</i> word",
		`<a href="https://example.com/x">link,</a>`,
		"x &lt; y &amp; z.",
		"<li>first item</li>",
		"code line one&#xA;    indented two</pre>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, "example.com/article") {
		t.Error("repeating footer was not removed")
	}
	if images < 2 {
		t.Errorf("got %d images", images)
	}
}

// A page tree that contains itself once crashed the whole server.
func TestConvertPDF_CyclicPageTree(t *testing.T) {
	pdf := "%PDF-1.4\n1 0 obj\n<</Type /Catalog /Pages 2 0 R>>\nendobj\n" +
		"2 0 obj\n<</Type /Pages /Count 1 /Kids [2 0 R]>>\nendobj\ntrailer\n<</Root 1 0 R>>\n%%EOF"
	if _, err := ConvertPDF([]byte(pdf), ""); err == nil {
		t.Error("expected an error")
	}
}

func TestAddChapters_SplitsLongChapters(t *testing.T) {
	book := &epub.Book{Title: "Long"}
	paragraph := block{Block: gofastcore.Block{Kind: gofastcore.KindParagraph, Text: strings.Repeat("word ", 200)}}
	blocks := make([]block, 50)
	for i := range blocks {
		blocks[i] = paragraph
	}
	if err := addChapters(book, blocks); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, chapter := range book.Chapters {
		if len(chapter.Body) > maxChapterBytes {
			t.Errorf("%s is %d bytes", chapter.Title, len(chapter.Body))
		}
		total += strings.Count(chapter.Body, "<p>")
	}
	if len(book.Chapters) != 3 || book.Chapters[2].Title != "Long (3)" || total != len(blocks) {
		t.Errorf("got %d chapters and %d paragraphs", len(book.Chapters), total)
	}
}

func TestInline_OverlappingSpans(t *testing.T) {
	b := gofastcore.Block{Text: "one two three", Spans: []gofastcore.Span{
		{Start: 0, End: 7, Href: "https://example.com/?a&b"},
		{Start: 4, End: 13, Style: gofastcore.StyleBold},
		{Start: 8, End: 13, Href: "#elsewhere"},
	}}
	want := `<a href="https://example.com/?a&amp;b">one <b>two</b></a><b> </b><b>three</b>`
	if got := inline(b, 0); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestByline(t *testing.T) {
	for text, want := range map[string]string{
		"a newsletter by J. Q. Public":     "J. Q. Public",
		"By Jane Doe":                      "Jane Doe",
		"by Ludwig van Beethoven | May 2":  "Ludwig van Beethoven",
		"Written by Jane Doe, staff":       "Jane Doe",
		"By the time we arrived":           "",
		"By Monday":                        "",
		"I was surprised by New Mexico":    "",
		"By Jane Doe and others we met at": "",
	} {
		if got := byline([]block{{Block: gofastcore.Block{Text: text}}}); got != want {
			t.Errorf("byline(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestRenderTable(t *testing.T) {
	got := renderTable(&gofastcore.Table{HeaderRows: 1, Rows: [][]string{{"Name", "Rule"}, {"Q&A", "a < b"}}})
	for _, want := range []string{"<th>Name</th>", "<th>Rule</th>", "<td>Q&amp;A</td>", "<td>a &lt; b</td>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if err := xml.Unmarshal([]byte(got), new(struct{})); err != nil {
		t.Errorf("table is not well-formed: %v", err)
	}
}
