package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jsonMinifier(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return minifyJSON(s)
}

func minifyJSON(s string) (registry.Output, error) {
	if _, err := decodeJSONStrict(s); err != nil {
		return registry.Output{}, err
	}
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
