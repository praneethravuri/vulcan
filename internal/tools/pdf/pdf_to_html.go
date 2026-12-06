package pdf

import (
	"context"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func pdfToHTML(ctx context.Context, in registry.Input) (registry.Output, error) {
	out, err := pdfToText(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	html := "<pre>" + strings.ReplaceAll(out.Stdout, "<", "&lt;") + "</pre>\n"
	return registry.Output{Stdout: html, ContentType: "text/html"}, nil
}
