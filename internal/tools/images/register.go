package images

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("image-dimensions", imageDimensions)
	reg.MustRegister("image-resize", imageResize)
	reg.MustRegister("image-rotate", imageRotate)
	reg.MustRegister("image-flip", imageFlip)
	reg.MustRegister("image-crop", imageCrop)
	reg.MustRegister("grayscale-image", grayscaleImage)
	reg.MustRegister("invert-image", invertImage)
	reg.MustRegister("image-convert", imageConvert)
	reg.MustRegister("image-compress", imageCompress)
}
