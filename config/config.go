package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

// Config holds the settings given on the command line.
type Config struct {
	Listen      string
	Output      string
	PrinterName string
	Verbose     bool
	SaveInput   string
}

// Parse reads the settings from command line arguments.
func Parse(args []string) (*Config, error) {
	fs := flag.NewFlagSet("epubprinter", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\nOptions:\n", os.Args[0])
		fs.PrintDefaults()
	}

	cfg := &Config{}
	fs.StringVar(&cfg.Listen, "listen", ":631", "Address to listen on")
	fs.StringVar(&cfg.Listen, "l", ":631", "Address to listen on (shorthand)")
	fs.StringVar(&cfg.Output, "output", "", "Output directory for EPUB files (required)")
	fs.StringVar(&cfg.Output, "o", "", "Output directory for EPUB files (shorthand)")
	fs.StringVar(&cfg.PrinterName, "printer-name", "epubprinter", "Name of the IPP printer")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Enable verbose logging")
	fs.BoolVar(&cfg.Verbose, "v", false, "Enable verbose logging (shorthand)")
	fs.StringVar(&cfg.SaveInput, "save-input", "", "Also save received documents to this directory, for troubleshooting")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	if cfg.Output == "" {
		fs.Usage()
		return nil, errors.New("output directory is required")
	}

	return cfg, nil
}
