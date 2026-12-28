package config

import (
	"testing"
)

func TestParse_RequiresOutput(t *testing.T) {
	_, err := Parse([]string{"--listen", ":1234"})
	if err == nil {
		t.Fatal("expected error when output is missing")
	}
}

func TestParse_Defaults(t *testing.T) {
	cfg, err := Parse([]string{"--output", "/tmp/out"})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if cfg.Listen != ":631" {
		t.Errorf("default listen = %q", cfg.Listen)
	}
	if cfg.PrinterName != "epubprinter" {
		t.Errorf("default printer name = %q", cfg.PrinterName)
	}
	if cfg.Verbose {
		t.Error("Verbose should default to false")
	}
}

func TestParse_ShorthandFlags(t *testing.T) {
	cfg, err := Parse([]string{"-l", ":9999", "-o", "/tmp/out", "-v", "--printer-name", "x"})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if cfg.Listen != ":9999" || cfg.Output != "/tmp/out" || !cfg.Verbose || cfg.PrinterName != "x" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestParse_UsageError(t *testing.T) {
	if _, err := Parse([]string{"--bogus"}); err == nil {
		t.Fatal("expected usage error")
	}
}
