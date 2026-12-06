package pdf

import (
	"context"
	"html"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func pdfToHTML(ctx context.Context, in registry.Input) (registry.Output, error) {
	text, err := extractPDFText(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: "<pre>" + html.EscapeString(text.content) + "</pre>\n", ContentType: "text/html"}, nil
}
