package engine

import (
	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// ruleBasedMatcher allows amount and timestamp differences within configured limits.
type ruleBasedMatcher struct {
	settings config.Config
}

// match pairs each record in ours with the first available candidate in theirs
// that meets both inclusive tolerances and the required extended field checks.
func (rules ruleBasedMatcher) match(ours, theirs []model.Record) matchResult {
	findCandidate := func(ourRecord model.Record, used []bool) int {
		earliest := ourRecord.Timestamp.Add(-rules.settings.TimeTolerance)
		latest := ourRecord.Timestamp.Add(rules.settings.TimeTolerance)

		for position, theirRecord := range theirs {
			if used[position] || theirRecord.Timestamp.Before(earliest) || theirRecord.Timestamp.After(latest) {
				continue
			}
			amountDifference := ourRecord.Amount.Sub(theirRecord.Amount).Abs()
			if amountDifference.Cmp(rules.settings.AmountTolerance) > 0 {
				continue
			}
			if requiredFieldsMatch(ourRecord.Extended, theirRecord.Extended, rules.settings.RequiredMatches) {
				return position
			}
		}
		return -1
	}

	return matchAutomatic(ours, theirs, model.MatchRuleBased, findCandidate)
}
