package pdf

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("pdf-merge", pdfMerge)
	reg.MustRegister("pdf-split", pdfSplit)
	reg.MustRegister("pdf-page-counter", pdfPageCounter)
	reg.MustRegister("pdf-to-text", pdfToText)
	reg.MustRegister("text-to-pdf", textToPDF)
	reg.MustRegister("images-to-pdf", imagesToPDF)
	reg.MustRegister("pdf-rotate", pdfRotate)
	reg.MustRegister("pdf-reverse", pdfReverse)
	reg.MustRegister("pdf-duplicate", pdfDuplicate)
	reg.MustRegister("pdf-extract", pdfExtract)
	reg.MustRegister("pdf-extract-odd-even", pdfExtractOddEven)
	reg.MustRegister("pdf-delete-pages", pdfDeletePages)
	reg.MustRegister("pdf-reorder", pdfReorder)
	reg.MustRegister("pdf-inspector", pdfInspector)
	reg.MustRegister("pdf-page-dimensions", pdfPageDimensions)
	reg.MustRegister("pdf-word-counter", pdfWordCounter)
	reg.MustRegister("pdf-watermark", pdfWatermark)
	reg.MustRegister("pdf-compare", pdfCompare)
	reg.MustRegister("pdf-protect", pdfProtect)
	reg.MustRegister("pdf-unlock", pdfUnlock)
	reg.MustRegister("pdf-to-html", pdfToHTML)
	reg.MustRegister("pdf-validate", pdfValidate)
	reg.MustRegister("pdf-render", pdfRender)
}
