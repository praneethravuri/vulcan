package developer

import (
	"context"
	"net/url"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func urlEncoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: url.QueryEscape(s) + "\n", ContentType: "text/plain"}, nil
}
