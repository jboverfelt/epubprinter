package ipp

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	goipp "github.com/OpenPrinting/goipp"
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	out := t.TempDir()
	return NewServer(Options{Name: "testprinter", OutputDir: out, Logger: slog.New(slog.DiscardHandler)}), out
}

func buildIPPRequest(t *testing.T, op goipp.Op, attrs []goipp.Attribute, payload []byte) []byte {
	t.Helper()
	req := goipp.NewRequest(goipp.DefaultVersion, op, 1)
	for _, a := range attrs {
		req.Operation.Add(a)
	}
	payload2, err := req.EncodeBytes()
	if err != nil {
		t.Fatalf("encode IPP request: %v", err)
	}
	body := make([]byte, 0, len(payload2)+len(payload))
	body = append(body, payload2...)
	body = append(body, payload...)
	return body
}

func decodeResponseStatus(t *testing.T, body []byte) goipp.Status {
	t.Helper()
	msg := &goipp.Message{}
	if err := msg.Decode(bytes.NewReader(body)); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return goipp.Status(msg.Code)
}

func TestPrintJob_PDF(t *testing.T) {
	server, out := newTestServer(t)
	document, err := os.ReadFile(filepath.Join("..", "testdata", "sample.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	body := buildIPPRequest(t, goipp.OpPrintJob, []goipp.Attribute{
		goipp.MakeAttr("job-name", goipp.TagName, goipp.String("Test Page")),
		goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("application/pdf")),
	}, document)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/ipp")
	server.ServeHTTP(rec, req)

	if status := decodeResponseStatus(t, rec.Body.Bytes()); status != goipp.StatusOk {
		t.Fatalf("expected StatusOk, got %s", status)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !strings.Contains(entries[0].Name(), "_Test-Page_") || !strings.HasSuffix(entries[0].Name(), ".epub") {
		t.Fatalf("unexpected output: %v", entries)
	}
}

func TestPrintJob_UnsupportedFormat(t *testing.T) {
	server, _ := newTestServer(t)
	body := buildIPPRequest(t, goipp.OpPrintJob, []goipp.Attribute{
		goipp.MakeAttr("job-name", goipp.TagName, goipp.String("x")),
		goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("image/png")),
	}, []byte("fake"))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/ipp")
	server.ServeHTTP(rec, req)

	status := decodeResponseStatus(t, rec.Body.Bytes())
	if status != goipp.StatusErrorDocumentFormatNotSupported {
		t.Fatalf("expected document-format-not-supported, got %s", status)
	}
}

func TestGetPrinterAttributes(t *testing.T) {
	server, _ := newTestServer(t)
	body := buildIPPRequest(t, goipp.OpGetPrinterAttributes, nil, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/ipp")
	server.ServeHTTP(rec, req)

	status := decodeResponseStatus(t, rec.Body.Bytes())
	if status != goipp.StatusOk {
		t.Fatalf("expected StatusOk, got %s", status)
	}
}

func TestBadContentType(t *testing.T) {
	server, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", strings.NewReader("nope"))
	req.Header.Set("Content-Type", "text/html")
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415, got %d", rec.Code)
	}
}

func TestNonPOST(t *testing.T) {
	server, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ipp/print", nil)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestPrintJob_ValidateJob(t *testing.T) {
	server, _ := newTestServer(t)

	// A PDF should be accepted.
	body := buildIPPRequest(t, goipp.OpValidateJob, []goipp.Attribute{
		goipp.MakeAttr("job-name", goipp.TagName, goipp.String("Test")),
		goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("application/pdf")),
	}, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/ipp")
	server.ServeHTTP(rec, req)

	status := decodeResponseStatus(t, rec.Body.Bytes())
	if status != goipp.StatusOk {
		t.Fatalf("expected StatusOk, got %s", status)
	}
}

func TestPrintJob_ValidateJob_UnsupportedFormat(t *testing.T) {
	server, _ := newTestServer(t)

	body := buildIPPRequest(t, goipp.OpValidateJob, []goipp.Attribute{
		goipp.MakeAttr("job-name", goipp.TagName, goipp.String("Test")),
		goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("image/png")),
	}, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/ipp")
	server.ServeHTTP(rec, req)

	status := decodeResponseStatus(t, rec.Body.Bytes())
	if status != goipp.StatusErrorDocumentFormatNotSupported {
		t.Fatalf("expected document-format-not-supported, got %s", status)
	}
}

func TestResponseUsesRequestVersion(t *testing.T) {
	server, _ := newTestServer(t)
	ts := httptest.NewServer(server)
	defer ts.Close()

	request := goipp.NewRequest(goipp.MakeVersion(1, 1), goipp.OpGetPrinterAttributes, 1)
	payload, err := request.EncodeBytes()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(ts.URL, "application/ipp", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	var response goipp.Message
	if err := response.Decode(resp.Body); err != nil {
		t.Fatal(err)
	}
	if response.Version != request.Version {
		t.Errorf("version = %v, want %v", response.Version, request.Version)
	}
}
