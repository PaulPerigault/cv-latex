// Package pdf lit dans une sortie de pdfTeX ce que le contrôle des CV demande :
// les pages, leur texte et la taille imprimée de chaque fragment.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// maxDepth borne la récursion dans l'arbre des pages et les XObjects.
const maxDepth = 16

// Run est un fragment de texte affiché à une taille donnée, en points PDF.
type Run struct {
	Size float64
	Text string
}

type Page []Run

func (p Page) Text() string {
	var b strings.Builder
	for _, r := range p {
		b.WriteString(r.Text)
	}
	return b.String()
}

type Document struct{ Pages []Page }

// Read échoue sur tout ce qu'il ne sait pas mesurer : aucun texte n'échappe
// au contrôle.
func Read(data []byte) (Document, error) {
	all, err := load(data)
	if err != nil {
		return Document{}, err
	}
	var doc Document
	for id := range all {
		if d := all.dict(id); d["Type"] == name("Catalog") {
			if err := doc.walk(all, d["Pages"], nil, 0); err != nil {
				return Document{}, err
			}
			break
		}
	}
	if len(doc.Pages) == 0 {
		return Document{}, errors.New("aucune page")
	}
	return doc, nil
}

func (doc *Document) walk(all objects, node any, inherited dict, depth int) error {
	d := all.dict(node)
	if d == nil || depth > maxDepth {
		return errors.New("arbre des pages invalide")
	}
	if res := all.dict(d["Resources"]); res != nil {
		inherited = res
	}
	if d["Type"] != name("Page") {
		kids, _ := all.resolve(d["Kids"]).([]any)
		for _, kid := range kids {
			if err := doc.walk(all, kid, inherited, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	content, err := contents(all, d["Contents"])
	if err != nil {
		return err
	}
	in := &interpreter{objects: all, res: inherited, state: state{ctm: identity}, text: identity}
	if err := in.run(content); err != nil {
		return fmt.Errorf("page %d : %w", len(doc.Pages)+1, err)
	}
	doc.Pages = append(doc.Pages, in.runs)
	return nil
}

func contents(all objects, v any) ([]byte, error) {
	parts, ok := all.resolve(v).([]any)
	if !ok {
		parts = []any{v}
	}
	var out bytes.Buffer
	for _, part := range parts {
		data, err := all.stream(part)
		if err != nil {
			return nil, err
		}
		out.Write(data)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}
