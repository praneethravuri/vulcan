package developer

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func urlParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse url: %w", err)
	}
	if u.Scheme == "" && u.Host == "" && u.Path == "" {
		return registry.Output{}, fmt.Errorf("invalid url %q", s)
	}
	query := u.RawQuery
	out := fmt.Sprintf("scheme: %s\nhost: %s\npath: %s\nquery: %s\nfragment: %s\n",
		u.Scheme, u.Host, u.Path, query, u.Fragment)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"scheme":   u.Scheme,
			"host":     u.Host,
			"path":     u.Path,
			"query":    query,
			"fragment": u.Fragment,
			"user":     u.User.String(),
		},
	}, nil
}
