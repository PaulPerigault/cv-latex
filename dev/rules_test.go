package main

import (
	"strings"
	"testing"

	"github.com/PaulPerigault/cv-latex/dev/pdf"
)

// header construit une page à la forme d'un CV : nom, titre, puis corps.
func header(title, body string) pdf.Page {
	return pdf.Page{{Size: 24.8, Text: "Paul Perigault"}, {Size: 11.955, Text: " " + title}, {Size: 9.963, Text: " " + body}}
}

func TestViolations(t *testing.T) {
	good := header("Apprenti DevOps, élève-ingénieur ESIEA", "Cycle ingénieur en alternance")
	tests := []struct {
		name  string
		pages []pdf.Page
		log   string
		want  string // vide si le document doit passer
	}{
		{"valid french", []pdf.Page{good}, "ok", ""},
		{"valid english", []pdf.Page{header("DevOps Apprentice, ESIEA engineering student", "engineer")}, "ok", ""},
		{"two pages", []pdf.Page{good, good}, "ok", "2 pages"},
		{"overfull", []pdf.Page{good}, `Overfull \hbox (3.2pt too wide)`, "Overfull"},
		{"small text", []pdf.Page{append(good[:3:3], pdf.Run{Size: 8.966, Text: " petit"})}, "ok", "petit"},
		{"em dash", []pdf.Page{header("Apprenti DevOps", "a \u2014 b")}, "ok", "cadratin"},
		{"devsecops", []pdf.Page{header("Apprenti DevOps", "DevSecOps")}, "ok", "DevSecOps"},
		{"devsecops split", []pdf.Page{header("Apprenti DevOps", "devsec- ops")}, "ok", "DevSecOps"},
		{"engineer title", []pdf.Page{header("Ingénieur DevOps", "x")}, "ok", "titre"},
		{"engineer title after student", []pdf.Page{header("élève-ingénieur, ingénieur cloud", "x")}, "ok", "titre"},
		{"english engineer title", []pdf.Page{header("Cloud Engineer", "x")}, "ok", "titre"},
		{"no title found", []pdf.Page{{{Size: 9.963, Text: "x"}}}, "ok", "introuvable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(violations(pdf.Document{Pages: tt.pages}, []byte(tt.log)), "\n")
			if tt.want == "" && got != "" {
				t.Errorf("unexpected: %s", got)
			}
			if tt.want != "" && !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want it to mention %q", got, tt.want)
			}
		})
	}
}
