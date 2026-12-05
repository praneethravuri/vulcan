package images

import (
	"bytes"
	"context"
	"fmt"
	"image"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageDimensions(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return registry.Output{}, fmt.Errorf("decode image: %w", err)
	}
	w, h := cfg.Width, cfg.Height
	aspect := 0.0
	if h > 0 {
		aspect = float64(w) / float64(h)
	}
	mp := float64(w*h) / 1_000_000
	out := fmt.Sprintf("width: %d\nheight: %d\naspect_ratio: %.4f\nmegapixels: %.6f\nformat: %s\n", w, h, aspect, mp, format)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"width":        w,
			"height":       h,
			"aspect_ratio": aspect,
			"megapixels":   mp,
			"format":       format,
		},
	}, nil
}
