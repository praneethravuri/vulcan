package developer

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func queryStringParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	if u, err := url.Parse(s); err == nil && u.RawQuery != "" {
		s = u.RawQuery
	} else {
		s = strings.TrimPrefix(s, "?")
	}
	v, err := url.ParseQuery(s)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	for k, vals := range v {
		for _, val := range vals {
			fmt.Fprintf(&b, "%s=%s\n", k, val)
		}
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}
