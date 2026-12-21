package model

// MatchKind identifies how two transactions were paired.
type MatchKind string

const (
	MatchManual    MatchKind = "manual"
	MatchExact     MatchKind = "exact"
	MatchRuleBased MatchKind = "rule_based"
)

// Match keeps both original transactions so their differences can be calculated.
type Match struct {
	Kind   MatchKind
	Ours   Record
	Theirs Record
}

// ManualPin is an operator's instruction to match two records by ID.
// Each ID must exist in its respective input file and may appear in
// only one pin on that side.
type ManualPin struct {
	OursID   string
	TheirsID string
}
