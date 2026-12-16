package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunAnalyzeLegacyOnline(t *testing.T) {
	oldGenerate := generate
	oldNow := now
	defer func() {
		generate = oldGenerate
		now = oldNow
	}()
	generate = func(count int, subject string) ([]int, error) {
		return []int{20, 150, 151, 400, 401, 800, 801, 2000}, nil
	}
	now = func() time.Time {
		return time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--count", "8", "--subject", "Фентезі"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("очікувано код 0, отримано %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Кількість книг: 8") {
		t.Fatalf("старий online-вивід не збережено: %s", stdout.String())
	}
}

func TestOfflineDoesNotCallGeneratorAndPreservesObtainedTime(t *testing.T) {
	oldGenerate := generate
	oldGenerateSeed := generateWithSeed
	oldNow := oldTimeNow()
	defer func() {
		generate = oldGenerate
		generateWithSeed = oldGenerateSeed
		now = oldNow
	}()

	generateCalls := 0
	generate = func(count int, subject string) ([]int, error) {
		generateCalls++
		return nil, nil
	}
	generateWithSeed = func(count int, subject string, seed int64) ([]int, error) {
		generateCalls++
		return nil, nil
	}

	dir := t.TempDir()
	input := filepath.Join(dir, "input.json")
	report := filepath.Join(dir, "report.html")
	source := `{
	  "schema_version":1,
	  "variant_id":"27",
	  "subject":"Фентезі",
	  "count":5,
	  "pages":[20,150,151,400,401],
	  "units":"сторінок",
	  "origin":"generator",
	  "obtained_at":"2026-12-01T12:30:45+02:00",
	  "seed":0
	}`
	if err := os.WriteFile(input, []byte(source), 0o666); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "offline", "--input", input, "--report", report}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("очікувано код 0, отримано %d: %s", code, stderr.String())
	}
	if generateCalls != 0 {
		t.Fatalf("offline викликнув генератор %d раз(и)", generateCalls)
	}
	html, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	text := string(html)
	if !strings.Contains(text, "2026-12-01T12:30:45") || !strings.Contains(text, "02:00") {
		t.Fatalf("час отримання змінився: %s", text)
	}
	if !strings.Contains(text, "Seed:</strong> 0") {
		t.Fatalf("seed 0 не збережено/відображено: %s", text)
	}
}

func TestCLIRejectsConflictingFlags(t *testing.T) {
	tests := [][]string{
		{"analyze", "--mode", "offline", "--count", "5", "--subject", "Фентезі"},
		{"analyze", "--mode", "offline", "--seed", "1"},
		{"analyze", "--mode", "unknown"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Фентезі", "--input", "a.json"},
		{"analyze", "--count", "4", "--subject", "Фентезі"},
		{"analyze", "--count", "5", "--subject", ""},
		{"analyze", "--count", "5", "--subject", "Фентезі", "extra"},
	}
	for _, args := range tests {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 2 {
			t.Errorf("для %v очікувався код 2, отримано %d: %s", args, code, stderr.String())
		}
	}
}

func oldTimeNow() func() time.Time {
	return now
}
