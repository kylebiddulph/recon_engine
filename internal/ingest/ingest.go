package ingest

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/model"
)

var recordColumns = columnRequirements{
	required: []string{"id", "amount", "timestamp", "memo"},
	extended: []string{"currency", "quantity", "price_per_share", "fx_rate", "party_email"},
}

var manualColumns = columnRequirements{
	required: []string{"ours_id", "theirs_id"},
}

// ParseRecords reads transactions in CSV order. The header determines whether
// records include extended fields. The memo column is required but not retained.
// Scientific notation is accepted. After applying the exponent, amounts and
// prices allow two decimal places at most and FX rates allow six.
//
// Skipping a transaction could change other matches. On error, ParseRecords
// returns no records and reports the errors it found in file order.
func ParseRecords(path string) ([]model.Record, error) {
	return readCSV(path, recordColumns, parseRecord)
}

// ParseManualEntries reads pins in CSV order. A header alone means no pins.
// It requires both IDs but does not check references or conflicts.
// Skipping a pin could change automatic matches. On error, ParseManualEntries
// returns no pins and reports the errors it found in file order.
func ParseManualEntries(path string) ([]model.ManualPin, error) {
	return readCSV(path, manualColumns, parseManualEntry)
}

func parseManualEntry(header csvHeader, fields []string) (model.ManualPin, error) {
	oursID := header.fieldValue(fields, "ours_id")
	if oursID == "" {
		return model.ManualPin{}, errors.New("ours_id is empty")
	}

	theirsID := header.fieldValue(fields, "theirs_id")
	if theirsID == "" {
		return model.ManualPin{}, errors.New("theirs_id is empty")
	}

	return model.ManualPin{OursID: oursID, TheirsID: theirsID}, nil
}

func parseRecord(header csvHeader, fields []string) (model.Record, error) {
	id := header.fieldValue(fields, "id")
	if id == "" {
		return model.Record{}, errors.New("id is empty")
	}

	amount, err := parseMoney(header.fieldValue(fields, "amount"))
	if err != nil {
		return model.Record{}, fmt.Errorf("amount: %w", err)
	}

	originalTimestamp := header.fieldValue(fields, "timestamp")
	timestamp, err := time.Parse(time.RFC3339Nano, originalTimestamp)
	if err != nil {
		return model.Record{}, fmt.Errorf("timestamp: %q is not a valid RFC 3339 timestamp", originalTimestamp)
	}

	var extended *model.Extended
	if header.hasExtendedColumns {
		extended, err = parseExtendedFields(header, fields)
		if err != nil {
			return model.Record{}, err
		}
	}

	return model.Record{
		ID:                id,
		Amount:            amount,
		Timestamp:         timestamp,
		OriginalTimestamp: originalTimestamp,
		Extended:          extended,
	}, nil
}

// parseExtendedFields parses the quantity, price and exchange rate.
// Currency and party email pass through unchanged.
func parseExtendedFields(header csvHeader, fields []string) (*model.Extended, error) {
	quantityText := header.fieldValue(fields, "quantity")
	quantity, err := strconv.ParseInt(quantityText, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("quantity: %q is not a whole number", quantityText)
	}

	pricePerShare, err := parseMoney(header.fieldValue(fields, "price_per_share"))
	if err != nil {
		return nil, fmt.Errorf("price_per_share: %w", err)
	}

	fxRate, err := parseFXRate(header.fieldValue(fields, "fx_rate"))
	if err != nil {
		return nil, fmt.Errorf("fx_rate: %w", err)
	}

	return &model.Extended{
		Currency:      header.fieldValue(fields, "currency"),
		Quantity:      quantity,
		PricePerShare: pricePerShare,
		FXRate:        fxRate,
		PartyEmail:    header.fieldValue(fields, "party_email"),
	}, nil
}
