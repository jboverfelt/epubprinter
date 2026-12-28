package ipp

import (
	"testing"
)

func TestPrinterURI(t *testing.T) {
	s := &Server{Options: Options{Listen: ":631"}}
	if got := s.printerURI(); got != "ipp://localhost:631/ipp/print" {
		t.Errorf("got %q", got)
	}

	s = &Server{Options: Options{Listen: "192.168.1.50:631"}}
	if got := s.printerURI(); got != "ipp://192.168.1.50:631/ipp/print" {
		t.Errorf("got %q", got)
	}

	s = &Server{Options: Options{Listen: "0.0.0.0:631"}}
	if got := s.printerURI(); got != "ipp://localhost:631/ipp/print" {
		t.Errorf("got %q", got)
	}

	s = &Server{Options: Options{Listen: "[::1]:631"}}
	if got := s.printerURI(); got != "ipp://[::1]:631/ipp/print" {
		t.Errorf("got %q", got)
	}
}
