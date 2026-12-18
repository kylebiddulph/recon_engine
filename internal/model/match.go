package model

// MatchKind identifies how two transactions were paired.
type MatchKind string

// Match kinds in priority order.
const (
	MatchManual    MatchKind = "manual"
	MatchExact     MatchKind = "exact"
	MatchRuleBased MatchKind = "rule_based"
	MatchFuzzy     MatchKind = "fuzzy"
)

// Match keeps both original transactions so their differences can be calculated.
type Match struct {
	Kind   MatchKind
	Ours   Record
	Theirs Record
}
