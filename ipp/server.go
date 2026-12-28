// Package ipp is a minimal IPP printer that saves what it prints as EPUB books.
// It implements just enough of RFC 8011 for Firefox and Android to print to it.
package ipp

import (
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"sync"
	"time"

	goipp "github.com/OpenPrinting/goipp"
)

const (
	contentType = "application/ipp"
	pdfType     = "application/pdf"

	// A print job larger than this is refused.
	maxRequestBytes = 100 << 20
)

// Options configures a Server.
type Options struct {
	Name      string // the printer's name
	Listen    string // the address the server listens on, to build the printer's URI
	OutputDir string // where books are written
	SaveDir   string // where to keep received documents; empty to discard them
	Logger    *slog.Logger
}

// Server is an http.Handler serving one printer.
type Server struct {
	Options
	started time.Time

	mu      sync.Mutex
	pending pendingJob
}

// NewServer returns a printer configured by options.
func NewServer(options Options) *Server {
	return &Server{Options: options, started: time.Now()}
}

// printerURI is the address clients are told to print to.
func (s *Server) printerURI() string {
	host, port, err := net.SplitHostPort(s.Listen)
	if err != nil {
		host, port = "", "631"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "ipp://" + net.JoinHostPort(host, port) + "/ipp/print"
}

// ServeHTTP decodes an IPP request and answers it.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != contentType {
		http.Error(w, "expected "+contentType, http.StatusUnsupportedMediaType)
		return
	}

	// The IPP message is followed by the document to print, if any.
	body := http.MaxBytesReader(w, r.Body, maxRequestBytes)
	var request goipp.Message
	if err := request.Decode(body); err != nil {
		s.Logger.Error("failed to decode IPP request", "error", err)
		s.write(w, newResponse(0, goipp.StatusErrorBadRequest))
		return
	}
	document, err := io.ReadAll(body)
	if err != nil {
		s.Logger.Error("failed to read document", "error", err)
		s.write(w, newResponse(request.RequestID, goipp.StatusErrorBadRequest))
		return
	}

	response := s.handle(&request, document)
	response.Version = request.Version // answer in the version the client speaks
	s.write(w, response)
}

// handle carries out an IPP operation and returns the response to it.
func (s *Server) handle(request *goipp.Message, document []byte) *goipp.Message {
	operation := goipp.Op(request.Code)
	s.Logger.Info("received IPP request", "operation", operation, "bytes", len(document))

	switch operation {
	case goipp.OpPrintJob:
		return s.printJob(request, document)
	case goipp.OpValidateJob:
		return s.validateJob(request)
	case goipp.OpGetPrinterAttributes:
		return s.printerAttributes(request)
	case goipp.OpGetJobs:
		return s.jobs(request)
	case goipp.OpGetJobAttributes:
		return s.jobAttributes(request)
	default:
		s.Logger.Warn("unsupported operation", "operation", operation)
		return newResponse(request.RequestID, goipp.StatusErrorOperationNotSupported)
	}
}

// newResponse returns a response with the attributes that all must have.
func newResponse(requestID uint32, status goipp.Status) *goipp.Message {
	response := goipp.NewResponse(goipp.DefaultVersion, status, requestID)
	response.Operation.Add(goipp.MakeAttr("attributes-charset", goipp.TagCharset, goipp.String("utf-8")))
	response.Operation.Add(goipp.MakeAttr("attributes-natural-language", goipp.TagLanguage, goipp.String("en-us")))
	return response
}

func (s *Server) write(w http.ResponseWriter, response *goipp.Message) {
	w.Header().Set("Content-Type", contentType)
	if err := response.Encode(w); err != nil {
		s.Logger.Error("failed to send IPP response", "error", err)
	}
}

// attribute returns the first value of a request's operation attribute, or nil.
func attribute(request *goipp.Message, name string) goipp.Value {
	for _, a := range request.Operation {
		if a.Name == name && len(a.Values) > 0 {
			return a.Values[0].V
		}
	}
	return nil
}

func stringAttribute(request *goipp.Message, name string) string {
	if v := attribute(request, name); v != nil {
		return v.String()
	}
	return ""
}
