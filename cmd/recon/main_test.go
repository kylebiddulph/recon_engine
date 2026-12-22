package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var reconExecutablePath string

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "recon-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)

	reconExecutablePath = filepath.Join(directory, "recon")
	build := exec.Command("go", "build", "-o", reconExecutablePath, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}

	m.Run()
}

type fixture struct {
	name      string
	directory string
	cutoff    string
	expected  any
}

func TestRun(t *testing.T) {
	fixtures := []fixture{
		loadFixture(t, "example_1_basic"),
		loadFixture(t, "example_2_with_manual"),
		loadFixture(t, "example_3_multi_party_currency"),
		loadFixture(t, "example_5_manual_priority"),
		loadFixture(t, "example_6_exact_priority"),
		loadFixture(t, "example_7_cutoff"),
		loadFixture(t, "example_8_amount_tolerance"),
		loadFixture(t, "example_9_timestamp_tolerance"),
		loadFixture(t, "example_10_identity_mismatch"),
		loadFixture(t, "example_11_candidate_contention"),
		loadFixture(t, "example_13_manual_cutoff"),
	}

	for _, example := range fixtures {
		t.Run(example.name, func(t *testing.T) {
			command := runCommand(example.directory, example.cutoff, "report.json")
			command.Dir = t.TempDir()
			if diagnostics, err := command.CombinedOutput(); err != nil {
				t.Fatalf("recon run failed: %v\n%s", err, diagnostics)
			}

			actual := readReport(t, filepath.Join(command.Dir, "report.json"))
			if diff := cmp.Diff(example.expected, actual); diff != "" {
				t.Errorf("report mismatch (-expected +actual):\n%s", diff)
			}
		})
	}
}

func loadFixture(t *testing.T, name string) fixture {
	t.Helper()
	directory, err := filepath.Abs(filepath.Join("../../testdata/examples", name))
	if err != nil {
		t.Fatal(err)
	}

	cutoff := readFile(t, filepath.Join(directory, "as_of.txt"))
	return fixture{
		name:      name,
		directory: directory,
		cutoff:    strings.TrimSpace(string(cutoff)),
		expected:  readReport(t, filepath.Join(directory, "expected_report.json")),
	}
}

func runCommand(directory, cutoff, output string) *exec.Cmd {
	return exec.Command(reconExecutablePath, "run",
		"--ours", filepath.Join(directory, "ours.csv"),
		"--theirs", filepath.Join(directory, "theirs.csv"),
		"--manual", filepath.Join(directory, "manual.csv"),
		"--as-of", cutoff,
		"--output", output)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readReport(t *testing.T, path string) any {
	t.Helper()
	var document any
	if err := json.Unmarshal(readFile(t, path), &document); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return document
}

func TestInvalidInput(t *testing.T) {
	reportPath := filepath.Join(t.TempDir(), "report.json")
	command := runCommand(".", "2026-04-01T12:00:00Z", reportPath)
	command.Dir = "../../testdata/invalid_input"

	_, err := command.Output()
	exitError, ok := err.(*exec.ExitError)
	if !ok || exitError.ExitCode() != 1 {
		t.Fatalf("expected validation failure with exit code 1, got %v", err)
	}
	if _, err := os.Stat(reportPath); !os.IsNotExist(err) {
		t.Fatalf("expected no report, got %v", err)
	}

	expected := readFile(t, filepath.Join(command.Dir, "expected_errors.txt"))
	if diff := cmp.Diff(string(expected), string(exitError.Stderr)); diff != "" {
		t.Errorf("diagnostics mismatch (-expected +actual):\n%s", diff)
	}
}
