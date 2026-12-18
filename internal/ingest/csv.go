package ingest

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// readCSV checks the header before reading the rows. An invalid header
// stops this file because the remaining fields cannot be mapped reliably.
func readCSV(path string, expectedColumns columns) (*csvFile, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Some spreadsheet applications prefix the first column with a UTF-8 BOM.
	contents = bytes.TrimPrefix(contents, []byte("\ufeff"))
	reader := csv.NewReader(bytes.NewReader(contents))

	header, err := readHeader(reader, expectedColumns)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	rows, err := readRows(reader)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return &csvFile{
		header: header,
		rows:   rows,
	}, nil
}

// readHeader checks the CSV format, indexes recognised names and verifies
// that the columns form a supported input shape before any rows are read.
func readHeader(reader *csv.Reader, expectedColumns columns) (csvHeader, error) {
	header, err := reader.Read()
	if err == io.EOF {
		return csvHeader{}, errors.New("file is empty")
	}
	if err != nil {
		return csvHeader{}, fmt.Errorf("header is not valid CSV: %w", err)
	}
	if len(header) == 1 && strings.ContainsAny(header[0], ";\t|") {
		return csvHeader{}, fmt.Errorf("header %q is not comma-separated", header[0])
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

// indexColumns allows columns in any order. Ignored columns still count
// towards the number of fields expected in each row.
func indexColumns(header []string, expectedColumns columns) (map[string]int, error) {
	columnIndexes := make(map[string]int)

	for index, name := range header {
		name = strings.TrimSpace(name)
		if !slices.Contains(expectedColumns.required, name) && !slices.Contains(expectedColumns.optional, name) {
			continue
		}
		if _, duplicate := columnIndexes[name]; duplicate {
			return nil, fmt.Errorf("column %q appears twice", name)
		}
		columnIndexes[name] = index
	}
	return columnIndexes, nil
}

// validateColumns requires every core field and either all or none of the extended fields.
// It reports whether the file has the complete extended group.
func validateColumns(columnIndexes map[string]int, expectedColumns columns) (bool, error) {
	for _, name := range expectedColumns.required {
		if _, present := columnIndexes[name]; !present {
			return false, fmt.Errorf("missing column %q", name)
		}
	}

	var missing []string
	for _, name := range expectedColumns.optional {
		if _, present := columnIndexes[name]; !present {
			missing = append(missing, name)
		}
	}
	if len(missing) == len(expectedColumns.optional) {
		return false, nil
	}
	if len(missing) > 0 {
		return false, fmt.Errorf("extended columns must all be present or all absent; missing %q", missing)
	}

	return true, nil
}

// readRows keeps each record's starting line, including for multiline fields.
// The CSV reader checks field counts against the header and resumes after
// recoverable errors so later rows can still be validated.
func readRows(reader *csv.Reader) ([]row, error) {
	var rows []row

	for {
		fields, err := reader.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			var parseError *csv.ParseError
			if !errors.As(err, &parseError) {
				return nil, err
			}
			rows = append(rows, row{
				line:     parseError.StartLine,
				csvError: parseError.Err,
			})
			continue
		}

		line, _ := reader.FieldPos(0)
		rows = append(rows, row{line: line, fields: fields})
	}
}

// fieldValue returns an empty string for an absent optional column.
func (file *csvFile) fieldValue(currentRow row, columnName string) string {
	index, present := file.header.columnIndexes[columnName]
	if !present {
		return ""
	}
	return currentRow.fields[index]
}
