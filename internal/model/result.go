package model

import "time"

// Result accounts for every transaction at or before AsOf exactly once,
// either in a match or in its side's unmatched records.
type Result struct {
	AsOf            time.Time
	Matches         []Match
	UnmatchedOurs   []Record
	UnmatchedTheirs []Record
}
