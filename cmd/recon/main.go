package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/ingest"
)

type params struct {
	oursPath   string
	theirsPath string
	manualPath string
	asOf       string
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

	fmt.Fprintf(os.Stderr, "Loaded %d of ours, %d of theirs and %d manual pins.\n", len(ours), len(theirs), len(pins))
	fmt.Fprintf(os.Stderr, "Tolerances: amount %s, time %s. Reconciliation is not implemented yet.\n", settings.AmountTolerance, settings.TimeTolerance)
	os.Exit(1)
}

func parseArgs() params {
	if len(os.Args) < 2 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "Usage: recon run --ours FILE --theirs FILE --manual FILE --as-of TIMESTAMP --output FILE")
		os.Exit(2)
	}

	var params params
	flags := flag.NewFlagSet("recon run", flag.ExitOnError)
	flags.StringVar(&params.oursPath, "ours", "", "Our transactions CSV")
	flags.StringVar(&params.theirsPath, "theirs", "", "Counterparty transactions CSV")
	flags.StringVar(&params.manualPath, "manual", "", "Manual matches CSV")
	flags.StringVar(&params.asOf, "as-of", "", "Reconciliation cutoff in UTC")
	flags.StringVar(&params.outputPath, "output", "", "Report JSON file")
	flags.Parse(os.Args[2:])

	if params.oursPath == "" || params.theirsPath == "" || params.manualPath == "" || params.asOf == "" || params.outputPath == "" {
		flags.Usage()
		os.Exit(2)
	}

	return params
}
