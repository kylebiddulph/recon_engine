package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Record is a transaction from either input file. IDs are unique within
// each file but may repeat across files. Amounts are exact decimals.
// Input timestamps are assumed to be in UTC.
type Record struct {
	ID                string
	Amount            decimal.Decimal
	Timestamp         time.Time
	OriginalTimestamp string    // Preserves formatting for unmatched records.
	Extended          *Extended // Nil for core-only files.
}

// Extended groups the optional columns supplied together.
type Extended struct {
	Currency      string
	Quantity      int64
	PricePerShare decimal.Decimal
	FXRate        decimal.Decimal
	PartyEmail    string
}
