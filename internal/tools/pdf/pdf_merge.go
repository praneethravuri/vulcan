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

func pdfMerge(ctx context.Context, in registry.Input) (registry.Output, error) {
	paths, err := inputPDFPaths(in)
	if err != nil {
		return registry.Output{}, err
	}
	outPath := toolutil.Flag(in, "out", "")
	tmpDir := ""
	if outPath == "" {
		tmpDir, err = os.MkdirTemp("", "vu-pdf-merge-*")
		if err != nil {
			return registry.Output{}, fmt.Errorf("temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		outPath = filepath.Join(tmpDir, "merged.pdf")
	}
	if err := api.MergeCreateFile(ctx, paths, outPath, false, nil); err != nil {
		return registry.Output{}, fmt.Errorf("pdf-merge: %w", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		return registry.Output{}, fmt.Errorf("read merged pdf: %w", err)
	}
	meta := map[string]any{
		"inputs": paths,
		"count":  len(paths),
	}
	if toolutil.Flag(in, "out", "") != "" {
		meta["path"] = outPath
		meta["bytes"] = len(raw)
		return registry.Output{ContentType: "application/pdf", Meta: meta}, nil
	}
	return toolutil.EmitBytes(in, raw, "application/pdf", meta)
}
