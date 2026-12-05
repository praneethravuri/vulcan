package images

import (
	"context"
	"fmt"
	"image"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageRotate(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	angle := toolutil.Flag(in, "angle", "90")
	var dst image.Image
	switch angle {
	case "90":
		dst = rotate90(img)
	case "180":
		dst = rotate180(img)
	case "270":
		dst = rotate270(img)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --angle %q (90|180|270)", angle)
	}
	b := dst.Bounds()
	return emitImage(in, dst, format, map[string]any{"angle": angle, "width": b.Dx(), "height": b.Dy()})
}
