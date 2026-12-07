package main

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PaulPerigault/cv-latex/dev/pdf"
)

type memFS struct {
	files map[string]string
	dirs  []string
}

func (m *memFS) MkdirAll(dir string) error { m.dirs = append(m.dirs, dir); return nil }

func (m *memFS) ReadFile(path string) ([]byte, error) {
	if content, ok := m.files[path]; ok {
		return []byte(content), nil
	}
	return nil, fs.ErrNotExist
}

func (m *memFS) Glob(pattern string) ([]string, error) {
	var found []string
	for path := range m.files {
		if ok, err := filepath.Match(pattern, path); err != nil {
			return nil, err
		} else if ok {
			found = append(found, path)
		}
	}
	return found, nil
}

func (m *memFS) Remove(path string) error { delete(m.files, path); return nil }

func built() map[string]string {
	files := map[string]string{}
	for _, v := range versions {
		files[filepath.Join("r", "out", v+".pdf")] = "pdf"
		files[filepath.Join("r", "out", v+".log")] = "ok"
	}
	return files
}

func fakeRead(data []byte) (pdf.Document, error) {
	if string(data) != "pdf" {
		return pdf.Document{}, errors.New("illisible")
	}
	return pdf.Document{Pages: []pdf.Page{header("Apprenti DevOps", "x")}}, nil
}

func TestRunCheck(t *testing.T) {
	log := filepath.Join("r", "out", "cv-en.log")
	doc := filepath.Join("r", "out", "cv-ecole.pdf")
	tests := []struct {
		name   string
		change func(map[string]string)
		want   string // vide si le contrôle doit réussir
	}{
		{"all good", func(map[string]string) {}, ""},
		{"missing log never passes", func(f map[string]string) { delete(f, log) }, "cv-en"},
		{"missing pdf", func(f map[string]string) { delete(f, doc) }, "cv-ecole"},
		{"unreadable pdf", func(f map[string]string) { f[doc] = "?" }, "illisible"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := built()
			tt.change(files)
			var out strings.Builder
			err := app{fs: &memFS{files: files}, read: fakeRead, out: &out}.run([]string{"check", "r"})
			if tt.want == "" {
				if err != nil || strings.Count(out.String(), "ok") != len(versions) {
					t.Fatalf("err = %v, out = %q", err, out.String())
				}
				return
			}
			if err == nil || !strings.Contains(out.String(), tt.want) {
				t.Fatalf("err = %v, out = %q, want %q", err, out.String(), tt.want)
			}
		})
	}
}

func TestRunWorkspace(t *testing.T) {
	out := func(name string) string { return filepath.Join("r", "out", name) }
	tests := []struct {
		name    string
		args    []string
		kept    []string
		dirs    []string
		wantErr bool
	}{
		{"prepare", []string{"prepare", "r"}, []string{out("a.log"), out("a.pdf")}, []string{filepath.Join("r", "out")}, false},
		{"clean keeps pdf", []string{"clean", "r"}, []string{out("a.pdf")}, nil, false},
		{"unknown command", []string{"nope", "r"}, []string{out("a.log"), out("a.pdf")}, nil, true},
		{"missing root", []string{"check"}, []string{out("a.log"), out("a.pdf")}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &memFS{files: map[string]string{out("a.log"): "", out("a.pdf"): ""}}
			err := app{fs: m, read: fakeRead, out: &strings.Builder{}}.run(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			var kept []string
			for path := range m.files {
				kept = append(kept, path)
			}
			slices.Sort(kept)
			if !slices.Equal(kept, tt.kept) || !slices.Equal(m.dirs, tt.dirs) {
				t.Errorf("kept = %v, dirs = %v", kept, m.dirs)
			}
		})
	}
}
