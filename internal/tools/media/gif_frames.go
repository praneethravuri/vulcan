package media

import (
	"bytes"
	"context"
	"fmt"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func gifFrames(ctx context.Context, in registry.Input) (registry.Output, error) {
	outDir := toolutil.Flag(in, "out", "")
	if outDir == "" {
		return registry.Output{}, fmt.Errorf("--out directory is required")
	}
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	g, err := gif.DecodeAll(bytes.NewReader(raw))
	if err != nil {
		return registry.Output{}, fmt.Errorf("decode gif: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return registry.Output{}, fmt.Errorf("mkdir --out: %w", err)
	}
	paths := make([]string, 0, len(g.Image))
	for i, frame := range g.Image {
		name := fmt.Sprintf("frame_%03d.png", i)
		path := filepath.Join(outDir, name)
		var buf bytes.Buffer
		if err := png.Encode(&buf, frame); err != nil {
			return registry.Output{}, fmt.Errorf("encode frame %d: %w", i, err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return registry.Output{}, fmt.Errorf("write %s: %w", path, err)
		}
		paths = append(paths, path)
	}
	return registry.Output{
		ContentType: "text/plain",
		Stdout:      fmt.Sprintf("frames: %d\n", len(paths)),
		Meta: map[string]any{
			"frames": len(paths),
			"dir":    outDir,
			"paths":  paths,
		},
	}, nil
}
