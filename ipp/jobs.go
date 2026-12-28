package ipp

import (
	"time"

	goipp "github.com/OpenPrinting/goipp"
	"github.com/jboverfelt/epubprinter/converter"
)

// Job states from RFC 8011.
const (
	jobProcessing = 5
	jobCompleted  = 9
)

// Jobs are converted before Print-Job returns, but Android's print service
// waits to see a job go from processing to completed, and reports an error if it
// never does. So a new job is listed as processing until its state is queried.
type pendingJob struct {
	id    int // 0 if there is none
	since time.Time
}

// Forget a job that no client asked about, so it isn't taken for a later one.
const pendingJobTTL = 30 * time.Second

func (s *Server) setPending(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = pendingJob{id: id, since: time.Now()}
}

// pendingID returns the ID of the job still to be seen processing, or 0.
func (s *Server) pendingID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.pending.since) > pendingJobTTL {
		return 0
	}
	return s.pending.id
}

// takePending reports whether id is the pending job, which then no longer is.
func (s *Server) takePending(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending.id != id || time.Since(s.pending.since) > pendingJobTTL {
		return false
	}
	s.pending = pendingJob{}
	return true
}

// supported reports whether the request is for a kind of document we print.
// Clients may leave the type out, or send the generic one.
func supported(request *goipp.Message) bool {
	switch stringAttribute(request, "document-format") {
	case "", pdfType, "application/octet-stream":
		return true
	}
	return false
}

func (s *Server) validateJob(request *goipp.Message) *goipp.Message {
	if !supported(request) {
		return newResponse(request.RequestID, goipp.StatusErrorDocumentFormatNotSupported)
	}
	return newResponse(request.RequestID, goipp.StatusOk)
}

func (s *Server) printJob(request *goipp.Message, document []byte) *goipp.Message {
	if !supported(request) {
		s.Logger.Warn("refused document", "format", stringAttribute(request, "document-format"))
		return newResponse(request.RequestID, goipp.StatusErrorDocumentFormatNotSupported)
	}
	name := stringAttribute(request, "job-name")
	s.saveDocument(document)

	book, err := converter.ConvertPDF(document, name)
	if err != nil {
		s.Logger.Error("conversion failed", "error", err, "job_name", name)
		return newResponse(request.RequestID, goipp.StatusErrorDocumentFormatError)
	}
	path, err := s.writeBook(book, name)
	if err != nil {
		s.Logger.Error("failed to write EPUB", "error", err)
		return newResponse(request.RequestID, goipp.StatusErrorInternal)
	}
	s.Logger.Info("job completed", "path", path, "job_name", name)

	id := int(time.Now().Unix())
	s.setPending(id)

	response := newResponse(request.RequestID, goipp.StatusOk)
	addJob(response, id, jobCompleted)
	response.Job.Add(goipp.MakeAttr("job-uri", goipp.TagURI, goipp.String(s.printerURI())))
	return response
}

// jobs lists the unfinished jobs.
func (s *Server) jobs(request *goipp.Message) *goipp.Message {
	response := newResponse(request.RequestID, goipp.StatusOk)
	if id := s.pendingID(); id != 0 {
		addJob(response, id, jobProcessing)
	}
	return response
}

func (s *Server) jobAttributes(request *goipp.Message) *goipp.Message {
	id, ok := attribute(request, "job-id").(goipp.Integer)
	if !ok {
		return newResponse(request.RequestID, goipp.StatusErrorBadRequest)
	}
	state := jobCompleted
	if s.takePending(int(id)) {
		state = jobProcessing
	}
	response := newResponse(request.RequestID, goipp.StatusOk)
	addJob(response, int(id), state)
	return response
}

func addJob(response *goipp.Message, id, state int) {
	reason := "job-completed-successfully"
	if state == jobProcessing {
		reason = "job-printing"
	}
	response.Job.Add(goipp.MakeAttr("job-id", goipp.TagInteger, goipp.Integer(id)))
	response.Job.Add(goipp.MakeAttr("job-state", goipp.TagEnum, goipp.Integer(state)))
	response.Job.Add(goipp.MakeAttr("job-state-reasons", goipp.TagKeyword, goipp.String(reason)))
}
