package converter

import (
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

func TestDocumentTitle(t *testing.T) {
	header := gofastcore.Block{Kind: gofastcore.KindHeader, Text: "From the header https://example.com/a"}
	headings := []block{
		{Block: gofastcore.Block{Kind: gofastcore.KindHeading, Level: 2, Text: "A section"}},
		{Block: gofastcore.Block{Kind: gofastcore.KindHeading, Level: 1, Text: "The top heading"}},
	}

	for _, c := range []struct {
		name     string
		jobName  string
		metadata string
		page     []gofastcore.Block
		blocks   []block
		want     string
	}{
		{"meaningful job name", "My report", "Metadata", []gofastcore.Block{header}, headings, "My report"},
		{"metadata", "Firefox", "Metadata", []gofastcore.Block{header}, headings, "Metadata"},
		{"page header", "Firefox", "", []gofastcore.Block{header}, headings, "From the header"},
		{"top heading", "Firefox", "", nil, headings, "The top heading"},
		{"nothing to go on", "", "", nil, nil, "PDF Document"},
	} {
		doc := &gofastcore.Document{
			Metadata: gofastcore.Metadata{Title: c.metadata},
			Parts:    []gofastcore.Part{{Number: 1, Blocks: c.page}},
		}
		if got := documentTitle(c.jobName, doc, c.blocks); got != c.want {
			t.Errorf("%s: title = %q, want %q", c.name, got, c.want)
		}
	}
}
