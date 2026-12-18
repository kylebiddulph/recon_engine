package ingest

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/model"
)

var recordColumns = columns{
	required: []string{"id", "amount", "timestamp", "memo"},
	optional: []string{"currency", "quantity", "price_per_share", "fx_rate", "party_email"},
}

var manualColumns = columns{
	required: []string{"ours_id", "theirs_id"},
}

// ParseRecords reads and validates transactions from a CSV file.
//
// It determines the record format from the header and converts each
// row into a transaction, collecting validation errors along the way.
//
// If any row fails validation, all collected errors are returned
// in file order and no records are returned.
func ParseRecords(path string) ([]model.Record, error) {
	file, err := readCSV(path, recordColumns)
	if err != nil {
		return nil, err
	}

	var records []model.Record
	var rowErrors []error
	for _, currentRow := range file.rows {
		record, err := parseRecord(file, currentRow)
		if err != nil {
			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: %w", path, currentRow.line, err))
			continue
		}
		records = append(records, record)
	}

	if len(rowErrors) > 0 {
		return nil, errors.Join(rowErrors...)
	}
	return records, nil
}

// ParseManualEntries reads operator pins from manual.csv in file order.
// A header alone means no pins. The engine checks references and conflicts.
//
// Each row needs both IDs. Any invalid row prevents all pins from being
// returned, so a missing instruction cannot silently change a match.
func ParseManualEntries(path string) ([]model.ManualPin, error) {
	file, err := readCSV(path, manualColumns)
	if err != nil {
		return nil, err
	}

	var pins []model.ManualPin
	var rowErrors []error
	for _, currentRow := range file.rows {
		if currentRow.csvError != nil {
			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: %w", path, currentRow.line, currentRow.csvError))
			continue
		}

		oursID := file.fieldValue(currentRow, "ours_id")
		theirsID := file.fieldValue(currentRow, "theirs_id")
		switch {
		case oursID == "":
			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: ours_id is empty", path, currentRow.line))
		case theirsID == "":
			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: theirs_id is empty", path, currentRow.line))
		default:
			pins = append(pins, model.ManualPin{
				OursID:   oursID,
				TheirsID: theirsID,
				Line:     currentRow.line,
			})
		}
	}

	if len(rowErrors) > 0 {
		return nil, errors.Join(rowErrors...)
	}
	return pins, nil
}

// parseRecord checks the core fields before converting any extended fields.
func parseRecord(file *csvFile, currentRow row) (model.Record, error) {
	if currentRow.csvError != nil {
		return model.Record{}, currentRow.csvError
	}

	id := file.fieldValue(currentRow, "id")
	if id == "" {
		return model.Record{}, errors.New("id is empty")
	}

	amount, err := parseMoney(file.fieldValue(currentRow, "amount"))
	if err != nil {
		return model.Record{}, fmt.Errorf("amount: %w", err)
	}

	originalTimestamp := file.fieldValue(currentRow, "timestamp")
	timestamp, err := time.Parse(time.RFC3339Nano, originalTimestamp)
	if err != nil {
		return model.Record{}, fmt.Errorf("timestamp: %q is not a valid RFC 3339 timestamp", originalTimestamp)
	}

	var extended *model.Extended
	if file.header.hasExtendedColumns {
		extended, err = parseExtendedFields(file, currentRow)
		if err != nil {
			return model.Record{}, err
		}
	}

	return model.Record{
		ID:                id,
		Amount:            amount,
		Timestamp:         timestamp,
		OriginalTimestamp: originalTimestamp,
		Memo:              file.fieldValue(currentRow, "memo"),
		Extended:          extended,
		Line:              currentRow.line,
	}, nil
}

// parseExtendedFields parses the quantity, price and exchange rate.
// Currency and party email pass through unchanged.
func parseExtendedFields(file *csvFile, currentRow row) (*model.Extended, error) {
	quantityText := file.fieldValue(currentRow, "quantity")
	quantity, err := strconv.ParseInt(quantityText, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("quantity: %q is not a whole number", quantityText)
	}

	pricePerShare, err := parseMoney(file.fieldValue(currentRow, "price_per_share"))
	if err != nil {
		return nil, fmt.Errorf("price_per_share: %w", err)
	}

	fxRate, err := parseRate(file.fieldValue(currentRow, "fx_rate"))
	if err != nil {
		return nil, fmt.Errorf("fx_rate: %w", err)
	}

	return &model.Extended{
		Currency:      file.fieldValue(currentRow, "currency"),
		Quantity:      quantity,
		PricePerShare: pricePerShare,
		FXRate:        fxRate,
		PartyEmail:    file.fieldValue(currentRow, "party_email"),
	}, nil
}
