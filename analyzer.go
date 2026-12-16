package analyzer

import (
	"errors"
	"sort"
)

const (
	MinPages = 20
	MaxPages = 2000
)

type BookDataset struct {
	category string
	Pages    []int
}

func (d BookDataset) Subject() string {
	return d.category
}

type CategoryCount struct {
	Name  string
	Range string
	Count int
}

type RepeatCount struct {
	Pages int
	Count int
}

type BookReport struct {
	Count      int
	Sum        int
	Min        int
	Max        int
	Average    float64
	Pages      []int
	Categories []CategoryCount
	Repeats    []RepeatCount
}

func NewBookDataset(category string, pages []int) (*BookDataset, error) {
	if len(pages) < 5 || len(pages) > 100 {
		return nil, errors.New("кількість значень має бути від 5 до 100")
	}
	if category == "" {
		return nil, errors.New("жанр книг не може бути порожнім")
	}
	for _, value := range pages {
		if value < MinPages || value > MaxPages {
			return nil, errors.New("кількість сторінок має бути в межах 20–2000")
		}
	}

	copyPages := make([]int, len(pages))
	copy(copyPages, pages)
	return &BookDataset{category: category, Pages: copyPages}, nil
}

func CategoryName(pages int) string {
	switch {
	case pages <= 150:
		return "Коротка"
	case pages <= 400:
		return "Середня"
	case pages <= 800:
		return "Велика"
	default:
		return "Дуже велика"
	}
}

func (d BookDataset) Analyze() (BookReport, error) {
	if len(d.Pages) < 5 || len(d.Pages) > 100 {
		return BookReport{}, errors.New("кількість значень має бути від 5 до 100")
	}
	report := BookReport{
		Count: len(d.Pages),
		Pages: append([]int(nil), d.Pages...),
		Min:   d.Pages[0],
		Max:   d.Pages[0],
	}
	for _, pages := range d.Pages {
		report.Sum += pages
		if pages < report.Min {
			report.Min = pages
		}
		if pages > report.Max {
			report.Max = pages
		}
	}
	report.Average = float64(report.Sum) / float64(report.Count)
	report.Categories = d.CategoryCounts()
	report.Repeats = d.RepeatCounts()
	return report, nil
}

func (d BookDataset) CategoryCounts() []CategoryCount {
	result := []CategoryCount{
		{Name: "Короткі", Range: "20–150", Count: 0},
		{Name: "Середні", Range: "151–400", Count: 0},
		{Name: "Великі", Range: "401–800", Count: 0},
		{Name: "Дуже великі", Range: "801–2000", Count: 0},
	}
	for _, pages := range d.Pages {
		switch {
		case pages <= 150:
			result[0].Count++
		case pages <= 400:
			result[1].Count++
		case pages <= 800:
			result[2].Count++
		default:
			result[3].Count++
		}
	}
	return result
}

func (d BookDataset) RepeatCounts() []RepeatCount {
	frequencies := make(map[int]int)
	for _, pages := range d.Pages {
		frequencies[pages]++
	}
	values := make([]int, 0)
	for pages, count := range frequencies {
		if count > 1 {
			values = append(values, pages)
		}
	}
	sort.Ints(values)
	var result []RepeatCount
	for _, pages := range values {
		result = append(result, RepeatCount{Pages: pages, Count: frequencies[pages]})
	}
	return result
}
