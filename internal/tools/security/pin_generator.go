package security

import (
	"context"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func pinGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	length, err := positiveInt(in, "length", "6")
	if err != nil {
		return registry.Output{}, err
	}
	out, err := randomFrom("0123456789", length)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"length": length}}, nil
}
