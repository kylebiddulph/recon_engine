package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kylebiddulph/recon_engine/internal/config"
	"github.com/kylebiddulph/recon_engine/internal/engine"
	"github.com/kylebiddulph/recon_engine/internal/ingest"
	"github.com/kylebiddulph/recon_engine/internal/model"
)

type expectedRecord struct {
	ID string `json:"id"`
}

type expectedResult struct {
	AsOf    time.Time `json:"as_of"`
	Matches []struct {
		Kind     model.MatchKind `json:"kind"`
		OursID   string          `json:"ours_id"`
		TheirsID string          `json:"theirs_id"`
	} `json:"matches"`
	UnmatchedOurs   []expectedRecord `json:"unmatched_ours"`
	UnmatchedTheirs []expectedRecord `json:"unmatched_theirs"`
}

func TestReconcileExamples(t *testing.T) {
	settings, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}

	examples := []string{
		"example_1_basic",
		"example_2_with_manual",
		"example_3_multi_party_currency",
		"example_4_fuzzy_memo",
		"example_5_manual_priority",
		"example_6_exact_priority",
		"example_7_cutoff",
		"example_8_amount_tolerance",
		"example_9_timestamp_tolerance",
		"example_10_identity_mismatch",
		"example_11_candidate_contention",
		"example_13_manual_cutoff",
	}
	for _, example := range examples {
		t.Run(example, func(t *testing.T) {
			directory := filepath.Join("..", "..", "testdata", "examples", example)
			ours, theirs, pins, asOf := loadExample(t, directory)
			result := engine.Reconcile(ours, theirs, pins, asOf, settings)

			report, err := os.ReadFile(filepath.Join(directory, "expected_report.json"))
			if err != nil {
				t.Fatal(err)
			}
			var expected expectedResult
			if err := json.Unmarshal(report, &expected); err != nil {
				t.Fatal(err)
			}
			checkResult(t, result, expected)
		})
	}
}

func loadExample(t *testing.T, directory string) ([]model.Record, []model.Record, []model.ManualPin, time.Time) {
	t.Helper()
	ours, err := ingest.ParseRecords(filepath.Join(directory, "ours.csv"))
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := ingest.ParseRecords(filepath.Join(directory, "theirs.csv"))
	if err != nil {
		t.Fatal(err)
	}
	pins, err := ingest.ParseManualEntries(filepath.Join(directory, "manual.csv"))
	if err != nil {
		t.Fatal(err)
	}
	cutoff, err := os.ReadFile(filepath.Join(directory, "as_of.txt"))
	if err != nil {
		t.Fatal(err)
	}
	asOf, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(cutoff)))
	if err != nil {
		t.Fatal(err)
	}
	return ours, theirs, pins, asOf
}

func checkResult(t *testing.T, result model.Result, expected expectedResult) {
	t.Helper()
	if !result.AsOf.Equal(expected.AsOf) {
		t.Errorf("as_of: got %v, want %v", result.AsOf, expected.AsOf)
	}
	if len(result.Matches) != len(expected.Matches) {
		t.Fatalf("got %d matches, want %d", len(result.Matches), len(expected.Matches))
	}
	for index, want := range expected.Matches {
		got := result.Matches[index]
		if got.Kind != want.Kind || got.Ours.ID != want.OursID || got.Theirs.ID != want.TheirsID {
			t.Errorf("match %d: got %s %s/%s, want %s %s/%s", index, got.Kind, got.Ours.ID, got.Theirs.ID, want.Kind, want.OursID, want.TheirsID)
		}
	}
	checkUnmatched(t, "ours", result.UnmatchedOurs, expected.UnmatchedOurs)
	checkUnmatched(t, "theirs", result.UnmatchedTheirs, expected.UnmatchedTheirs)
}

func checkUnmatched(t *testing.T, side string, records []model.Record, expected []expectedRecord) {
	t.Helper()
	if len(records) != len(expected) {
		t.Errorf("unmatched %s: got %d records, want %d", side, len(records), len(expected))
		return
	}
	for index, want := range expected {
		if records[index].ID != want.ID {
			t.Errorf("unmatched %s at %d: got %q, want %q", side, index, records[index].ID, want.ID)
		}
	}
}
