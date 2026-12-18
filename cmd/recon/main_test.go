package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReportsErrorsAcrossFiles(t *testing.T) {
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

	binary := filepath.Join(directory, "recon")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, output)
	}

	reportPath := filepath.Join(directory, "report.json")
	command := exec.Command(binary, "run",
		"--ours", oursPath, "--theirs", theirsPath, "--manual", manualPath,
		"--as-of", "2026-04-01T12:00:00Z", "--output", reportPath)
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
