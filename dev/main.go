// La commande dev prépare, nettoie et contrôle le dossier de sortie des CV.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/PaulPerigault/cv-latex/dev/pdf"
)

const usage = "usage : dev prepare|clean|check <racine du dépôt>"

var (
	versions  = []string{"cv-entreprise", "cv-ecole", "cv-en"}
	auxiliary = []string{"aux", "log", "out", "toc", "fls", "fdb_latexmk"}
)

type fileSystem interface {
	MkdirAll(string) error
	ReadFile(string) ([]byte, error)
	Glob(string) ([]string, error)
	Remove(string) error
}

type disk struct{}

func (disk) MkdirAll(dir string) error             { return os.MkdirAll(dir, 0o755) }
func (disk) ReadFile(path string) ([]byte, error)  { return os.ReadFile(path) }
func (disk) Glob(pattern string) ([]string, error) { return filepath.Glob(pattern) }
func (disk) Remove(path string) error              { return os.Remove(path) }

type app struct {
	fs   fileSystem
	read func([]byte) (pdf.Document, error)
	out  io.Writer
}

func (a app) run(args []string) error {
	if len(args) != 2 {
		return errors.New(usage)
	}
	out := filepath.Join(args[1], "out")
	switch args[0] {
	case "prepare":
		return a.fs.MkdirAll(out)
	case "clean":
		return a.clean(out)
	case "check":
		return a.check(out)
	}
	return errors.New(usage)
}

func (a app) clean(out string) error {
	for _, ext := range auxiliary {
		found, err := a.fs.Glob(filepath.Join(out, "*."+ext))
		if err != nil {
			return err
		}
		for _, path := range found {
			if err := a.fs.Remove(path); err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	if err := (app{fs: disk{}, read: pdf.Read, out: os.Stdout}).run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
