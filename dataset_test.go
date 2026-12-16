package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validDatasetJSON(seed *int64) []byte {
	dataset := DatasetJSON{
		SchemaVersion: 1,
		VariantID:     "27",
		Subject:       "Фентезі",
		Count:         5,
		Pages:         []int{20, 150, 151, 400, 401},
		Units:         "сторінок",
		Origin:        "generator",
		ObtainedAt:    time.Date(2026, 12, 16, 10, 30, 0, 0, time.FixedZone("UTC+2", 2*60*60)),
		Seed:          seed,
	}
	data, err := MarshalDataset(dataset)
	if err != nil {
		panic(err)
	}
	return data
}

func TestReadDatasetAndSecondDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")

	seed := int64(0)
	if err := os.WriteFile(path, validDatasetJSON(&seed), 0o666); err != nil {
		t.Fatal(err)
	}
	dataset, err := ReadDataset(path)
	if err != nil {
		t.Fatalf("коректний JSON відхилено: %v", err)
	}
	if dataset.Seed == nil || *dataset.Seed != 0 {
		t.Fatalf("явний seed 0 не збережено: %#v", dataset.Seed)
	}

	if err := os.WriteFile(path, append(validDatasetJSON(nil), []byte("{}")...), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDataset(path); err == nil || !strings.Contains(err.Error(), "другий документ") {
		t.Fatalf("очікувана відмова другого документа, отримано: %v", err)
	}
}

func TestReadDatasetRejectsUnknownFieldAndBadSubjectRange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	data := string(validDatasetJSON(nil))
	data = strings.Replace(data, `"subject": "Фентезі"`, `"subject":"Фентезі","extra":true`, 1)
	if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDataset(path); err == nil {
		t.Fatal("очікувана відмова зайвого поля")
	}

	dataset := DatasetJSON{
		SchemaVersion: 1,
		VariantID:     "27",
		Subject:       "Фентезі",
		Count:         5,
		Pages:         []int{20, 150, 151, 400, 2001},
		Units:         "сторінок",
		Origin:        "generator",
		ObtainedAt:    time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC),
	}
	badData, err := MarshalDataset(dataset)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, badData, 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDataset(path); err == nil {
		t.Fatal("очікувана відмова предметного діапазону")
	}
}

func TestReadDatasetSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.json")
	if err := os.WriteFile(path, make([]byte, maxDatasetSize+1), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDataset(path); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("очікуване обмеження розміру, отримано: %v", err)
	}
}

func TestWriteNewFileDoesNotReplace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, []byte("old"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := WriteNewFile(path, []byte("new")); err == nil {
		t.Fatal("очікувана відмова перезапису")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "old" {
		t.Fatalf("наявний файл змінено: %q", content)
	}
}

func TestDatasetSizeAndCountBounds(t *testing.T) {
	for _, count := range []int{5, 100} {
		t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
			pages := make([]int, count)
			for i := range pages {
				pages[i] = 20
			}
			dataset := DatasetJSON{
				SchemaVersion: 1,
				VariantID:     "27",
				Subject:       " Фентезі ",
				Count:         count,
				Pages:         pages,
				Units:         "сторінок",
				Origin:        "generator",
				ObtainedAt:    time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC),
			}
			if err := ValidateDataset(dataset); err != nil {
				t.Fatalf("границя %d відхилена: %v", count, err)
			}
		})
	}

	dataset := DatasetJSON{
		SchemaVersion: 1,
		VariantID:     "27",
		Subject:       "Фентезі",
		Count:         4,
		Pages:         []int{20, 100, 200, 400},
		Units:         "сторінок",
		Origin:        "generator",
		ObtainedAt:    time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC),
	}
	if err := ValidateDataset(dataset); err == nil {
		t.Fatal("кількість 4 повинна бути відхилена")
	}
	dataset.Count = 101
	dataset.Pages = make([]int, 101)
	for i := range dataset.Pages {
		dataset.Pages[i] = 20
	}
	if err := ValidateDataset(dataset); err == nil {
		t.Fatal("кількість 101 повинна бути відхилена")
	}
}
