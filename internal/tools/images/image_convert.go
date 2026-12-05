package images

import (
	"context"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageConvert(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	format := strings.ToLower(toolutil.Flag(in, "format", ""))
	if format == "" {
		return registry.Output{}, fmt.Errorf("--format is required (png|jpeg|jpg|gif)")
	}
	switch format {
	case "png", "jpeg", "jpg", "gif":
	case "webp", "avif":
		return registry.Output{}, fmt.Errorf("unsupported format %q (stdlib supports png|jpeg|gif only; webp/avif not available)", format)
	default:
		return registry.Output{}, fmt.Errorf("unsupported format %q (png|jpeg|jpg|gif)", format)
	}
	if format == "jpg" {
		format = "jpeg"
	}
	return emitImage(in, img, format, map[string]any{"format": format})
}
