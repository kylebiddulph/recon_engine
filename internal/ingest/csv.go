package ingest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// readCSV converts rows as it reads them and collects errors in source order
// for rows the CSV reader can identify. Any error prevents partial results.
func readCSV[T any](
	path string,
	expectedColumns columnRequirements,
	parseRow func(csvHeader, []string) (T, error),
) ([]T, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := readHeader(reader, expectedColumns)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	// The converters keep individual values, never the fields slice.
	reader.ReuseRecord = true
	var records []T
	var rowErrors []error

	for {
		fields, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var parseError *csv.ParseError
			if !errors.As(err, &parseError) {
				rowErrors = append(rowErrors, fmt.Errorf("%s: %w", path, err))
				break
			}

			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: %w", path, parseError.StartLine, parseError.Err))
			continue
		}

		record, err := parseRow(header, fields)
		if err != nil {
			line, _ := reader.FieldPos(0)
			rowErrors = append(rowErrors, fmt.Errorf("%s: line %d: %w", path, line, err))
			continue
		}
		records = append(records, record)
	}

	if len(rowErrors) > 0 {
		return nil, errors.Join(rowErrors...)
	}
	return records, nil
}

// readHeader checks the CSV format, indexes recognised names and verifies
// that the columns form a supported input shape before any rows are read.
func readHeader(reader *csv.Reader, expectedColumns columnRequirements) (csvHeader, error) {
	header, err := reader.Read()
	if err == io.EOF {
		return csvHeader{}, errors.New("file is empty")
	}
	if err != nil {
		return csvHeader{}, fmt.Errorf("header is not valid CSV: %w", err)
	}

	columnIndexes, err := indexColumns(header, expectedColumns)
	if err != nil {
		return csvHeader{}, err
	}

	hasExtendedColumns, err := validateColumns(columnIndexes, expectedColumns)
	if err != nil {
		return csvHeader{}, err
	}

	return csvHeader{
		columnIndexes:      columnIndexes,
		hasExtendedColumns: hasExtendedColumns,
	}, nil
}

// Check every name for duplicates before dropping unknown columns.
// Keep the original positions so they still refer to the CSV fields.
func indexColumns(header []string, expectedColumns columnRequirements) (map[string]int, error) {
	columnIndexes := make(map[string]int, len(header))
	for index, name := range header {
		name = strings.TrimSpace(name)
		if _, duplicate := columnIndexes[name]; duplicate {
			return nil, fmt.Errorf("column %q appears twice", name)
		}
		columnIndexes[name] = index
	}

	for name := range columnIndexes {
		if !slices.Contains(expectedColumns.required, name) && !slices.Contains(expectedColumns.extended, name) {
			delete(columnIndexes, name)
		}
	}
	return columnIndexes, nil
}

// validateColumns requires every core field and either all or none of the extended fields.
// It reports whether the file has the complete extended group.
func validateColumns(columnIndexes map[string]int, expectedColumns columnRequirements) (bool, error) {
	for _, name := range expectedColumns.required {
		if _, present := columnIndexes[name]; !present {
			return false, fmt.Errorf("missing column %q", name)
		}
	}

	var missing []string
	for _, name := range expectedColumns.extended {
		if _, present := columnIndexes[name]; !present {
			missing = append(missing, name)
		}
	}
	if len(missing) == len(expectedColumns.extended) {
		return false, nil
	}
	if len(missing) > 0 {
		return false, fmt.Errorf("extended columns must all be present or all absent; missing %q", missing)
	}

	return true, nil
}

func (header csvHeader) fieldValue(fields []string, columnName string) string {
	return fields[header.columnIndexes[columnName]]
}
