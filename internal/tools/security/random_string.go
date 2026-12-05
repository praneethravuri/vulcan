package security

import (
	"context"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func randomString(ctx context.Context, in registry.Input) (registry.Output, error) {
	return passwordGenerator(ctx, in)
}
