package engine

import (
	"time"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// Reconcile considers transactions at or before asOf. Manual pins take priority
// over automatic rules and must refer to existing records without reusing IDs.
// If either record is after the cutoff, the other remains available.
//
// Exact matching pairs equal amounts at the same instant. Rule-based matching
// then allows differences up to and including both configured tolerances.
// Both tiers check the required extended fields when present on both sides,
// ignore memo and take the first available candidate in input order.
func Reconcile(ours, theirs []model.Record, pins []model.ManualPin, asOf time.Time, settings config.Config) model.Result {
	unmatchedOurs := recordsAsOf(ours, asOf)
	unmatchedTheirs := recordsAsOf(theirs, asOf)

	strategies := []matchingStrategy{
		manualMatcher{pins: pins},
		exactMatcher{requiredMatches: settings.RequiredMatches},
		ruleBasedMatcher{settings: settings},
		fuzzyMatcher{},
	}

	var matches []model.Match
	for _, strategy := range strategies {
		result := strategy.match(unmatchedOurs, unmatchedTheirs)
		matches = append(matches, result.matches...)
		unmatchedOurs = result.unmatchedOurs
		unmatchedTheirs = result.unmatchedTheirs
	}

	return model.Result{
		AsOf:            asOf,
		Matches:         matches,
		UnmatchedOurs:   unmatchedOurs,
		UnmatchedTheirs: unmatchedTheirs,
	}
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
