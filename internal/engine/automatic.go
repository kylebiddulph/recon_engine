package engine

import (
	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// matchAutomatic pairs each ours record with the first available candidate
// and collects the rest as unmatched on both sides.
func matchAutomatic(
	ours, theirs []model.Record,
	kind model.MatchKind,
	required config.RequiredMatches,
	matches func(ourRecord, theirRecord *model.Record) bool,
) model.Result {
	var result model.Result
	used := make([]bool, len(theirs))

	for ourIndex := range ours {
		ourRecord := &ours[ourIndex]
		matched := false
		for theirIndex := range theirs {
			if used[theirIndex] {
				continue
			}
			theirRecord := &theirs[theirIndex]
			if !matches(ourRecord, theirRecord) {
				continue
			}
			if !requiredFieldsMatch(ourRecord.Extended, theirRecord.Extended, required) {
				continue
			}

			result.Matches = append(result.Matches, model.Match{
				Kind:   kind,
				Ours:   *ourRecord,
				Theirs: *theirRecord,
			})
			used[theirIndex] = true
			matched = true
			break
		}
		if !matched {
			result.UnmatchedOurs = append(result.UnmatchedOurs, *ourRecord)
		}
	}

	for position, record := range theirs {
		if !used[position] {
			result.UnmatchedTheirs = append(result.UnmatchedTheirs, record)
		}
	}
	return result
}

func requiredFieldsMatch(ours, theirs *model.Extended, required config.RequiredMatches) bool {
	if ours == nil || theirs == nil {
		return true
	}

	return (!required.Currency || ours.Currency == theirs.Currency) &&
		(!required.PartyEmail || ours.PartyEmail == theirs.PartyEmail) &&
		(!required.Quantity || ours.Quantity == theirs.Quantity) &&
		(!required.PricePerShare || ours.PricePerShare.Equal(theirs.PricePerShare)) &&
		(!required.FXRate || ours.FXRate.Equal(theirs.FXRate))
}
