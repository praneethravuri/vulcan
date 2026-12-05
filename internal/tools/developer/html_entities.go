package developer

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func htmlEntities(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "encode"))
	var out string
	switch mode {
	case "encode", "escape":
		out = html.EscapeString(s)
	case "decode", "unescape":
		out = html.UnescapeString(s)
	default:
		return registry.Output{}, fmt.Errorf("--mode must be encode or decode")
	}
	return registry.Output{
		Stdout:      out + "\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"mode": mode},
	}, nil
}
