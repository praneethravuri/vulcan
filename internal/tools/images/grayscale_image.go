package images

import (
	"image"
	"image/color"
)

var grayscaleImage = filterTool(func(src image.Image) image.Image {
	return mapPixels(src, func(c color.NRGBA) color.NRGBA {
		g := uint8((uint32(c.R)*299 + uint32(c.G)*587 + uint32(c.B)*114 + 500) / 1000)
		return color.NRGBA{R: g, G: g, B: g, A: c.A}
	})
})
