package text

import (
	"context"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func findReplace(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	find := toolutil.Flag(in, "find", "")
	if find == "" {
		return registry.Output{}, fmt.Errorf("--find is required")
	}
	repl := toolutil.Flag(in, "replace", "")
	out := strings.ReplaceAll(s, find, repl)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta:        map[string]any{"replacements": strings.Count(s, find)},
	}, nil
}
