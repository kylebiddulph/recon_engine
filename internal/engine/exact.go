package engine

import (
	"time"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// exactMatcher requires equal amounts and timestamps.
type exactMatcher struct {
	requiredMatches config.RequiredMatches
}

// match pairs each record in ours with the first available exact candidate
// in theirs that also satisfies the required extended fields.
func (exact exactMatcher) match(ours, theirs []model.Record) matchResult {
	candidates := make(map[time.Time][]int)
	for position, record := range theirs {
		timestamp := record.Timestamp.UTC()
		candidates[timestamp] = append(candidates[timestamp], position)
	}

	findCandidate := func(ourRecord model.Record, used []bool) int {
		for _, position := range candidates[ourRecord.Timestamp.UTC()] {
			theirRecord := theirs[position]
			if used[position] || !ourRecord.Amount.Equal(theirRecord.Amount) {
				continue
			}
			if requiredFieldsMatch(ourRecord.Extended, theirRecord.Extended, exact.requiredMatches) {
				return position
			}
		}
		return -1
	}

	return matchAutomatic(ours, theirs, model.MatchExact, findCandidate)
}
