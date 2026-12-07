package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

// check signale toutes les anomalies de toutes les versions avant d'échouer.
func (a app) check(out string) error {
	failed := false
	for _, v := range versions {
		found := a.checkVersion(filepath.Join(out, v))
		if len(found) == 0 {
			fmt.Fprintf(a.out, "%s : ok\n", v)
			continue
		}
		failed = true
		for _, violation := range found {
			fmt.Fprintf(a.out, "%s : %s\n", v, violation)
		}
	}
	if failed {
		return errors.New("contrôle des PDF en échec")
	}
	return nil
}

func (a app) checkVersion(base string) []string {
	log, err := a.fs.ReadFile(base + ".log")
	if err != nil {
		return []string{fmt.Sprintf("journal illisible : %v", err)}
	}
	data, err := a.fs.ReadFile(base + ".pdf")
	if err != nil {
		return []string{fmt.Sprintf("PDF illisible : %v", err)}
	}
	doc, err := a.read(data)
	if err != nil {
		return []string{fmt.Sprintf("PDF illisible : %v", err)}
	}
	return violations(doc, log)
}
