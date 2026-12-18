package engine

import "github.com/kylebiddulph/recon_engine/internal/model"

// A matchingStrategy consumes each record at most once and preserves
// the input order of records passed on to the next tier.
type matchingStrategy interface {
	match(ours, theirs []model.Record) matchResult
}

// matchResult holds the pairs found by one strategy and the records still
// available to later strategies, in their original input order.
type matchResult struct {
	matches         []model.Match
	unmatchedOurs   []model.Record
	unmatchedTheirs []model.Record
}
