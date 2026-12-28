package ipp

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jboverfelt/epubprinter/converter"
	"github.com/jboverfelt/epubprinter/epub"
)

// writeBook saves a book to the output directory and returns its path.
func (s *Server) writeBook(book *epub.Book, jobName string) (string, error) {
	// Browsers on Android name every job after themselves; the title says more.
	if converter.GenericTitle(jobName) {
		jobName = book.Title
	}
	name := cmp.Or(truncateName(sanitizeName(jobName)), "document")
	path := filepath.Join(s.OutputDir, fileName(name, ".epub"))
	return path, book.WriteFile(path)
}

// saveDocument keeps a copy of a received document, for troubleshooting.
func (s *Server) saveDocument(document []byte) {
	if s.SaveDir == "" {
		return
	}
	path := filepath.Join(s.SaveDir, fileName("document", ".pdf"))
	if err := os.WriteFile(path, document, 0o600); err != nil {
		s.Logger.Warn("failed to save the received document", "error", err)
	}
}

// fileName puts a timestamp before name, and a random ID after it to keep it
// unique.
func fileName(name, ext string) string {
	timestamp := time.Now().UTC().Format("2006-01-02T15-04-05Z")
	// The last characters of a UUID are random.
	id := uuid.New().String()
	return timestamp + "_" + name + "_" + id[len(id)-8:] + ext
}

// sanitizeName makes a name safe to use in file names and shell commands:
// letters, digits, dots, underscores and hyphens are kept, apostrophes are
// dropped, and each run of anything else becomes a single hyphen.
func sanitizeName(name string) string {
	var out strings.Builder
	gap := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == '.' || r == '_':
			if gap && out.Len() > 0 {
				out.WriteByte('-')
			}
			gap = false
			out.WriteRune(r)
		case r == '\'' || r == '’':
		default:
			gap = true
		}
	}
	return strings.Trim(out.String(), "-.")
}

// truncateName keeps file names within filesystem limits.
func truncateName(name string) string {
	const limit = 120 // bytes
	if len(name) <= limit {
		return name
	}
	return strings.TrimRight(strings.ToValidUTF8(name[:limit], ""), "-.")
}
