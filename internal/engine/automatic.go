package engine

import (
	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

// matchAutomatic pairs each ours record with the first available candidate
// and collects the rest as unmatched on both sides.
func matchAutomatic(ours, theirs []model.Record, kind model.MatchKind, findCandidate func(model.Record, []bool) int) matchResult {
	var result matchResult
	used := make([]bool, len(theirs))
	for _, record := range ours {
		position := findCandidate(record, used)
		if position == -1 {
			result.unmatchedOurs = append(result.unmatchedOurs, record)
			continue
		}

		used[position] = true
		result.matches = append(result.matches, model.Match{
			Kind:   kind,
			Ours:   record,
			Theirs: theirs[position],
		})
	}

	for position, record := range theirs {
		if !used[position] {
			result.unmatchedTheirs = append(result.unmatchedTheirs, record)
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
