package ingest

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

func parseMoney(s string) (decimal.Decimal, error) { return parseDecimal(s, 2) }

func parseRate(s string) (decimal.Decimal, error) { return parseDecimal(s, 6) }

// parseDecimal rejects scientific notation and excess precision to avoid silent rounding.
func parseDecimal(s string, places int32) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(s)
	if err != nil || strings.ContainsAny(s, "eE") {
		return decimal.Decimal{}, fmt.Errorf("%q: not a decimal number", s)
	}
	if d.Exponent() < -places {
		return decimal.Decimal{}, fmt.Errorf("%q: more than %d decimal places", s, places)
	}
	return d, nil
}
