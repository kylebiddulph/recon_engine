package engine

import (
	"cmp"
	"slices"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// A matchingStrategy returns only the pairs it found and leaves unmatched
// records in input order for the next strategy.
type matchingStrategy interface {
	match(ours, theirs []model.Record) model.Result
}

// Reconcile matches records at or before asOf. It applies manual pins first,
// then exact matches, so a match within tolerance cannot displace either.
// Pins must reference existing records without reusing IDs on either side.
//
// Exact matches require equal amounts at the same instant. Rule-based matches
// allow differences up to and including the configured tolerances. Both tiers
// check required fields when both records are extended.
//
// Input order breaks ties: the first available candidate wins. Only completed
// matches are sorted by our ID within each tier, and unmatched records by ID.
func Reconcile(ours, theirs []model.Record, pins []model.ManualPin, asOf time.Time, settings config.Config) model.Result {
	unmatchedOurs := recordsAsOf(ours, asOf)
	unmatchedTheirs := recordsAsOf(theirs, asOf)

	strategies := []matchingStrategy{
		manualMatcher{pins: pins},
		exactMatcher{requiredMatches: settings.RequiredMatches},
		ruleBasedMatcher{settings: settings},
	}

	var matches []model.Match
	for _, strategy := range strategies {
		result := strategy.match(unmatchedOurs, unmatchedTheirs)
		slices.SortFunc(result.Matches, func(left, right model.Match) int {
			return cmp.Compare(left.Ours.ID, right.Ours.ID)
		})
		matches = append(matches, result.Matches...)

		unmatchedOurs = result.UnmatchedOurs
		unmatchedTheirs = result.UnmatchedTheirs
	}

	slices.SortFunc(unmatchedOurs, compareRecordID)
	slices.SortFunc(unmatchedTheirs, compareRecordID)

	return model.Result{
		Matches:         matches,
		UnmatchedOurs:   unmatchedOurs,
		UnmatchedTheirs: unmatchedTheirs,
	}
}

func compareRecordID(left, right model.Record) int {
	return cmp.Compare(left.ID, right.ID)
}

func recordsAsOf(records []model.Record, asOf time.Time) []model.Record {
	eligible := make([]model.Record, 0, len(records))
	for _, record := range records {
		if record.Timestamp.After(asOf) {
			continue
		}
		eligible = append(eligible, record)
	}
	return eligible
}
