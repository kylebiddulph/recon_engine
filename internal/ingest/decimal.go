package ingest

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func parseMoney(value string) (decimal.Decimal, error) {
	return parseDecimal(value, 2)
}

func parseFXRate(value string) (decimal.Decimal, error) {
	return parseDecimal(value, 6)
}

// Check the scale after applying any exponent, without rounding the input.
func parseDecimal(value string, maxDecimalPlaces int32) (decimal.Decimal, error) {
	parsed, err := decimal.NewFromString(value)
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("%q: not a decimal number", value)
	}
	if parsed.Exponent() < -maxDecimalPlaces {
		return decimal.Decimal{}, fmt.Errorf("%q: more than %d decimal places", value, maxDecimalPlaces)
	}
	return parsed, nil
}
