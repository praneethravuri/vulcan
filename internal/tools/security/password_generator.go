package security

import (
	"context"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func passwordGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	length, err := positiveInt(in, "length", "16")
	if err != nil {
		return registry.Output{}, err
	}
	charsetName := toolutil.Flag(in, "charset", "alnum")
	set, err := charset(charsetName)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := randomFrom(set, length)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"length": length, "charset": charsetName}}, nil
}
