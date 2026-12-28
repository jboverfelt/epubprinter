package epub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFile(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n rest of the image")
	book := &Book{Title: `Cats & <Dogs> "Quoted"`, Author: "A\x00 'Name'"}
	src, err := book.AddImage(png)
	if err != nil {
		t.Fatal(err)
	}
	book.AddChapter("One & two", `<p>Hello<br/></p><img src="`+src+`" alt=""/>`)
	book.AddChapter("Three", "<p>"+Escape("Bye\x0c")+"</p>")

	dir := t.TempDir()
	path := filepath.Join(dir, "book.epub")
	if err := book.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("temporary file left behind: %v", entries)
	}

	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	if first := r.File[0]; first.Name != "mimetype" || first.Method != zip.Store || first.Flags&8 != 0 {
		t.Errorf("mimetype entry is not first and plain: %+v", first.FileHeader)
	}
	files := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var content bytes.Buffer
		_, err = content.ReadFrom(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = content.String()

		if strings.HasSuffix(f.Name, "ml") || strings.HasSuffix(f.Name, ".opf") {
			decoder := xml.NewDecoder(bytes.NewReader(content.Bytes()))
			for {
				if _, err := decoder.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Errorf("%s is not well-formed: %v\n%s", f.Name, err, content.String())
					break
				}
			}
		}
	}

	for _, name := range []string{
		"META-INF/container.xml", "EPUB/package.opf", "EPUB/nav.xhtml",
		"EPUB/xhtml/section0001.xhtml", "EPUB/xhtml/section0002.xhtml", "EPUB/images/image1.png",
	} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	if files["EPUB/images/image1.png"] != string(png) {
		t.Error("image changed")
	}
}

func TestAddImage_Unsupported(t *testing.T) {
	if _, err := new(Book).AddImage([]byte("<svg/>")); err == nil {
		t.Error("expected an error")
	}
}
