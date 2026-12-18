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
)

type params struct {
	oursPath   string
	theirsPath string
	manualPath string
	asOf       time.Time
	outputPath string
}

func main() {
	p := parseArgs()

	settings, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}

	// Check all three files so the operator can fix errors in one pass.
	ours, oursErr := ingest.ParseRecords(p.oursPath)
	theirs, theirsErr := ingest.ParseRecords(p.theirsPath)
	pins, manualErr := ingest.ParseManualEntries(p.manualPath)
	if err := errors.Join(oursErr, theirsErr, manualErr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result := engine.Reconcile(ours, theirs, pins, p.asOf, settings)

	// TODO: write result to p.outputPath as report JSON
	fmt.Fprintf(os.Stderr, "Matched %d, unmatched ours %d, unmatched theirs %d\n",
		len(result.Matches), len(result.UnmatchedOurs), len(result.UnmatchedTheirs))
}

func parseArgs() params {
	if len(os.Args) < 2 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "Usage: recon run --ours FILE --theirs FILE --manual FILE --as-of TIMESTAMP --output FILE")
		os.Exit(2)
	}

	var p params
	var asOfRaw string
	flags := flag.NewFlagSet("recon run", flag.ExitOnError)
	flags.StringVar(&p.oursPath, "ours", "", "Our transactions CSV")
	flags.StringVar(&p.theirsPath, "theirs", "", "Counterparty transactions CSV")
	flags.StringVar(&p.manualPath, "manual", "", "Manual matches CSV")
	flags.StringVar(&asOfRaw, "as-of", "", "Reconciliation cutoff in UTC")
	flags.StringVar(&p.outputPath, "output", "", "Report JSON file")
	flags.Parse(os.Args[2:])

	if p.oursPath == "" || p.theirsPath == "" || p.manualPath == "" || asOfRaw == "" || p.outputPath == "" {
		flags.Usage()
		os.Exit(2)
	}

	asOf, err := time.Parse(time.RFC3339Nano, asOfRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid --as-of: %v\n", err)
		os.Exit(2)
	}
	p.asOf = asOf

	return p
}
