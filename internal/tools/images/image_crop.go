package images

import (
	"context"
	"fmt"
	"image"
	"image/draw"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func imageCrop(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	x, err := atoiFlag(in, "x", 0)
	if err != nil {
		return registry.Output{}, err
	}
	y, err := atoiFlag(in, "y", 0)
	if err != nil {
		return registry.Output{}, err
	}
	w, err := atoiRequired(in, "width")
	if err != nil {
		return registry.Output{}, err
	}
	h, err := atoiRequired(in, "height")
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	r := image.Rect(b.Min.X+x, b.Min.Y+y, b.Min.X+x+w, b.Min.Y+y+h).Intersect(b)
	if r.Empty() {
		return registry.Output{}, fmt.Errorf("crop rectangle is empty or outside image bounds")
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), img, r.Min, draw.Src)
	return emitImage(in, dst, format, map[string]any{"x": x, "y": y, "width": r.Dx(), "height": r.Dy()})
}
