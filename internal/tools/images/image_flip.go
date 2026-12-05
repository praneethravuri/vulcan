package images

import (
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageFlip(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	dir := strings.ToLower(toolutil.Flag(in, "direction", "h"))
	var dst image.Image
	switch dir {
	case "h", "horizontal":
		dst = flipHorizontal(img)
	case "v", "vertical":
		dst = flipVertical(img)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --direction %q (h|v|horizontal|vertical)", dir)
	}
	return emitImage(in, dst, format, map[string]any{"direction": dir})
}
