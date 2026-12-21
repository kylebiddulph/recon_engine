package engine

import "github.com/kylebiddulph/recon_engine/internal/model"

// manualMatcher pairs records according to operator pins.
type manualMatcher struct {
	pins []model.ManualPin
}

// match tries each pin in file order. If both IDs are present, the pair is
// consumed and neither record is available to later pins or automatic tiers.
// A pin referencing a missing or already-consumed ID is skipped. No tolerance
// or field checks apply.
func (manual manualMatcher) match(ours, theirs []model.Record) model.Result {
	if len(manual.pins) == 0 {
		return model.Result{UnmatchedOurs: ours, UnmatchedTheirs: theirs}
	}

	ourIndex := indexByID(ours)
	theirIndex := indexByID(theirs)
	matches := make([]model.Match, 0, len(manual.pins))

	for _, pin := range manual.pins {
		ourPosition, oursAvailable := ourIndex[pin.OursID]
		theirPosition, theirsAvailable := theirIndex[pin.TheirsID]
		if !oursAvailable || !theirsAvailable {
			continue
		}

		matches = append(matches, model.Match{
			Kind:   model.MatchManual,
			Ours:   ours[ourPosition],
			Theirs: theirs[theirPosition],
		})
		delete(ourIndex, pin.OursID)
		delete(theirIndex, pin.TheirsID)
	}

	return model.Result{
		Matches:         matches,
		UnmatchedOurs:   remainingRecords(ours, ourIndex),
		UnmatchedTheirs: remainingRecords(theirs, theirIndex),
	}
}

func indexByID(records []model.Record) map[string]int {
	index := make(map[string]int, len(records))
	for position, record := range records {
		index[record.ID] = position
	}
	return index
}

// remainingRecords preserves input order so downstream matching is deterministic.
func remainingRecords(records []model.Record, index map[string]int) []model.Record {
	remaining := make([]model.Record, 0, len(index))
	for _, record := range records {
		if _, available := index[record.ID]; available {
			remaining = append(remaining, record)
		}
	}
	return remaining
}
