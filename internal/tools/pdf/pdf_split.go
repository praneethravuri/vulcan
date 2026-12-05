package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func pdfSplit(ctx context.Context, in registry.Input) (registry.Output, error) {
	inPath := toolutil.Flag(in, "in", "")
	if inPath == "" {
		if len(in.Args) == 0 {
			return registry.Output{}, fmt.Errorf("pdf-split requires --in or a PDF path argument")
		}
		inPath = in.Args[0]
	}
	outDir, err := requireOutDir(in)
	if err != nil {
		return registry.Output{}, err
	}
	span := 1
	if v := toolutil.Flag(in, "span", ""); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return registry.Output{}, fmt.Errorf("invalid --span %q (must be >= 1)", v)
		}
		span = n
	}
	if err := api.SplitFile(ctx, inPath, outDir, span, nil); err != nil {
		return registry.Output{}, fmt.Errorf("pdf-split: %w", err)
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		return registry.Output{}, fmt.Errorf("read --out: %w", err)
	}
	files := make([]string, 0, len(entries))
	var b strings.Builder
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		files = append(files, name)
		fmt.Fprintln(&b, filepath.Join(outDir, name))
	}
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/plain",
		Meta: map[string]any{
			"span":  span,
			"files": files,
			"count": len(files),
			"path":  outDir,
		},
	}, nil
}
