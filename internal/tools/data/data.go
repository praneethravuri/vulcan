package data

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/toolutil"
	"gopkg.in/yaml.v3"
)

// Register wave-1 data tools.
func Register(reg *registry.Registry) {
	reg.MustRegister("json-formatter", jsonFormatter)
	reg.MustRegister("json-validator", jsonValidator)
	reg.MustRegister("json-minifier", jsonMinifier)
	reg.MustRegister("csv-to-json", csvToJSON)
	reg.MustRegister("yaml-json", yamlJSON)
}

func jsonFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	if toolutil.Flag(in, "minify", "false") == "true" {
		return minifyJSON(s)
	}
	indentN, err := strconv.Atoi(toolutil.Flag(in, "indent", "2"))
	if err != nil || indentN < 0 || indentN > 8 {
		return registry.Output{}, fmt.Errorf("invalid --indent")
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, fmt.Errorf("invalid json: %w", err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", strings.Repeat(" ", indentN))
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return registry.Output{}, err
	}
	out := strings.TrimSuffix(buf.String(), "\n")
	return registry.Output{Stdout: out + "\n", ContentType: "application/json"}, nil
}

func jsonMinifier(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return minifyJSON(s)
}

func minifyJSON(s string) (registry.Output, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(strings.TrimSpace(s))); err != nil {
		return registry.Output{}, fmt.Errorf("invalid json: %w", err)
	}
	before := len(s)
	after := buf.Len()
	return registry.Output{
		Stdout:      buf.String() + "\n",
		ContentType: "application/json",
		Meta:        map[string]any{"bytes_before": before, "bytes_after": after, "saved": before - after},
	}, nil
}

func jsonValidator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var v any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return registry.Output{}, fmt.Errorf("invalid json: %w", err)
	}
	return registry.Output{
		Stdout:      "valid\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"valid": true},
	}, nil
}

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

func yamlJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	to := strings.ToLower(toolutil.Flag(in, "to", "json"))
	switch to {
	case "json":
		var v any
		if err := yaml.Unmarshal([]byte(s), &v); err != nil {
			return registry.Output{}, fmt.Errorf("invalid yaml: %w", err)
		}
		v = convertMapKeys(v)
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
	case "yaml", "yml":
		var v any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			return registry.Output{}, fmt.Errorf("invalid json: %w", err)
		}
		b, err := yaml.Marshal(v)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: string(b), ContentType: "application/yaml"}, nil
	default:
		return registry.Output{}, fmt.Errorf("--to must be json or yaml")
	}
}

// convertMapKeys normalizes yaml map[any]any into map[string]any for JSON.
func convertMapKeys(v any) any {
	switch x := v.(type) {
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[fmt.Sprint(k)] = convertMapKeys(val)
		}
		return m
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[k] = convertMapKeys(val)
		}
		return m
	case []any:
		for i := range x {
			x[i] = convertMapKeys(x[i])
		}
		return x
	default:
		return v
	}
}
