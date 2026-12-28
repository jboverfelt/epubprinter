// Command epubprinter is a network printer that saves what is printed to it as
// EPUB books.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jboverfelt/epubprinter/config"
	"github.com/jboverfelt/epubprinter/ipp"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "epubprinter:", err)
		os.Exit(1)
	}
}

// run serves the printer until it is interrupted.
func run(args []string) error {
	cfg, err := config.Parse(args)
	if err != nil {
		return err
	}

	level := slog.LevelInfo
	if cfg.Verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	if err := os.MkdirAll(cfg.Output, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if cfg.SaveInput != "" {
		if err := os.MkdirAll(cfg.SaveInput, 0o700); err != nil {
			return fmt.Errorf("create input directory: %w", err)
		}
	}

	server := &http.Server{
		Addr: cfg.Listen,
		Handler: ipp.NewServer(ipp.Options{
			Name:      cfg.PrinterName,
			Listen:    cfg.Listen,
			OutputDir: cfg.Output,
			SaveDir:   cfg.SaveInput,
			Logger:    logger,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	failed := make(chan error, 1)
	go func() {
		logger.Info("starting IPP server", "listen", cfg.Listen, "output", cfg.Output, "printer", cfg.PrinterName)
		failed <- server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}
