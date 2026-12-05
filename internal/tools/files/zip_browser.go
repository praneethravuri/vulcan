package files

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func zipBrowser(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, path, err := readInputBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return registry.Output{}, fmt.Errorf("open zip: %w", err)
	}
	entries := make([]map[string]any, 0, len(zr.File))
	var b strings.Builder
	for _, f := range zr.File {
		entry := map[string]any{
			"name":              f.Name,
			"compressed_size":   f.CompressedSize64,
			"uncompressed_size": f.UncompressedSize64,
			"method":            f.Method,
		}
		entries = append(entries, entry)
		fmt.Fprintf(&b, "%s\t%d\t%d\n", f.Name, f.CompressedSize64, f.UncompressedSize64)
	}
	meta := map[string]any{
		"count":   len(entries),
		"entries": entries,
	}
	if path != "" {
		meta["path"] = path
	}
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/plain",
		Meta:        meta,
	}, nil
}

func readInputBytes(in registry.Input) ([]byte, string, error) {
	if path := toolutil.Flag(in, "in", ""); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, "", fmt.Errorf("read --in: %w", err)
		}
		if len(b) == 0 {
			return nil, "", fmt.Errorf("no input: --in file is empty")
		}
		return b, path, nil
	}
	if len(in.Args) > 0 {
		path := in.Args[0]
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, "", fmt.Errorf("read %s: %w", path, err)
		}
		if len(b) == 0 {
			return nil, "", fmt.Errorf("no input: %s is empty", path)
		}
		return b, path, nil
	}
	b, err := toolutil.ReadBytes(in)
	return b, "", err
}
