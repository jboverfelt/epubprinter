// Package epub writes simple EPUB 3 books: a title, an author, chapters of
// XHTML and the images they use.
package epub

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
	"uuid"
)

// Book is an EPUB under construction.
type Book struct {
	Title    string
	Author   string
	Chapters []Chapter
	images   []image
}

// Chapter is one section of a book.
type Chapter struct {
	Title string
	Body  string // well-formed XHTML, the content of <body>; see Escape
}

type image struct {
	Name      string
	MediaType string
	data      []byte
}

// AddChapter appends a chapter.
func (b *Book) AddChapter(title, body string) {
	b.Chapters = append(b.Chapters, Chapter{Title: title, Body: body})
}

// AddImage adds a JPEG or PNG and returns the address chapters use to show it.
func (b *Book) AddImage(data []byte) (src string, err error) {
	mediaType := http.DetectContentType(data)
	extensions := map[string]string{"image/jpeg": ".jpg", "image/png": ".png"}
	ext, ok := extensions[mediaType]
	if !ok {
		return "", fmt.Errorf("unsupported image type %s", mediaType)
	}
	name := fmt.Sprintf("image%d%s", len(b.images)+1, ext)
	b.images = append(b.images, image{Name: name, MediaType: mediaType, data: data})
	return "../images/" + name, nil
}

// WriteFile saves the book. The file appears under its name only once it is
// complete, so a library scanning the directory never sees part of a book.
func (b *Book) WriteFile(path string) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".epub-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()

	if err := b.write(f); err != nil {
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (b *Book) write(w io.Writer) error {
	z := zip.NewWriter(w)

	// The mimetype entry must come first, uncompressed and with its size in
	// the header, so that readers can identify the file.
	const mimetype = "application/epub+zip"
	entry, err := z.CreateRaw(&zip.FileHeader{
		Name:               "mimetype",
		Method:             zip.Store,
		CRC32:              crc32.ChecksumIEEE([]byte(mimetype)),
		CompressedSize64:   uint64(len(mimetype)),
		UncompressedSize64: uint64(len(mimetype)),
	})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(entry, mimetype); err != nil {
		return err
	}

	data := struct {
		*Book
		ID       string
		Modified string
		Images   []image
	}{b, uuid.New().String(), time.Now().UTC().Format(time.RFC3339), b.images}

	render := func(name, templateName string, data any) error {
		entry, err := z.Create(name)
		if err != nil {
			return err
		}
		return templates.ExecuteTemplate(entry, templateName, data)
	}

	if err := render("META-INF/container.xml", "container", nil); err != nil {
		return err
	}
	if err := render("EPUB/package.opf", "package", data); err != nil {
		return err
	}
	if err := render("EPUB/nav.xhtml", "nav", data); err != nil {
		return err
	}
	for i, chapter := range b.Chapters {
		name := fmt.Sprintf("EPUB/xhtml/section%04d.xhtml", i+1)
		if err := render(name, "chapter", chapter); err != nil {
			return err
		}
	}
	for _, img := range b.images {
		entry, err := z.Create("EPUB/images/" + img.Name)
		if err != nil {
			return err
		}
		if _, err := entry.Write(img.data); err != nil {
			return err
		}
	}
	return z.Close()
}

// Escape makes a string safe to place in XML, as text or as the value of an
// attribute. Characters that XML does not allow become U+FFFD.
func Escape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // writing to a Builder cannot fail
	return b.String()
}

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"text": Escape,
	"inc":  func(i int) int { return i + 1 },
}).Parse(`
{{- define "container" -}}
<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="EPUB/package.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
{{end}}

{{- define "package" -}}
<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">urn:uuid:{{.ID}}</dc:identifier>
    <dc:title>{{text .Title}}</dc:title>
    <dc:creator>{{text .Author}}</dc:creator>
    <dc:language>en</dc:language>
    <meta property="dcterms:modified">{{.Modified}}</meta>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    {{- range $i, $c := .Chapters}}
    <item id="section{{inc $i}}" href="xhtml/section{{printf "%04d" (inc $i)}}.xhtml" media-type="application/xhtml+xml"/>
    {{- end}}
    {{- range $i, $img := .Images}}
    <item id="image{{inc $i}}" href="images/{{$img.Name}}" media-type="{{$img.MediaType}}"/>
    {{- end}}
  </manifest>
  <spine>
    {{- range $i, $c := .Chapters}}
    <itemref idref="section{{inc $i}}"/>
    {{- end}}
  </spine>
</package>
{{end}}

{{- define "nav" -}}
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
<head><title>{{text .Title}}</title></head>
<body>
<nav epub:type="toc">
<ol>
{{- range $i, $c := .Chapters}}
<li><a href="xhtml/section{{printf "%04d" (inc $i)}}.xhtml">{{text $c.Title}}</a></li>
{{- end}}
</ol>
</nav>
</body>
</html>
{{end}}

{{- define "chapter" -}}
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml">
<head><title>{{text .Title}}</title></head>
<body>
{{.Body}}
</body>
</html>
{{end}}`))
