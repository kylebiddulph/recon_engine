package config

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/shopspring/decimal"
)

//go:embed config.json
var configJSON []byte

// Config holds the rules for automatic matching.
type Config struct {
	AmountTolerance decimal.Decimal
	TimeTolerance   time.Duration
	RequiredMatches RequiredMatches
}

// RequiredMatches selects the fields that must agree when both records are extended.
// Omitted fields default to false.
type RequiredMatches struct {
	Currency      bool `json:"currency"`
	PartyEmail    bool `json:"party_email"`
	Quantity      bool `json:"quantity"`
	PricePerShare bool `json:"price_per_share"`
	FXRate        bool `json:"fx_rate"`
}

// Load reads rules embedded at build time so the working directory cannot
// affect matching. It rejects invalid JSON, unknown fields and missing,
// malformed or negative tolerances before reconciliation starts.
func Load() (Config, error) {
	var settings struct {
		Amount          string          `json:"amount_tolerance"`
		Time            string          `json:"time_tolerance"`
		RequiredMatches RequiredMatches `json:"required_matches"`
	}
	decoder := json.NewDecoder(bytes.NewReader(configJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return Config{}, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return Config{}, errors.New("expected a single JSON object")
	}

	amount, err := decimal.NewFromString(settings.Amount)
	if err != nil || amount.IsNegative() {
		return Config{}, errors.New("amount_tolerance must be a non-negative decimal such as \"0.01\"")
	}

	duration, err := time.ParseDuration(settings.Time)
	if err != nil || duration < 0 {
		return Config{}, errors.New("time_tolerance must be a non-negative duration such as \"1s\"")
	}

	return Config{
		AmountTolerance: amount,
		TimeTolerance:   duration,
		RequiredMatches: settings.RequiredMatches,
	}, nil
}
