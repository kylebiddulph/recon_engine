package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/engine"
	"github.com/kylebiddulph/recon_engine/internal/ingest"
	"github.com/kylebiddulph/recon_engine/internal/report"
)

type params struct {
	oursPath     string
	theirsPath   string
	manualPath   string
	asOf         time.Time
	originalAsOf string
	outputPath   string
}

func main() {
	args := parseArgs()

	settings, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}

	// Check all three files so the operator can fix errors in one pass.
	ours, oursErr := ingest.ParseRecords(args.oursPath)
	theirs, theirsErr := ingest.ParseRecords(args.theirsPath)
	pins, manualErr := ingest.ParseManualEntries(args.manualPath)
	if err := errors.Join(oursErr, theirsErr, manualErr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result := engine.Reconcile(ours, theirs, pins, args.asOf, settings)

	if err := report.GenerateReport(result, args.originalAsOf, args.outputPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseArgs() params {
	if len(os.Args) < 2 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "Usage: recon run --ours FILE --theirs FILE --manual FILE --as-of TIMESTAMP --output FILE")
		os.Exit(2)
	}

	var args params
	flags := flag.NewFlagSet("recon run", flag.ExitOnError)
	flags.StringVar(&args.oursPath, "ours", "", "Our transactions CSV")
	flags.StringVar(&args.theirsPath, "theirs", "", "Counterparty transactions CSV")
	flags.StringVar(&args.manualPath, "manual", "", "Manual matches CSV")
	flags.StringVar(&args.originalAsOf, "as-of", "", "Reconciliation cutoff in UTC")
	flags.StringVar(&args.outputPath, "output", "", "Report JSON file")
	flags.Parse(os.Args[2:])

	if flags.NArg() != 0 || args.oursPath == "" || args.theirsPath == "" || args.manualPath == "" || args.originalAsOf == "" || args.outputPath == "" {
		flags.Usage()
		os.Exit(2)
	}

	asOf, err := time.Parse(time.RFC3339Nano, args.originalAsOf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid --as-of: %v\n", err)
		os.Exit(2)
	}
	args.asOf = asOf

	return args
}
