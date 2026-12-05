package files

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func fileCompare(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) != 2 {
		return registry.Output{}, fmt.Errorf("file-compare requires exactly two path arguments")
	}
	a, err := os.ReadFile(in.Args[0])
	if err != nil {
		return registry.Output{}, fmt.Errorf("read %s: %w", in.Args[0], err)
	}
	b, err := os.ReadFile(in.Args[1])
	if err != nil {
		return registry.Output{}, fmt.Errorf("read %s: %w", in.Args[1], err)
	}
	identical := bytes.Equal(a, b)
	msg := "different\n"
	if identical {
		msg = "identical\n"
	}
	return registry.Output{
		Stdout:      msg,
		ContentType: "text/plain",
		Meta: map[string]any{
			"identical": identical,
			"a_bytes":   len(a),
			"b_bytes":   len(b),
			"a":         in.Args[0],
			"b":         in.Args[1],
		},
	}, nil
}
