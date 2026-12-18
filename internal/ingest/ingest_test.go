package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCSV(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.csv")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRecordErrorsInSourceOrder(t *testing.T) {
	path := writeCSV(t, `id,amount,timestamp,memo
a,abc,bad,coffee
b,2.00,2026-04-01T12:00:00Z,"two
lines"
short,row
c,3.00,bad,time
,4.00,bad,empty ID`)

	records, err := ParseRecords(path)
	if err == nil || records != nil {
		t.Fatalf("expected errors and no partial records, got %v, %v", records, err)
	}

	checkDiagnostics(t, path, err, []string{
		"line 2: amount:",
		"line 5: wrong number of fields",
		"line 6: timestamp:",
		"line 7: id is empty",
	})
}

func TestManualErrorsInSourceOrder(t *testing.T) {
	path := writeCSV(t, "ours_id,theirs_id\na,b\n,c\nd,e,f\ng,\n")
	pins, err := ParseManualEntries(path)
	if err == nil || pins != nil {
		t.Fatalf("expected errors and no partial pins, got %v, %v", pins, err)
	}

	checkDiagnostics(t, path, err, []string{
		"line 3: ours_id is empty",
		"line 4: wrong number of fields",
		"line 5: theirs_id is empty",
	})
}

func checkDiagnostics(t *testing.T, path string, err error, expected []string) {
	t.Helper()
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != len(expected) {
		t.Fatalf("expected %d diagnostics, got %v", len(expected), err)
	}
	for index, message := range expected {
		if !strings.HasPrefix(lines[index], path+": "+message) {
			t.Errorf("expected %q, got %q", message, lines[index])
		}
	}
}

func TestHeaderOnlyManualFile(t *testing.T) {
	pins, err := ParseManualEntries(writeCSV(t, "ours_id,theirs_id\n"))
	if err != nil || len(pins) != 0 {
		t.Fatalf("expected no pins, got %v, %v", pins, err)
	}
}

func TestExtendedRecord(t *testing.T) {
	path := writeCSV(t, `amount,id,memo,timestamp,currency,quantity,price_per_share,fx_rate,party_email
-10.00,a,"coffee, lunch",2026-04-01T12:00:00.000Z,USD,2,5.00,1.000001,a@example.com`)
	records, err := ParseRecords(path)
	if err != nil || len(records) != 1 {
		t.Fatalf("expected one record, got %v, %v", records, err)
	}
	record := records[0]
	if record.OriginalTimestamp != "2026-04-01T12:00:00.000Z" || record.Amount.StringFixed(2) != "-10.00" ||
		record.Extended == nil || record.Extended.FXRate.StringFixed(6) != "1.000001" {
		t.Fatalf("unexpected record: %+v", record)
	}
}
