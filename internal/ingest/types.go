package ingest

// columns describes the expected names for one input format.
// Optional columns must appear together.
type columns struct {
	required []string
	optional []string
}

type csvFile struct {
	header csvHeader
	rows   []row
}
type csvHeader struct {
	columnIndexes      map[string]int
	hasExtendedColumns bool
}

// A malformed row keeps its place so CSV and field errors stay in source order.
type row struct {
	line     int
	fields   []string
	csvError error
}
