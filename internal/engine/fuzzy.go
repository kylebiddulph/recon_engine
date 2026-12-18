package engine

import "github.com/kylebiddulph/recon_engine/internal/model"

// fuzzyMatcher reserves the optional final matching tier.
type fuzzyMatcher struct{}

// match returns both inputs unchanged until fuzzy matching is implemented.
func (fuzzyMatcher) match(ours, theirs []model.Record) matchResult {
	return matchResult{unmatchedOurs: ours, unmatchedTheirs: theirs}
}
