package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run(nil, &out, &errOut)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "usage: palcheck") {
		t.Fatalf("missing usage: %q", errOut.String())
	}
}

func TestRunPrintsVerdicts(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"A man, a plan, a canal: Panama", "palcheck"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d, output = %q", len(lines), out.String())
	}
	if !strings.HasSuffix(lines[0], "yes") {
		t.Fatalf("first verdict = %q", lines[0])
	}
	if !strings.HasSuffix(lines[1], "no") {
		t.Fatalf("second verdict = %q", lines[1])
	}
}

func TestRunQuiet(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-quiet", "palcheck", "No lemon, no melon"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	if strings.Contains(out.String(), "palcheck") {
		t.Fatalf("quiet output included non-palindrome: %q", out.String())
	}
	if !strings.Contains(out.String(), "No lemon, no melon") {
		t.Fatalf("quiet output missed palindrome: %q", out.String())
	}
}

func TestRunCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.csv")
	var out, errOut bytes.Buffer
	code := run([]string{"-csv", path, "racecar"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[1][0] != "racecar" || rows[1][2] != "true" {
		t.Fatalf("row = %v", rows[1])
	}
}
