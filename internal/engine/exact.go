package engine

import (
	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// exactMatcher requires equal amounts and timestamps.
type exactMatcher struct {
	requiredMatches config.RequiredMatches
}

func (exact exactMatcher) match(ours, theirs []model.Record) model.Result {
	sameTimeAndAmount := func(ourRecord, theirRecord *model.Record) bool {
		return ourRecord.Timestamp.Equal(theirRecord.Timestamp) &&
			ourRecord.Amount.Equal(theirRecord.Amount)
	}

	return matchAutomatic(ours, theirs, model.MatchExact, exact.requiredMatches, sameTimeAndAmount)
}
