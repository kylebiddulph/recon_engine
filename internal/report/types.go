package report

import "github.com/kylebiddulph/recon_engine/internal/model"

type report struct {
	AsOf            string            `json:"as_of"`
	Summary         summary           `json:"summary"`
	Matches         []match           `json:"matches"`
	UnmatchedOurs   []unmatchedRecord `json:"unmatched_ours"`
	UnmatchedTheirs []unmatchedRecord `json:"unmatched_theirs"`
}

type summary struct {
	MatchedManual    int `json:"matched_manual"`
	MatchedExact     int `json:"matched_exact"`
	MatchedRuleBased int `json:"matched_rule_based"`
	MatchedFuzzy     int `json:"matched_fuzzy"`
	UnmatchedOurs    int `json:"unmatched_ours"`
	UnmatchedTheirs  int `json:"unmatched_theirs"`
}

type match struct {
	Kind                 model.MatchKind `json:"kind"`
	OursID               string          `json:"ours_id"`
	TheirsID             string          `json:"theirs_id"`
	AmountDiff           string          `json:"amount_diff"`
	TimestampDiffSeconds string          `json:"timestamp_diff_seconds"`
}

type unmatchedRecord struct {
	ID        string `json:"id"`
	Amount    string `json:"amount"`
	Timestamp string `json:"timestamp"`
	// Embedding keeps the fields flat. A nil pointer omits the whole group.
	*extendedFields
}

type extendedFields struct {
	Currency      string `json:"currency"`
	Quantity      int64  `json:"quantity"`
	PricePerShare string `json:"price_per_share"`
	FXRate        string `json:"fx_rate"`
	PartyEmail    string `json:"party_email"`
}
