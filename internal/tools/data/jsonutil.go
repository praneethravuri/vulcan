package data

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type yamlIntDigits string

func (d yamlIntDigits) MarshalYAML() (any, error) {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: string(d)}, nil
}

func decodeJSONStrict(s string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}
	if rest := strings.TrimSpace(s[dec.InputOffset():]); rest != "" {
		return nil, fmt.Errorf("invalid json: trailing data after first value")
	}
	return v, nil
}

func convertJSONNumbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		if u, err := strconv.ParseUint(string(x), 10, 64); err == nil {
			return u
		}
		s := string(x)
		if !strings.ContainsAny(s, ".eE") {
			return yamlIntDigits(s)
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
		return s
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[k] = convertJSONNumbers(val)
		}
		return m
	case []any:
		for i := range x {
			x[i] = convertJSONNumbers(x[i])
		}
		return x
	default:
		return v
	}
}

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
