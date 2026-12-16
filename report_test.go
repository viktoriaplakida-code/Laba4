package main

import (
	"strings"
	"testing"
	"time"

	"github.com/viktoriaplakida-code/laba3/analyzer"
)

func TestRenderReportEscapesSubjectAndHasNoRepeats(t *testing.T) {
	maliciousSubject := `<script>document.title='НЕБЕЗПЕЧНО'</script> <b>Тест</b> & "дані"`
	dataset, err := analyzer.NewBookDataset(maliciousSubject, []int{20, 150, 151, 400, 401})
	if err != nil {
		t.Fatal(err)
	}
	report, err := dataset.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	data, err := RenderReport(RenderData{
		Title:       "Звіт",
		VariantID:   "27",
		VariantName: "Книжковий каталог",
		Subject:     maliciousSubject,
		Origin:      "generator",
		RunMode:     "offline",
		ObtainedAt:  time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC),
		GeneratedAt: time.Date(2026, 12, 16, 11, 0, 0, 0, time.UTC),
		Pages:       dataset.Pages,
		Units:       "сторінок",
		Report:      report,
	})
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if strings.Contains(html, "<b>Тест</b>") || strings.Contains(html, "<script") {
		t.Fatalf("HTML містить небезпечну розмітку: %s", html)
	}
	if !strings.Contains(html, "&lt;b&gt;Тест&lt;/b&gt;") || !strings.Contains(html, "Повторів немає.") {
		t.Fatalf("екранування або повний стан звіту відсутні: %s", html)
	}
	if !strings.Contains(html, "<style>") || !strings.Contains(html, `lang="uk"`) {
		t.Fatal("звіт не є локально стилізованим українським документом")
	}
}
