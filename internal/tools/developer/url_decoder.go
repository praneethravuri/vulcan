package developer

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func urlDecoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := url.QueryUnescape(strings.TrimSpace(s))
	if err != nil {
		return registry.Output{}, fmt.Errorf("url decode: %w", err)
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}
