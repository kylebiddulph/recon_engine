package ingest

// Extended columns must appear together or not at all.
type columnRequirements struct {
	required []string
	extended []string
}

type csvHeader struct {
	columnIndexes      map[string]int
	hasExtendedColumns bool
}
