package main

import (
	"bytes"
	"embed"
	"html/template"
	"time"

	"github.com/viktoriaplakida-code/laba3/analyzer"
)

//go:embed report.html
var reportTemplateFiles embed.FS

type RenderData struct {
	Title       string
	VariantID   string
	VariantName string
	Subject     string
	Origin      string
	RunMode     string
	ObtainedAt  time.Time
	GeneratedAt time.Time
	Pages       []int
	Units       string
	Report      analyzer.BookReport
	Seed        *int64
	SeedText    string
	HasSeed     bool
}

func RenderReport(data RenderData) ([]byte, error) {
	funcs := template.FuncMap{
		"plusOne": func(index int) int {
			return index + 1
		},
		"categoryName": analyzer.CategoryName,
	}
	tmpl, err := template.New("report.html").Funcs(funcs).ParseFS(reportTemplateFiles, "report.html")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
