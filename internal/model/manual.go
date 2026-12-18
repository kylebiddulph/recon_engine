package model

// ManualPin is an operator's instruction to match two records.
type ManualPin struct {
	OursID   string
	TheirsID string
	Line     int
}
