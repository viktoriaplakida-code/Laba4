package analyzer

import (
	"reflect"
	"testing"
)

func TestBookDatasetAnalyze(t *testing.T) {
	tests := []struct {
		name           string
		category       string
		pages          []int
		wantCount      int
		wantSum        int
		wantMin        int
		wantMax        int
		wantAverage    float64
		wantCategories []CategoryCount
		wantRepeats    []RepeatCount
		wantError      bool
	}{
		{
			name:        "коректний набір із повторами",
			category:    "Навчальні",
			pages:       []int{150, 151, 400, 401, 800, 801, 150, 200},
			wantCount:   8,
			wantSum:     3053,
			wantMin:     150,
			wantMax:     801,
			wantAverage: 381.625,
			wantCategories: []CategoryCount{
				{Name: "Короткі", Range: "20–150", Count: 2},
				{Name: "Середні", Range: "151–400", Count: 3},
				{Name: "Великі", Range: "401–800", Count: 2},
				{Name: "Дуже великі", Range: "801–2000", Count: 1},
			},
			wantRepeats: []RepeatCount{{Pages: 150, Count: 2}},
		},
		{
			name:        "граничні значення категорій",
			category:    "Навчальні",
			pages:       []int{150, 151, 400, 401, 800, 801},
			wantCount:   6,
			wantSum:     2703,
			wantMin:     150,
			wantMax:     801,
			wantAverage: 450.5,
			wantCategories: []CategoryCount{
				{Name: "Короткі", Range: "20–150", Count: 1},
				{Name: "Середні", Range: "151–400", Count: 2},
				{Name: "Великі", Range: "401–800", Count: 2},
				{Name: "Дуже великі", Range: "801–2000", Count: 1},
			},
			wantRepeats: nil,
		},
		{
			name:        "набір без повторів",
			category:    "Різні",
			pages:       []int{20, 150, 151, 400, 401, 800, 801, 2000},
			wantCount:   8,
			wantSum:     4723,
			wantMin:     20,
			wantMax:     2000,
			wantAverage: 590.375,
			wantCategories: []CategoryCount{
				{Name: "Короткі", Range: "20–150", Count: 2},
				{Name: "Середні", Range: "151–400", Count: 2},
				{Name: "Великі", Range: "401–800", Count: 2},
				{Name: "Дуже великі", Range: "801–2000", Count: 2},
			},
			wantRepeats: nil,
		},
		{
			name:      "порожній або недостатній набір",
			category:  "Навчальні",
			pages:     []int{20, 100, 200, 400},
			wantError: true,
		},
		{
			name:      "значення поза предметним діапазоном",
			category:  "Навчальні",
			pages:     []int{20, 100, 200, 400, 2001},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataset, err := NewBookDataset(tt.category, tt.pages)
			if tt.wantError {
				if err == nil {
					t.Fatalf("очікувалась помилка, отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			report, err := dataset.Analyze()
			if err != nil {
				t.Fatalf("неочікувана помилка аналізу: %v", err)
			}
			if report.Count != tt.wantCount {
				t.Errorf("Count: очікувано %d, отримано %d", tt.wantCount, report.Count)
			}
			if report.Sum != tt.wantSum {
				t.Errorf("Sum: очікувано %d, отримано %d", tt.wantSum, report.Sum)
			}
			if report.Min != tt.wantMin {
				t.Errorf("Min: очікувано %d, отримано %d", tt.wantMin, report.Min)
			}
			if report.Max != tt.wantMax {
				t.Errorf("Max: очікувано %d, отримано %d", tt.wantMax, report.Max)
			}
			if report.Average != tt.wantAverage {
				t.Errorf("Average: очікувано %.3f, отримано %.3f", tt.wantAverage, report.Average)
			}
			if !reflect.DeepEqual(report.Categories, tt.wantCategories) {
				t.Errorf("Categories: очікувано %#v, отримано %#v", tt.wantCategories, report.Categories)
			}
			if !reflect.DeepEqual(report.Repeats, tt.wantRepeats) {
				t.Errorf("Repeats: очікувано %#v, отримано %#v", tt.wantRepeats, report.Repeats)
			}
		})
	}
}
