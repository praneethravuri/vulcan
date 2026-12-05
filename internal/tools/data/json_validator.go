package data

import (
	"context"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jsonValidator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	if _, err := decodeJSONStrict(s); err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      "valid\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"valid": true},
	}, nil
}
