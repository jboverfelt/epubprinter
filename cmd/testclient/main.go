package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	goipp "github.com/OpenPrinting/goipp"
)

// The test client sends a PDF to the server as a print job.
func main() {
	printerURL := os.Getenv("EPUBPRINTER_URL")
	if printerURL == "" {
		printerURL = "http://localhost:631/ipp/print"
	}

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file.pdf>\n", os.Args[0])
		os.Exit(2)
	}

	// Read the PDF to print
	document, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read input file: %v\n", err)
		os.Exit(1)
	}

	// Build IPP Print-Job request
	req := goipp.NewRequest(goipp.DefaultVersion, goipp.OpPrintJob, 1)
	req.Operation.Add(goipp.MakeAttr("attributes-charset", goipp.TagCharset, goipp.String("utf-8")))
	req.Operation.Add(goipp.MakeAttr("attributes-natural-language", goipp.TagLanguage, goipp.String("en-US")))
	req.Operation.Add(goipp.MakeAttr("printer-uri", goipp.TagURI, goipp.String(printerURL)))
	req.Operation.Add(goipp.MakeAttr("requesting-user-name", goipp.TagName, goipp.String("testuser")))
	req.Operation.Add(goipp.MakeAttr("job-name", goipp.TagName, goipp.String(filepath.Base(os.Args[1]))))
	req.Operation.Add(goipp.MakeAttr("document-format", goipp.TagMimeType, goipp.String("application/pdf")))

	payload, err := req.EncodeBytes()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode IPP request: %v\n", err)
		os.Exit(1)
	}

	// Combine IPP message + document data
	body := io.MultiReader(bytes.NewBuffer(payload), bytes.NewReader(document))

	httpReq, err := http.NewRequest(http.MethodPost, printerURL, body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create HTTP request: %v\n", err)
		os.Exit(1)
	}

	httpReq.Header.Set("Content-Type", "application/ipp")
	httpReq.Header.Set("Accept", "application/ipp")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "HTTP request failed: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read response: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("HTTP Status: %s\n", resp.Status)

	// Decode IPP response
	rsp := &goipp.Message{}
	if err := rsp.Decode(bytes.NewReader(respBody)); err != nil {
		fmt.Fprintf(os.Stderr, "failed to decode IPP response: %v\n", err)
		os.Exit(1)
	}

	status := goipp.Status(rsp.Code)
	fmt.Printf("IPP Status: %s (0x%04x)\n", status.String(), uint16(rsp.Code))

	if status == goipp.StatusOk {
		fmt.Println("SUCCESS: Print job accepted")
	} else {
		fmt.Println("FAILURE: Print job rejected")
	}
}
