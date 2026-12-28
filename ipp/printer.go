package ipp

import (
	"strings"
	"time"

	goipp "github.com/OpenPrinting/goipp"
)

// Paper sizes, in hundredths of a millimetre.
var (
	letter = mediaSize(21590, 27940)
	a4     = mediaSize(21000, 29700)
)

func mediaSize(width, height int) goipp.Collection {
	return goipp.Collection{
		goipp.MakeAttribute("x-dimension", goipp.TagInteger, goipp.Integer(width)),
		goipp.MakeAttribute("y-dimension", goipp.TagInteger, goipp.Integer(height)),
	}
}

// printerAttributes describes the printer: what RFC 8011 requires, plus the
// paper and resolution details that phones expect.
func (s *Server) printerAttributes(request *goipp.Message) *goipp.Message {
	response := newResponse(request.RequestID, goipp.StatusOk)

	add := func(name string, tag goipp.Tag, first goipp.Value, rest ...goipp.Value) {
		response.Printer.Add(goipp.MakeAttr(name, tag, first, rest...))
	}
	text := func(name string, tag goipp.Tag, values ...string) {
		a := goipp.Attribute{Name: name}
		for _, v := range values {
			a.Values.Add(tag, goipp.String(v))
		}
		response.Printer.Add(a)
	}
	number := func(name string, tag goipp.Tag, value int) {
		add(name, tag, goipp.Integer(value))
	}

	uri := s.printerURI()
	text("printer-name", goipp.TagName, s.Name)
	text("printer-info", goipp.TagText, "EPUB Printer - converts print jobs to EPUB")
	text("printer-make-and-model", goipp.TagText, "EPUB Printer")
	text("printer-location", goipp.TagText, "Local")
	text("printer-uri", goipp.TagURI, uri)
	text("printer-uri-supported", goipp.TagURI, uri)
	text("uri-authentication-supported", goipp.TagKeyword, "none")
	text("uri-security-supported", goipp.TagKeyword, "none")
	text("printer-more-info", goipp.TagURI, "http"+strings.TrimPrefix(uri, "ipp"))

	number("printer-state", goipp.TagEnum, 3) // idle
	text("printer-state-reasons", goipp.TagKeyword, "none")
	add("printer-is-accepting-jobs", goipp.TagBoolean, goipp.Boolean(true))
	number("queued-job-count", goipp.TagInteger, 0)
	number("printer-up-time", goipp.TagInteger, max(1, int(time.Since(s.started).Seconds())))

	text("ipp-versions-supported", goipp.TagKeyword, "2.0", "2.1")
	add("operations-supported", goipp.TagEnum,
		goipp.Integer(goipp.OpPrintJob), goipp.Integer(goipp.OpValidateJob),
		goipp.Integer(goipp.OpGetJobAttributes), goipp.Integer(goipp.OpGetJobs),
		goipp.Integer(goipp.OpGetPrinterAttributes))
	text("charset-configured", goipp.TagCharset, "utf-8")
	text("charset-supported", goipp.TagCharset, "utf-8")
	text("natural-language-configured", goipp.TagLanguage, "en-us")
	text("generated-natural-language-supported", goipp.TagLanguage, "en-us")
	text("compression-supported", goipp.TagKeyword, "none")
	text("pdl-override-supported", goipp.TagKeyword, "not-attempted")
	text("document-format-supported", goipp.TagMimeType, pdfType)
	text("document-format-default", goipp.TagMimeType, pdfType)

	text("media-supported", goipp.TagKeyword, "na_letter_8.5x11in", "iso_a4_210x297mm")
	text("media-default", goipp.TagKeyword, "na_letter_8.5x11in")
	text("media-ready", goipp.TagKeyword, "na_letter_8.5x11in")
	add("media-size-supported", goipp.TagBeginCollection, letter, a4)
	mediaCol := goipp.Collection{goipp.MakeAttribute("media-size", goipp.TagBeginCollection, letter)}
	for _, side := range []string{"top", "bottom", "left", "right"} {
		mediaCol.Add(goipp.MakeAttribute("media-"+side+"-margin", goipp.TagInteger, goipp.Integer(0)))
		number("media-"+side+"-margin-supported", goipp.TagInteger, 0)
	}
	add("media-col-default", goipp.TagBeginCollection, mediaCol)
	add("media-col-ready", goipp.TagBeginCollection, mediaCol)

	resolution := goipp.Resolution{Xres: 300, Yres: 300, Units: goipp.UnitsDpi}
	add("printer-resolution-supported", goipp.TagResolution, resolution)
	add("printer-resolution-default", goipp.TagResolution, resolution)
	add("color-supported", goipp.TagBoolean, goipp.Boolean(true))
	text("print-color-mode-supported", goipp.TagKeyword, "color", "monochrome")
	text("print-color-mode-default", goipp.TagKeyword, "color")
	add("copies-supported", goipp.TagRange, goipp.Range{Lower: 1, Upper: 99})
	number("copies-default", goipp.TagInteger, 1)
	text("sides-supported", goipp.TagKeyword, "one-sided", "two-sided-long-edge")
	text("sides-default", goipp.TagKeyword, "one-sided")

	return response
}
