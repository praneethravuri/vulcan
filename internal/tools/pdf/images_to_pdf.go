package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imagesToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	paths := make([]string, 0, len(in.Args)+1)
	if p := toolutil.Flag(in, "in", ""); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, in.Args...)
	if len(paths) == 0 {
		return registry.Output{}, fmt.Errorf("images-to-pdf requires image path args or --in")
	}
	for _, p := range paths {
		if st, err := os.Stat(p); err != nil {
			return registry.Output{}, fmt.Errorf("stat %s: %w", p, err)
		} else if st.IsDir() {
			return registry.Output{}, fmt.Errorf("%s is a directory", p)
		}
	}
	outPath := toolutil.Flag(in, "out", "")
	tmpDir := ""
	var err error
	if outPath == "" {
		tmpDir, err = os.MkdirTemp("", "vu-images-to-pdf-*")
		if err != nil {
			return registry.Output{}, fmt.Errorf("temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		outPath = filepath.Join(tmpDir, "out.pdf")
	}
	imp := api.DefaultImportConfig()
	if err := api.ImportImagesFile(ctx, paths, outPath, imp, nil); err != nil {
		return registry.Output{}, fmt.Errorf("images-to-pdf: %w", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		return registry.Output{}, fmt.Errorf("read pdf: %w", err)
	}
	meta := map[string]any{
		"images": paths,
		"count":  len(paths),
	}
	if toolutil.Flag(in, "out", "") != "" {
		meta["path"] = outPath
		meta["bytes"] = len(raw)
		return registry.Output{ContentType: "application/pdf", Meta: meta}, nil
	}
	return toolutil.EmitBytes(in, raw, "application/pdf", meta)
}
