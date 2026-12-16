package main

import (
	"bytes"
	"database/sql"
	"html/template"
	"strings"
	"testing"
)

func TestTemplatesRender(t *testing.T) {
	tests := []struct {
		name string
		file string
		data any
		want []string
	}{
		{
			"root", "root.html", struct {
				PageTitle string
				Wines     []Wine
			}{"Wineyard", []Wine{
				{Id: 1, Title: "Dry wine", Grape: sql.NullString{String: "Pinot Noir", Valid: true}, Sweetness: sql.NullFloat64{Float64: 3.99, Valid: true}},
				{Id: 2, Title: "Off-dry wine", Sweetness: sql.NullFloat64{Float64: 4, Valid: true}},
				{Id: 3, Title: "Medium-sweet wine", Sweetness: sql.NullFloat64{Float64: 12, Valid: true}},
				{Id: 4, Title: "Sweet wine", Sweetness: sql.NullFloat64{Float64: 45, Valid: true}},
				{Id: 5, Title: "Unrated sweetness", Grape: sql.NullString{String: "   ", Valid: true}, Producer: sql.NullString{String: "", Valid: true}, Origin: sql.NullString{String: "   ", Valid: true}},
				{Id: 6, Title: "Invalid low sweetness", Sweetness: sql.NullFloat64{Float64: -0.01, Valid: true}},
				{Id: 7, Title: "Invalid high sweetness", Sweetness: sql.NullFloat64{Float64: 300.01, Valid: true}},
			}},
			[]string{`aria-label="Dry"`, `aria-label="Off-dry"`, `aria-label="Medium-sweet"`, `aria-label="Sweet"`},
		},
		{"add-get", "add.html", nil, nil},
		{"add-success", "add.html", struct{ Success bool }{true}, nil},
		{"edit", "edit.html", struct {
			PageTitle string
			Wines     Wine
			Success   bool
		}{"Edit wine", Wine{Title: "Test wine", Grape: sql.NullString{String: "Pinot Noir", Valid: true}}, false}, nil},
		{"edit-success", "edit.html", struct{ Success bool }{true}, nil},
		{"delete", "delete.html", struct {
			PageTitle string
			Success   bool
		}{"Remove wine", true}, nil},
		{"delete-failure", "delete.html", struct {
			PageTitle string
			Success   bool
		}{"Remove wine", false}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := template.New(tt.file).Funcs(rootTemplateFuncs).ParseFiles("Templates/" + tt.file)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := tmpl.Execute(&output, tt.data); err != nil {
				t.Fatal(err)
			}
			for _, text := range tt.want {
				if !strings.Contains(output.String(), text) {
					t.Errorf("rendered template does not contain %q", text)
				}
			}
			if tt.name == "root" {
				rendered := output.String()
				if got := strings.Count(rendered, `class="sweetness-icon sweetness-`); got != 4 {
					t.Errorf("got %d sweetness category icons, want 4", got)
				}
				if strings.Contains(rendered, "Not dry") || strings.Contains(rendered, "Unknown") {
					t.Error("unclassified wines should not display a negative or unknown category")
				}
				start := strings.Index(rendered, `<h2 class="wine-title">Unrated sweetness</h2>`)
				if start < 0 {
					t.Fatal("could not find unrated wine card")
				}
				end := strings.Index(rendered[start:], "</article>")
				if end < 0 {
					t.Fatal("could not find unrated wine card")
				}
				card := rendered[start : start+end]
				if strings.Contains(card, "detail-label") || strings.Contains(card, "wine-origin") {
					t.Error("empty wine details should not render placeholders")
				}
			}
		})
	}
}
