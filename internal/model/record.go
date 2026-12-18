package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Record is a transaction from either input file.
type Record struct {
	ID                string
	Amount            decimal.Decimal
	Timestamp         time.Time // UTC
	OriginalTimestamp string    // Preserves formatting for unmatched records.
	Memo              string
	Extended          *Extended // Nil for core-only files.
	Line              int       // First CSV line of this record.
}

// Extended groups the optional columns supplied together.
type Extended struct {
	Currency      string
	Quantity      int64
	PricePerShare decimal.Decimal
	FXRate        decimal.Decimal
	PartyEmail    string
}
