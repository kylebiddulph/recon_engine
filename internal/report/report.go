package report

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/model"
	"github.com/shopspring/decimal"
)

// GenerateReport writes JSON to outputPath, preserving result order and the
// original cutoff text in originalAsOf. To avoid reporting success on a failed
// write, it prints the summary and path to stdout only after the write succeeds.
// If printing fails, it returns an error but the report remains on disk.
func GenerateReport(result model.Result, originalAsOf, outputPath string) error {
	document := buildReport(result, originalAsOf)
	if err := writeJSONReport(document, outputPath); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	return printSummary(document.Summary, outputPath)
}

func buildReport(result model.Result, originalAsOf string) report {
	matches, matchCounts := buildMatches(result.Matches)
	unmatchedOurs := buildUnmatchedRecords(result.UnmatchedOurs)
	unmatchedTheirs := buildUnmatchedRecords(result.UnmatchedTheirs)

	counts := summary{
		MatchedManual:    matchCounts[model.MatchManual],
		MatchedExact:     matchCounts[model.MatchExact],
		MatchedRuleBased: matchCounts[model.MatchRuleBased],
		UnmatchedOurs:    len(unmatchedOurs),
		UnmatchedTheirs:  len(unmatchedTheirs),
	}

	return report{
		AsOf:            originalAsOf,
		Summary:         counts,
		Matches:         matches,
		UnmatchedOurs:   unmatchedOurs,
		UnmatchedTheirs: unmatchedTheirs,
	}
}

func buildMatches(records []model.Match) ([]match, map[model.MatchKind]int) {
	matches := make([]match, len(records))
	counts := make(map[model.MatchKind]int)
	for index := range records {
		current := &records[index]
		counts[current.Kind]++
		amountDiff := current.Ours.Amount.Sub(current.Theirs.Amount)
		timeDiff := current.Ours.Timestamp.Sub(current.Theirs.Timestamp)
		matches[index] = match{
			Kind:                 current.Kind,
			OursID:               current.Ours.ID,
			TheirsID:             current.Theirs.ID,
			AmountDiff:           amountDiff.StringFixed(2),
			TimestampDiffSeconds: formatSeconds(timeDiff),
		}
	}

	return matches, counts
}

func formatSeconds(duration time.Duration) string {
	// The -9 converts nanoseconds to seconds; StringFixed keeps three decimal places.
	return decimal.New(duration.Nanoseconds(), -9).StringFixed(3)
}

func buildUnmatchedRecords(records []model.Record) []unmatchedRecord {
	unmatched := make([]unmatchedRecord, len(records))
	for index := range records {
		record := &records[index]
		unmatched[index] = unmatchedRecord{
			ID:        record.ID,
			Amount:    record.Amount.StringFixed(2),
			Timestamp: record.OriginalTimestamp,
		}
		if extended := record.Extended; extended != nil {
			unmatched[index].extendedFields = &extendedFields{
				Currency:      extended.Currency,
				Quantity:      extended.Quantity,
				PricePerShare: extended.PricePerShare.StringFixed(2),
				FXRate:        extended.FXRate.StringFixed(6),
				PartyEmail:    extended.PartyEmail,
			}
		}
	}

	return unmatched
}

func writeJSONReport(document report, outputPath string) error {
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, data, 0600)
}

func printSummary(counts summary, outputPath string) error {
	_, err := fmt.Printf(`Matched manual:     %d
Matched exact:      %d
Matched rule-based: %d
Matched fuzzy:      %d
Unmatched ours:     %d
Unmatched theirs:   %d
Report: %s
`, counts.MatchedManual, counts.MatchedExact, counts.MatchedRuleBased, counts.MatchedFuzzy,
		counts.UnmatchedOurs, counts.UnmatchedTheirs, outputPath)
	return err
}
