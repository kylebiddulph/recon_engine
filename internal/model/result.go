package model

// Result describes one matching stage or the complete reconciliation.
// Each eligible record appears exactly once, either in a match or in
// its side's unmatched records.
type Result struct {
	Matches         []Match
	UnmatchedOurs   []Record
	UnmatchedTheirs []Record
}
