package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
	"gopkg.in/yaml.v3"
)

func yamlJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	to := strings.ToLower(toolutil.Flag(in, "to", "json"))
	switch to {
	case "json":
		v, err := decodeYAMLSingle(s)
		if err != nil {
			return registry.Output{}, err
		}
		v = convertMapKeys(v)
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
	case "yaml", "yml":
		v, err := decodeJSONStrict(s)
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid json: %w", err)
		}
		v = convertJSONNumbers(v)
		b, err := yaml.Marshal(v)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: string(b), ContentType: "application/yaml"}, nil
	default:
		return registry.Output{}, fmt.Errorf("--to must be json or yaml")
	}
}

func decodeYAMLSingle(s string) (any, error) {
	dec := yaml.NewDecoder(strings.NewReader(s))
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid yaml: %w", err)
	}
	var extra any
	err := dec.Decode(&extra)
	if err == nil {
		return nil, fmt.Errorf("multi-document yaml is not supported")
	}
	if err != io.EOF {
		return nil, fmt.Errorf("invalid yaml: %w", err)
	}
	return v, nil
}
