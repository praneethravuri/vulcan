package utilities

import (
	"context"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func timestampConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unixTimestamp(ctx, in)
}
