// Package handler is the command-line entry point. It parses flags, calls the
// report use case and prints a run summary. It does not know how records are
// stored; that wiring lives in cmd/aggregator.
package handler

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"time"

	"flinter-test/internal/usecase"
)

// Exit codes returned by Run.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

type options struct {
	input   string
	output  string
	workers int
	top     int
}

// Run executes the aggregator with the given arguments (excluding the
// program name) and returns the process exit code.
func Run(ctx context.Context, reports *usecase.ReportUsecase, args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return ExitOK
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return ExitUsage
	}

	if err := run(ctx, reports, opts, stdout); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return ExitError
	}
	return ExitOK
}

func parseFlags(args []string, stderr io.Writer) (options, error) {
	var opts options
	fs := flag.NewFlagSet("aggregator", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.input, "input", "", "path to the input CSV file (required)")
	fs.StringVar(&opts.output, "output", "results", "directory for the result CSV files")
	fs.IntVar(&opts.workers, "workers", runtime.NumCPU(), "number of parallel parsing workers")
	fs.IntVar(&opts.top, "top", 10, "number of campaigns in each ranking")

	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	switch {
	case opts.input == "":
		return options{}, errors.New("--input is required")
	case opts.workers < 1:
		return options{}, errors.New("--workers must be at least 1")
	case opts.top < 1:
		return options{}, errors.New("--top must be at least 1")
	}
	return opts, nil
}

func run(ctx context.Context, reports *usecase.ReportUsecase, opts options, stdout io.Writer) error {
	started := time.Now()
	summary, err := reports.Generate(ctx, usecase.GenerateReportInput{
		Source:      opts.input,
		Destination: opts.output,
		Workers:     opts.workers,
		TopN:        opts.top,
	})
	if err != nil {
		return err
	}
	elapsed := time.Since(started)

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	fmt.Fprintf(stdout, "Processed %d rows (%d malformed, skipped) across %d campaigns in %s\n",
		summary.Rows, summary.Malformed, summary.Campaigns, elapsed.Round(time.Millisecond))
	fmt.Fprintf(stdout, "Workers: %d, Go runtime memory obtained from OS: %.1f MiB\n",
		opts.workers, float64(mem.Sys)/(1<<20))
	fmt.Fprintf(stdout, "Wrote %s.csv and %s.csv to %s\n",
		usecase.TopCTRReport, usecase.TopCPAReport, opts.output)
	return nil
}
