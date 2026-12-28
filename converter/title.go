package converter

import (
	"cmp"
	"math"
	"regexp"
	"strings"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// GenericTitle reports whether a title says nothing about the document. Android
// names every job printed from a browser after the browser.
func GenericTitle(title string) bool {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "", "document", "untitled", "firefox", "mozilla firefox":
		return true
	}
	return false
}

// documentTitle picks a title for a book: the print job's name if it says
// something, else the best that the document offers.
func documentTitle(jobName string, doc *gofastcore.Document, blocks []block) string {
	if !GenericTitle(jobName) {
		return jobName
	}
	found := doc.Metadata.Title
	if GenericTitle(found) {
		found = cmp.Or(runningTitle(doc), largestHeading(blocks))
	}
	return cmp.Or(found, jobName, "PDF Document")
}

// Browsers print the page title and address at the top or bottom of each page.
var titleAndAddress = regexp.MustCompile(`^(.*\S)\s+https?://`)

func runningTitle(doc *gofastcore.Document) string {
	for _, b := range doc.AllBlocks() {
		if !b.Kind.Furniture() {
			continue
		}
		if m := titleAndAddress.FindStringSubmatch(b.Text); m != nil {
			return m[1]
		}
	}
	return ""
}

func largestHeading(blocks []block) string {
	title, level := "", uint8(math.MaxUint8)
	for _, b := range blocks {
		if b.Kind == gofastcore.KindHeading && b.Level < level {
			title, level = b.Text, b.Level
		}
	}
	return title
}

// A name is two to five capitalized words or initials.
const personName = `\p{Lu}[\p{L}'’-]*\.?(?:\s+(?:(?:van|von|de|da|del|la|le)\s+)?\p{Lu}[\p{L}'’-]*\.?){1,4}`

// Matches "By Name" and "a newsletter by Name", followed by nothing or by
// punctuation that sets off a date or the like.
var bylinePattern = regexp.MustCompile(`^(?:(?:(?i:written|posted)\s+)?(?i:by)|[Aa]n?\s+\p{Ll}+\s+by)\s+(` +
	personName + `)\s*(?:$|[|·•,—–(]|-\s|on\s)`)

// byline looks for the author's name among the first blocks of a document.
func byline(blocks []block) string {
	for _, b := range blocks[:min(len(blocks), 12)] {
		if m := bylinePattern.FindStringSubmatch(b.Text); m != nil {
			return m[1]
		}
	}
	return ""
}
