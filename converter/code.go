package converter

import (
	"math"
	"strings"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	gofastpdf "github.com/go-fast-docs/go-fast-pdf"
)

// markCode turns paragraphs set entirely in a monospaced font into code blocks,
// restoring their line breaks and indentation. A PDF has no notion of code, so
// this looks at the lines the paragraphs were made from.
func markCode(data []byte, blocks []block) error {
	file, err := (&gofastpdf.Extractor{}).OpenBytes(data, nil)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	type paragraph struct {
		page int
		text string
	}
	code := map[paragraph]string{}
	for number := 1; number <= file.NumPages(); number++ {
		page, err := file.Page(number)
		if err != nil {
			return err
		}
		part, err := page.Part()
		if err != nil {
			return err
		}
		lines, err := page.Lines()
		if err != nil {
			return err
		}
		byBlock := map[int][]gofastpdf.Line{}
		for _, line := range lines {
			byBlock[line.Block] = append(byBlock[line.Block], line)
		}
		for i, lines := range byBlock {
			if i >= 0 && i < len(part.Blocks) && monospaced(lines) {
				code[paragraph{number, part.Blocks[i].Text}] = codeText(lines)
			}
		}
	}

	for i := range blocks {
		b := &blocks[i]
		if text, ok := code[paragraph{b.page, b.Text}]; ok && b.Kind == gofastcore.KindParagraph {
			b.Kind, b.Text, b.Spans = gofastcore.KindCode, text, nil
		}
	}
	return nil
}

func monospaced(lines []gofastpdf.Line) bool {
	for _, line := range lines {
		font := strings.ToLower(line.Font)
		if !strings.Contains(font, "mono") && !strings.Contains(font, "courier") {
			return false
		}
	}
	return true
}

// codeText joins lines of code, indenting each by how far it starts from the
// leftmost one. Characters of a monospaced font are 0.6 of its size wide.
//
// The box of a line includes leading spaces that its text does not, so the
// position of the first word is what shows the indentation.
func codeText(lines []gofastpdf.Line) string {
	start := func(line gofastpdf.Line) float64 {
		if len(line.Words) == 0 {
			return line.BBox.X0
		}
		return line.Words[0].BBox.X0
	}
	left := math.Inf(1)
	for _, line := range lines {
		left = math.Min(left, start(line))
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		indent := int(math.Round((start(line) - left) / (0.6 * line.Size)))
		out[i] = strings.Repeat(" ", max(0, indent)) + strings.TrimLeft(line.Text, " ")
	}
	return strings.Join(out, "\n")
}
