package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PaulPerigault/cv-latex/dev/pdf"
)

// minSize : 10 pt TeX en points PDF (9,963), moins une marge d'arrondi.
const minSize = 9.95

var (
	student  = regexp.MustCompile(`élèves?[- ]\s*ingénieure?s?`)
	engineer = regexp.MustCompile(`ingénieur|ingenieur|engineer($|[^a-z])`)
	joined   = strings.NewReplacer(" ", "", "-", "")
)

func violations(doc pdf.Document, log []byte) []string {
	var found []string
	if len(doc.Pages) != 1 {
		found = append(found, fmt.Sprintf("%d pages au lieu d'une", len(doc.Pages)))
	}
	if bytes.Contains(log, []byte("Overfull")) {
		found = append(found, "Overfull dans le journal")
	}
	var text strings.Builder
	for _, page := range doc.Pages {
		for _, run := range page {
			if run.Size < minSize && strings.TrimSpace(run.Text) != "" {
				found = append(found, fmt.Sprintf("texte à %.2f pt PDF : %q", run.Size, strings.TrimSpace(run.Text)))
			}
		}
		text.WriteString(page.Text() + " ")
	}
	if strings.ContainsRune(text.String(), '\u2014') {
		found = append(found, "tiret cadratin")
	}
	if strings.Contains(joined.Replace(strings.ToLower(text.String())), "devsecops") {
		found = append(found, "« DevSecOps »")
	}
	if len(doc.Pages) > 0 {
		found = append(found, titleViolations(doc.Pages[0])...)
	}
	return found
}

// titleViolations contrôle le titre d'en-tête : le texte imprimé plus grand que
// le corps et plus petit que le nom.
func titleViolations(page pdf.Page) []string {
	largest := 0.0
	for _, run := range page {
		largest = max(largest, run.Size)
	}
	var title strings.Builder
	for _, run := range page {
		if run.Size > minSize+0.5 && run.Size < largest-0.5 {
			title.WriteString(run.Text)
		}
	}
	if title.Len() == 0 {
		return []string{"titre d'en-tête introuvable"}
	}
	lower := strings.ToLower(title.String())
	if engineer.MatchString(student.ReplaceAllString(lower, "")) {
		return []string{fmt.Sprintf("« Ingénieur » dans le titre d'en-tête : %q", strings.TrimSpace(title.String()))}
	}
	return nil
}
