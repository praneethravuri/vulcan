package data

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jsonToSQL(_ context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var rows []map[string]any
	if err := decodeJSONInto(s, &rows); err != nil {
		return registry.Output{}, err
	}
	columns := make(map[string]struct{})
	for i, row := range rows {
		if row == nil {
			return registry.Output{}, fmt.Errorf("row %d must be a JSON object", i+1)
		}
		for key := range row {
			columns[key] = struct{}{}
		}
	}
	if len(columns) == 0 {
		return registry.Output{}, fmt.Errorf("need at least one JSON object with fields")
	}
	keys := make([]string, 0, len(columns))
	for key := range columns {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	quotedColumns := make([]string, len(keys))
	for i, key := range keys {
		quotedColumns[i] = sqlIdentifier(key)
	}
	table := sqlIdentifier(toolutil.Flag(in, "table", "data"))
	prefix := fmt.Sprintf("INSERT INTO %s (%s) VALUES (", table, strings.Join(quotedColumns, ", "))
	var b strings.Builder
	values := make([]string, len(keys))
	for _, row := range rows {
		for i, key := range keys {
			value, ok := row[key]
			if !ok {
				values[i] = "NULL"
				continue
			}
			encoded, err := jsonSQLValue(value)
			if err != nil {
				return registry.Output{}, err
			}
			values[i] = encoded
		}
		b.WriteString(prefix)
		b.WriteString(strings.Join(values, ", "))
		b.WriteString(");\n")
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func jsonSQLValue(value any) (string, error) {
	switch v := value.(type) {
	case nil:
		return "NULL", nil
	case bool:
		if v {
			return "TRUE", nil
		}
		return "FALSE", nil
	case json.Number:
		return v.String(), nil
	case string:
		return sqlStringLiteral(v), nil
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return sqlStringLiteral(string(encoded)), nil
	}
}

func sqlIdentifier(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func sqlStringLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
