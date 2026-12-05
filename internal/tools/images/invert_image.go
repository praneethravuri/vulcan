package images

import (
	"context"
	"image"
	"image/color"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func invertImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			n := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{
				R: 255 - n.R,
				G: 255 - n.G,
				B: 255 - n.B,
				A: n.A,
			})
		}
	}
	return emitImage(in, dst, format, nil)
}
