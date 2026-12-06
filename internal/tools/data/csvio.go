package data

import (
	"encoding/csv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func readCSV(in registry.Input, comma rune) ([][]string, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(strings.NewReader(s))
	r.Comma = comma
	return r.ReadAll()
}

func writeCSV(rows [][]string, comma rune, contentType string) registry.Output {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = comma
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: contentType}
}
