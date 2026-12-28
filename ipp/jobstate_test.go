package ipp

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	goipp "github.com/OpenPrinting/goipp"
)

// Android lists jobs, then expects to see the new one processing and then
// completed.
func TestPrintedJobIsSeenProcessingThenCompleted(t *testing.T) {
	s := NewServer(Options{OutputDir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)})

	document, err := os.ReadFile("../testdata/sample.pdf")
	if err != nil {
		t.Fatal(err)
	}

	send := func(op goipp.Op, jobID int, document string) *goipp.Message {
		req := goipp.NewRequest(goipp.DefaultVersion, op, 1)
		req.Operation.Add(goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("application/pdf")))
		if jobID != 0 {
			req.Operation.Add(goipp.MakeAttr("job-id", goipp.TagInteger, goipp.Integer(jobID)))
		}
		body, err := req.EncodeBytes()
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodPost, "/ipp/print", bytes.NewReader(append(body, document...)))
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		resp := &goipp.Message{}
		if err := resp.Decode(w.Body); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	value := func(m *goipp.Message, name string) int {
		for _, a := range m.Job {
			if a.Name == name {
				return int(a.Values[0].V.(goipp.Integer))
			}
		}
		return 0
	}

	if got := value(send(goipp.OpGetJobs, 0, ""), "job-id"); got != 0 {
		t.Fatalf("expected no jobs, got %d", got)
	}
	id := value(send(goipp.OpPrintJob, 0, string(document)), "job-id")
	if got := value(send(goipp.OpGetJobs, 0, ""), "job-id"); got != id {
		t.Fatalf("Get-Jobs: got job %d, want %d", got, id)
	}
	for _, want := range []int{5, 9} {
		if got := value(send(goipp.OpGetJobAttributes, id, ""), "job-state"); got != want {
			t.Errorf("job-state = %d, want %d", got, want)
		}
	}
	if got := value(send(goipp.OpGetJobs, 0, ""), "job-id"); got != 0 {
		t.Errorf("finished job still listed: %d", got)
	}
}
