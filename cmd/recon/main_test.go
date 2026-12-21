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

func TestRun(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "recon")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, output)
	}

	for _, directory := range fixtureDirectories(t) {
		t.Run(filepath.Base(directory), func(t *testing.T) {
			cutoff := readFile(t, filepath.Join(directory, "as_of.txt"))
			command := runCommand(binary, directory, strings.TrimSpace(string(cutoff)), "report.json")
			command.Dir = t.TempDir()
			if diagnostics, err := command.CombinedOutput(); err != nil {
				t.Fatalf("recon run failed: %v\n%s", err, diagnostics)
			}

			expected := readReport(t, filepath.Join(directory, "expected_report.json"))
			actual := readReport(t, filepath.Join(command.Dir, "report.json"))
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("report mismatch (-expected +actual):\n%s", diff)
			}
		})
	}

	t.Run("errors_across_files", func(t *testing.T) {
		checkErrorsAcrossFiles(t, binary)
	})
}

func fixtureDirectories(t *testing.T) []string {
	t.Helper()
	root, err := filepath.Abs("../../testdata/examples")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	var directories []string
	for _, entry := range entries {
		if entry.IsDir() {
			directories = append(directories, filepath.Join(root, entry.Name()))
		}
	}
	return directories
}

func runCommand(binary, directory, cutoff, output string) *exec.Cmd {
	return exec.Command(binary, "run",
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

func checkErrorsAcrossFiles(t *testing.T, binary string) {
	t.Helper()
	directory := t.TempDir()
	oursPath := filepath.Join(directory, "ours.csv")
	theirsPath := filepath.Join(directory, "theirs.csv")
	manualPath := filepath.Join(directory, "manual.csv")
	files := map[string]string{
		oursPath:   "id,memo\na,coffee\n",
		theirsPath: "id,amount,timestamp,memo\nb,abc,bad,coffee\nc,2.00,bad,tea\n",
		manualPath: "ours_id,theirs_id\na,\n",
	}
	for path, contents := range files {
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}

	reportPath := filepath.Join(directory, "report.json")
	command := runCommand(binary, directory, "2026-04-01T12:00:00Z", reportPath)
	command.Dir = directory
	var diagnostics strings.Builder
	command.Stderr = &diagnostics
	err := command.Run()
	exitError, ok := err.(*exec.ExitError)
	if !ok || exitError.ExitCode() != 1 {
		t.Fatalf("expected validation failure with exit code 1, got %v", err)
	}
	if _, err := os.Stat(reportPath); !os.IsNotExist(err) {
		t.Fatalf("expected no report, got %v", err)
	}

	expected := []string{
		oursPath + ": missing column",
		theirsPath + ": line 2: amount:",
		theirsPath + ": line 3: timestamp:",
		manualPath + ": line 2: theirs_id is empty",
	}
	lines := strings.Split(strings.TrimSpace(diagnostics.String()), "\n")
	if len(lines) != len(expected) {
		t.Fatalf("expected %d errors, got %s", len(expected), diagnostics.String())
	}
	for index, prefix := range expected {
		if !strings.HasPrefix(lines[index], prefix) {
			t.Errorf("expected %q, got %q", prefix, lines[index])
		}
	}
}
