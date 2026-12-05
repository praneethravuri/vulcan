package data

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	jsonSchemaDraftURL = "https://json-schema.org/draft/2020-12/schema"
	jsonSchemaResource = "https://vulcan.local/schema.json"
)

func jsonSchema(ctx context.Context, in registry.Input) (registry.Output, error) {
	switch strings.ToLower(toolutil.Flag(in, "mode", "infer")) {
	case "infer":
		return inferJSONSchemaOutput(in)
	case "validate":
		return validateJSONSchemaOutput(in)
	default:
		return registry.Output{}, fmt.Errorf("--mode must be infer or validate")
	}
}

func inferJSONSchemaOutput(in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	v, err := decodeJSONStrict(s)
	if err != nil {
		return registry.Output{}, err
	}
	b, err := marshalJSON(inferJSONSchema(v))
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      string(b),
		ContentType: "application/json",
		Meta:        map[string]any{"draft": "2020-12", "mode": "infer"},
	}, nil
}

func validateJSONSchemaOutput(in registry.Input) (registry.Output, error) {
	schemaText, instanceText, err := readSchemaInputs(in)
	if err != nil {
		return registry.Output{}, err
	}
	draft, err := validateJSONSchema(schemaText, instanceText)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      "valid\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"valid": true, "draft": draft},
	}, nil
}

func readSchemaInputs(in registry.Input) (string, string, error) {
	stdin, err := readStdin(in)
	if err != nil {
		return "", "", err
	}
	switch {
	case len(in.Args) == 2:
		return in.Args[0], in.Args[1], nil
	case strings.TrimSpace(stdin) != "" && len(in.Args) == 1:
		return in.Args[0], stdin, nil
	default:
		return "", "", fmt.Errorf("json-schema validate requires a schema and an instance")
	}
}

func validateJSONSchema(schemaText, instanceText string) (string, error) {
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(schemaText))
	if err != nil {
		return "", fmt.Errorf("invalid schema json: %w", err)
	}
	inst, err := jsonschema.UnmarshalJSON(strings.NewReader(instanceText))
	if err != nil {
		return "", fmt.Errorf("invalid instance json: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	if err := compiler.AddResource(jsonSchemaResource, doc); err != nil {
		return "", err
	}
	sch, err := compiler.Compile(jsonSchemaResource)
	if err != nil {
		return "", fmt.Errorf("invalid schema: %w", err)
	}
	if err := sch.Validate(inst); err != nil {
		return "", err
	}
	return schemaDraftID(doc), nil
}

func schemaDraftID(doc any) string {
	m, ok := doc.(map[string]any)
	if !ok {
		return "2020-12"
	}
	raw, _ := m["$schema"].(string)
	switch {
	case strings.Contains(raw, "draft/2020-12"):
		return "2020-12"
	case strings.Contains(raw, "draft/2019-09"):
		return "2019-09"
	case strings.Contains(raw, "draft-07"):
		return "draft-07"
	case strings.Contains(raw, "draft-06"):
		return "draft-06"
	case strings.Contains(raw, "draft-04"):
		return "draft-04"
	default:
		return "2020-12"
	}
}

func inferJSONSchema(v any) map[string]any {
	sch := inferSchemaValue(v)
	sch["$schema"] = jsonSchemaDraftURL
	return sch
}

func inferSchemaValue(v any) map[string]any {
	switch x := v.(type) {
	case nil:
		return map[string]any{"type": "null"}
	case bool:
		return map[string]any{"type": "boolean"}
	case string:
		return map[string]any{"type": "string"}
	case json.Number:
		if !strings.ContainsAny(string(x), ".eE") {
			return map[string]any{"type": "integer"}
		}
		return map[string]any{"type": "number"}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		props := make(map[string]any, len(keys))
		for _, k := range keys {
			props[k] = inferSchemaValue(x[k])
		}
		sch := map[string]any{"type": "object", "properties": props}
		if len(keys) > 0 {
			sch["required"] = append([]string(nil), keys...)
		}
		return sch
	case []any:
		sch := map[string]any{"type": "array"}
		if len(x) == 0 {
			return sch
		}
		sch["items"] = mergeItemSchema(x)
		return sch
	default:
		return map[string]any{}
	}
}

func mergeItemSchema(items []any) any {
	var schemas []any
	for _, item := range items {
		sch := inferSchemaValue(item)
		if schemaSeen(schemas, sch) {
			continue
		}
		schemas = append(schemas, sch)
	}
	if len(schemas) == 1 {
		return schemas[0]
	}
	return map[string]any{"anyOf": schemas}
}

func schemaSeen(schemas []any, sch map[string]any) bool {
	for _, existing := range schemas {
		if reflect.DeepEqual(existing, sch) {
			return true
		}
	}
	return false
}
