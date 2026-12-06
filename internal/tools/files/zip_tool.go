package files

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func zipTool(ctx context.Context, in registry.Input) (registry.Output, error) {
	outDir := toolutil.Flag(in, "out", "")
	if outDir == "" {
		return registry.Output{}, fmt.Errorf("--out directory is required")
	}
	raw, members, err := readZipForExtract(in)
	if err != nil {
		return registry.Output{}, err
	}
	want := map[string]struct{}{}
	for _, name := range members {
		want[name] = struct{}{}
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return registry.Output{}, fmt.Errorf("open zip: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return registry.Output{}, fmt.Errorf("mkdir --out: %w", err)
	}
	extracted := make([]string, 0)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if len(want) > 0 && !memberWanted(want, f.Name) {
			continue
		}
		if err := extractZipEntry(f, outDir); err != nil {
			return registry.Output{}, err
		}
		extracted = append(extracted, f.Name)
	}
	if len(want) > 0 && len(extracted) == 0 {
		return registry.Output{}, fmt.Errorf("no matching members to extract")
	}
	return registry.Output{
		Stdout:      strings.Join(extracted, "\n") + "\n",
		ContentType: "text/plain",
		Meta: map[string]any{
			"extracted": extracted,
			"count":     len(extracted),
			"path":      outDir,
		},
	}, nil
}

func readZipForExtract(in registry.Input) ([]byte, []string, error) {
	hasIn := toolutil.Flag(in, "in", "") != ""
	raw, src, err := readInputBytes(in)
	if err != nil {
		return nil, nil, err
	}
	switch {
	case hasIn:
		return raw, in.Args, nil
	case src != "":
		return raw, in.Args[1:], nil
	default:
		return raw, nil, nil
	}
}

func memberWanted(want map[string]struct{}, name string) bool {
	if _, ok := want[name]; ok {
		return true
	}
	if _, ok := want[filepath.Base(name)]; ok {
		return true
	}
	return false
}

func extractZipEntry(f *zip.File, outDir string) error {
	dest, err := safeExtractPath(outDir, f.Name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(dest), err)
	}
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("open entry %s: %w", f.Name, err)
	}
	defer rc.Close()
	w, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("create %s: %w", dest, err)
	}
	defer w.Close()
	if _, err := io.Copy(w, rc); err != nil {
		return fmt.Errorf("extract %s: %w", f.Name, err)
	}
	return nil
}

func safeExtractPath(outDir, entryName string) (string, error) {
	if entryName == "" || strings.Contains(entryName, `\`) || !filepath.IsLocal(entryName) {
		return "", fmt.Errorf("refusing unsafe zip entry %q", entryName)
	}
	root, err := filepath.Abs(outDir)
	if err != nil {
		return "", fmt.Errorf("abs --out: %w", err)
	}
	root = filepath.Clean(root)
	dest := filepath.Join(root, entryName)
	if !strings.HasPrefix(dest, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("refusing path escape for zip entry %q", entryName)
	}
	return dest, nil
}
