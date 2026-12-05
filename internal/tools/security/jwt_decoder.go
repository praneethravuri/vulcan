package security

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jwtDecoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return registry.Output{}, fmt.Errorf("jwt must have at least header.payload")
	}
	header, err := decodeJWTPart(parts[0])
	if err != nil {
		return registry.Output{}, fmt.Errorf("header: %w", err)
	}
	payload, err := decodeJWTPart(parts[1])
	if err != nil {
		return registry.Output{}, fmt.Errorf("payload: %w", err)
	}
	result := map[string]any{
		"header":  header,
		"payload": payload,
	}
	if len(parts) > 2 {
		result["signature"] = parts[2]
	}
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func decodeJWTPart(part string) (any, error) {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(part)
		if err != nil {
			return nil, err
		}
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}
