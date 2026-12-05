package files

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func zipCreate(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) == 0 {
		return registry.Output{}, fmt.Errorf("zip-create requires at least one input path argument")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(in.Args))
	for _, path := range in.Args {
		if err := addPathToZip(zw, path); err != nil {
			_ = zw.Close()
			return registry.Output{}, err
		}
		names = append(names, filepath.Base(path))
	}
	if err := zw.Close(); err != nil {
		return registry.Output{}, fmt.Errorf("close zip: %w", err)
	}
	return toolutil.EmitBytes(in, buf.Bytes(), "application/zip", map[string]any{
		"entries": names,
		"count":   len(names),
	})
}

func addPathToZip(zw *zip.Writer, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		return filepath.Walk(path, func(p string, fi os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if fi.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(filepath.Dir(path), p)
			if err != nil {
				return err
			}
			return writeZipFile(zw, p, filepath.ToSlash(rel))
		})
	}
	return writeZipFile(zw, path, filepath.Base(path))
}

func writeZipFile(zw *zip.Writer, diskPath, name string) error {
	f, err := os.Open(diskPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", diskPath, err)
	}
	defer f.Close()
	w, err := zw.Create(name)
	if err != nil {
		return fmt.Errorf("zip create %s: %w", name, err)
	}
	if _, err := io.Copy(w, f); err != nil {
		return fmt.Errorf("zip write %s: %w", name, err)
	}
	return nil
}
