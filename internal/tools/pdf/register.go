package pdf

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")
	binaryOutput := registry.Flag("out", "", "Output file path (omit for base64)")
	outputDir := registry.Flag("out", "", "Output directory")

	reg.MustRegister("pdf-merge", pdfMerge,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("pdf-split", pdfSplit,
		inputPath,
		outputDir,
		registry.Flag("span", 1, "Number of pages per output PDF"),
	)
	reg.MustRegister("pdf-page-counter", pdfPageCounter,
		inputPath,
	)
	reg.MustRegister("pdf-to-text", pdfToText,
		inputPath,
	)
	reg.MustRegister("text-to-pdf", textToPDF,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("images-to-pdf", imagesToPDF,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("pdf-rotate", pdfRotate,
		registry.Flag("angle", 90, "Rotation angle in degrees"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("pdf-reverse", pdfReverse,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("pdf-duplicate", pdfDuplicate,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("pdf-extract", pdfExtract,
		inputPath,
		binaryOutput,
		registry.Flag("pages", "1", "Page selection"),
	)
	reg.MustRegister("pdf-extract-odd-even", pdfExtractOddEven,
		inputPath,
		binaryOutput,
		registry.Flag("which", "odd", "Page parity (odd or even)"),
	)
	reg.MustRegister("pdf-delete-pages", pdfDeletePages,
		inputPath,
		binaryOutput,
		registry.Flag("pages", "1", "Page selection"),
	)
	reg.MustRegister("pdf-reorder", pdfReorder,
		inputPath,
		registry.Flag("order", "", "Comma-separated page numbers in the desired order"),
		binaryOutput,
	)
	reg.MustRegister("pdf-inspector", pdfInspector,
		inputPath,
	)
	reg.MustRegister("pdf-page-dimensions", pdfPageDimensions,
		inputPath,
	)
	reg.MustRegister("pdf-word-counter", pdfWordCounter,
		inputPath,
	)
	reg.MustRegister("pdf-watermark", pdfWatermark,
		inputPath,
		binaryOutput,
		registry.Flag("text", "DRAFT", "Watermark text"),
	)
	reg.MustRegister("pdf-compare", pdfCompare)
	reg.MustRegister("pdf-protect", pdfProtect,
		inputPath,
		binaryOutput,
		registry.Flag("password", "", "PDF password"),
	)
	reg.MustRegister("pdf-unlock", pdfUnlock,
		inputPath,
		binaryOutput,
		registry.Flag("password", "", "PDF password"),
	)
	reg.MustRegister("pdf-to-html", pdfToHTML,
		inputPath,
	)
	reg.MustRegister("pdf-validate", pdfValidate,
		inputPath,
	)
	reg.MustRegister("pdf-render", pdfRender,
		registry.Option{Name: "dpi", Type: "int", Decimal: true, Help: "Render resolution in dots per inch (1–600)"},
		registry.Flag("format", "", "Output image format (png or jpeg)"),
		inputPath,
		registry.Flag("name", "", "Base name for rendered pages"),
		outputDir,
		registry.Flag("pages", "", "Page selection"),
		registry.Flag("renderer", "", "Rendering executable (pdftoppm)"),
	)
}
