package images

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")
	binaryOutput := registry.Flag("out", "", "Output file path (omit for base64)")

	reg.MustRegister("image-dimensions", imageDimensions,
		inputPath,
	)
	reg.MustRegister("image-resize", imageResize,
		registry.Option{Name: "height", Type: "int", Help: "Height in pixels"},
		inputPath,
		binaryOutput,
		registry.Option{Name: "percent", Type: "float64", Help: "Scale as a percentage of the input size"},
		registry.Option{Name: "width", Type: "int", Help: "Width in pixels"},
	)
	reg.MustRegister("image-rotate", imageRotate,
		registry.Flag("angle", 90, "Rotation angle (90, 180, or 270 degrees)"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-orient", imageOrient,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-flip", imageFlip,
		registry.Flag("direction", "h", "Flip direction (horizontal or vertical)"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-crop", imageCrop,
		registry.Option{Name: "height", Type: "int", Help: "Height in pixels"},
		inputPath,
		binaryOutput,
		registry.Option{Name: "width", Type: "int", Help: "Width in pixels"},
		registry.DecimalFlag("x", 0, "Left edge of the crop in pixels"),
		registry.DecimalFlag("y", 0, "Top edge of the crop in pixels"),
	)
	reg.MustRegister("grayscale-image", grayscaleImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("invert-image", invertImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-convert", imageConvert,
		registry.Flag("format", "", "Output image format (png, jpeg, or gif)"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-compress", imageCompress,
		inputPath,
		binaryOutput,
		registry.Flag("quality", 75, "JPEG quality (1–100)"),
	)

	reg.MustRegister("blur-image", blurImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("sepia-filter", sepiaFilter,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("threshold-image", thresholdImage,
		inputPath,
		binaryOutput,
		registry.DecimalFlag("threshold", 128, "Pixel intensity threshold"),
	)
	reg.MustRegister("solarize-image", solarizeImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("posterize-image", posterizeImage,
		inputPath,
		registry.DecimalFlag("levels", 4, "Number of intensity levels"),
		binaryOutput,
	)
	reg.MustRegister("gamma-correction", gammaCorrection,
		registry.Flag("gamma", 0.8, "Gamma correction exponent"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("sharpen-image", sharpenImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("emboss-image", embossImage,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("film-grain", filmGrain,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("vignette-effect", vignetteEffect,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-pixelate", imagePixelate,
		inputPath,
		binaryOutput,
		registry.DecimalFlag("size", 8, "Pixel block size"),
	)
	reg.MustRegister("circle-crop", circleCrop,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("rounded-corners", roundedCorners,
		inputPath,
		binaryOutput,
		registry.DecimalFlag("radius", 16, "Corner radius in pixels"),
	)
	reg.MustRegister("image-border", imageBorder,
		inputPath,
		binaryOutput,
		registry.DecimalFlag("padding", 16, "Border width in pixels"),
	)
	reg.MustRegister("image-to-base64", imageToBase64,
		inputPath,
	)
	reg.MustRegister("image-to-ascii", imageToASCII,
		inputPath,
	)
	reg.MustRegister("image-metadata", imageMetadata,
		inputPath,
	)
	reg.MustRegister("remove-metadata", removeMetadata,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("image-combine", imageCombine,
		binaryOutput,
	)
	reg.MustRegister("screenshot-stitch-vertical", screenshotStitchVertical,
		binaryOutput,
	)
	reg.MustRegister("image-split", imageSplit,
		registry.DecimalFlag("cols", 2, "Number of tile columns"),
		inputPath,
		registry.Flag("out", ".", "Output directory"),
		registry.DecimalFlag("rows", 2, "Number of rows"),
	)
	reg.MustRegister("image-compare", imageCompare)
	reg.MustRegister("color-extractor", colorExtractor,
		inputPath,
	)
	reg.MustRegister("image-color-blindness", imageColorBlindness,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("remove-white-background", removeWhiteBackground,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("green-screen-remover", greenScreenRemover,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("gif-to-png", convertTool("png"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("bmp-to-png", convertTool("png"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("png-to-jpg", convertTool("jpeg"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("jpg-to-png", convertTool("png"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("webp-to-png", fromWebP("png"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("webp-to-jpg", fromWebP("jpeg"),
		inputPath,
		binaryOutput,
	)
}
