package developer

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func utmBuilder(ctx context.Context, in registry.Input) (registry.Output, error) {
	base := toolutil.Flag(in, "url", "")
	if base == "" {
		s, err := toolutil.ReadText(in)
		if err != nil {
			return registry.Output{}, fmt.Errorf("--url is required")
		}
		base = strings.TrimSpace(s)
	}
	u, err := url.Parse(base)
	if err != nil {
		return registry.Output{}, err
	}
	q := u.Query()
	for _, k := range []string{"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content"} {
		if v := toolutil.Flag(in, strings.TrimPrefix(k, "utm_"), ""); v != "" {
			q.Set(k, v)
		}
		if v := toolutil.Flag(in, k, ""); v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return registry.Output{Stdout: u.String() + "\n", ContentType: "text/plain"}, nil
}
