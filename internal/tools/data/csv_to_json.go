package data

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func csvToJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, fmt.Errorf("csv parse: %w", err)
	}
	if len(rows) == 0 {
		return registry.Output{Stdout: "[]\n", ContentType: "application/json"}, nil
	}
	headers := rows[0]
	seen := make(map[string]struct{}, len(headers))
	for _, h := range headers {
		if h == "" {
			return registry.Output{}, fmt.Errorf("empty csv header")
		}
		if _, ok := seen[h]; ok {
			return registry.Output{}, fmt.Errorf("duplicate csv header %q", h)
		}
		seen[h] = struct{}{}
	}
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		m := make(map[string]string, len(headers))
		for i, h := range headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			m[h] = val
		}
		out = append(out, m)
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json", Meta: map[string]any{"rows": len(out)}}, nil
}
