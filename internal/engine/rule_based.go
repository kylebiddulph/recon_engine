package engine

import (
	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// ruleBasedMatcher allows amount and timestamp differences within configured limits.
type ruleBasedMatcher struct {
	settings config.Config
}

func (rules ruleBasedMatcher) match(ours, theirs []model.Record) model.Result {
	withinTolerances := func(ourRecord, theirRecord *model.Record) bool {
		timeDifference := ourRecord.Timestamp.Sub(theirRecord.Timestamp).Abs()
		if timeDifference > rules.settings.TimeTolerance {
			return false
		}

		amountDifference := ourRecord.Amount.Sub(theirRecord.Amount).Abs()
		return amountDifference.Cmp(rules.settings.AmountTolerance) <= 0
	}

	return matchAutomatic(ours, theirs, model.MatchRuleBased, rules.settings.RequiredMatches, withinTolerances)
}
