package pdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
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
	span := 1
	if v := toolutil.Flag(in, "span", ""); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return registry.Output{}, fmt.Errorf("invalid --span %q (must be >= 1)", v)
		}
		span = n
	}
	outDir, err := requireOutDir(in)
	if err != nil {
		return registry.Output{}, err
	}
	stageDir, err := os.MkdirTemp(outDir, ".vu-pdf-split-")
	if err != nil {
		return registry.Output{}, fmt.Errorf("pdf-split: create staging directory: %w", err)
	}
	var keepStage bool
	defer func() {
		if !keepStage {
			_ = os.RemoveAll(stageDir)
		}
	}()
	if err := api.SplitFile(ctx, inPath, stageDir, span, nil); err != nil {
		return registry.Output{}, fmt.Errorf("pdf-split: %w", err)
	}
	entries, err := os.ReadDir(stageDir)
	if err != nil {
		return registry.Output{}, fmt.Errorf("pdf-split: read staged outputs: %w", err)
	}
	files := make([]string, 0, len(entries))
	var b strings.Builder
	for _, e := range entries {
		name := e.Name()
		files = append(files, name)
		fmt.Fprintln(&b, filepath.Join(outDir, name))
	}
	keepStage, err = publishPDFSplit(ctx, outDir, stageDir, files)
	if err != nil {
		return registry.Output{}, fmt.Errorf("pdf-split: %w", err)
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

func publishPDFSplit(ctx context.Context, outDir, stageDir string, files []string) (keepStage bool, err error) {
	lockDir := filepath.Join(outDir, ".vu-pdf-split-lock")
	if err := os.Mkdir(lockDir, 0o700); err != nil {
		return false, fmt.Errorf("lock output directory: %w", err)
	}
	defer os.Remove(lockDir)

	backupDir := filepath.Join(stageDir, ".backups")
	if err := os.Mkdir(backupDir, 0o700); err != nil {
		return false, fmt.Errorf("create backup directory: %w", err)
	}
	backedUp := make(map[string]bool)
	for _, name := range files {
		dest := filepath.Join(outDir, name)
		info, err := os.Lstat(dest)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf("inspect %q: %w", dest, err)
		}
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("cannot replace %q: destination is not a regular file", dest)
		}
		if err := os.Link(dest, filepath.Join(backupDir, name)); err != nil {
			return false, fmt.Errorf("back up %q: %w", dest, err)
		}
		backedUp[name] = true
	}

	var published []string
	defer func() {
		if err == nil {
			return
		}
		for _, name := range published {
			dest := filepath.Join(outDir, name)
			var restoreErr error
			if backedUp[name] {
				restoreErr = os.Rename(filepath.Join(backupDir, name), dest)
			} else {
				restoreErr = os.Remove(dest)
			}
			if restoreErr != nil {
				keepStage = true
				err = errors.Join(err, fmt.Errorf("restore %q: %w", dest, restoreErr))
			}
		}
		if keepStage {
			err = fmt.Errorf("%w; recovery files retained in %q", err, stageDir)
		}
	}()

	for _, name := range files {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		source, dest := filepath.Join(stageDir, name), filepath.Join(outDir, name)
		if err := publishSplitFile(ctx, source, dest, backedUp[name]); err != nil {
			return false, fmt.Errorf("publish %q: %w", dest, err)
		}
		published = append(published, name)
	}
	return false, nil
}

func publishSplitFile(ctx context.Context, source, dest string, replace bool) error {
	if !replace {
		return os.Rename(source, dest)
	}
	// Use the same permission-preserving replacement as pdfcpu's split writer.
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	return pdfcpu.WriteReader(ctx, dest, f)
}
