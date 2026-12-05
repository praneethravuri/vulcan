package developer

import (
	"context"
	"encoding/base64"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func base64Encode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out := base64.StdEncoding.EncodeToString([]byte(s))
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}
