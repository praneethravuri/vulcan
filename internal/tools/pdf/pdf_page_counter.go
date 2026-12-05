package pdf

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func pdfPageCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	inPath := toolutil.Flag(in, "in", "")
	if inPath == "" {
		if len(in.Args) == 0 {
			return registry.Output{}, fmt.Errorf("pdf-page-counter requires --in or a PDF path argument")
		}
		inPath = in.Args[0]
	}
	if _, err := os.Stat(inPath); err != nil {
		return registry.Output{}, fmt.Errorf("stat %s: %w", inPath, err)
	}
	n, err := api.PageCountFile(ctx, inPath)
	if err != nil {
		return registry.Output{}, fmt.Errorf("page count: %w", err)
	}
	dims, err := api.PageDimsFile(ctx, inPath)
	if err != nil {
		return registry.Output{}, fmt.Errorf("page dims: %w", err)
	}
	pages := make([]map[string]any, 0, len(dims))
	var b strings.Builder
	fmt.Fprintf(&b, "pages: %d\n", n)
	for i, d := range dims {
		orient := "portrait"
		if d.Width > d.Height {
			orient = "landscape"
		}
		page := map[string]any{
			"page":        i + 1,
			"width":       d.Width,
			"height":      d.Height,
			"orientation": orient,
		}
		pages = append(pages, page)
		fmt.Fprintf(&b, "page %d: %.2f x %.2f (%s)\n", i+1, d.Width, d.Height, orient)
	}
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/plain",
		Meta: map[string]any{
			"pages":      n,
			"page_dims":  pages,
			"path":       inPath,
		},
	}, nil
}
