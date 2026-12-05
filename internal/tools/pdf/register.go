package pdf

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("pdf-merge", pdfMerge)
	reg.MustRegister("pdf-split", pdfSplit)
	reg.MustRegister("pdf-page-counter", pdfPageCounter)
	reg.MustRegister("pdf-to-text", pdfToText)
	reg.MustRegister("text-to-pdf", textToPDF)
	reg.MustRegister("images-to-pdf", imagesToPDF)
}
