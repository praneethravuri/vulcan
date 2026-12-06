package images

import (
	"image"
	"image/color"
)

var invertImage = filterTool(func(src image.Image) image.Image {
	return mapPixels(src, func(c color.NRGBA) color.NRGBA {
		return color.NRGBA{R: 255 - c.R, G: 255 - c.G, B: 255 - c.B, A: c.A}
	})
})
