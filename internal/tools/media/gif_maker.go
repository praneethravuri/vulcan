package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func gifMaker(ctx context.Context, in registry.Input) (registry.Output, error) {
	paths := in.Args
	if len(paths) == 0 {
		if p := toolutil.Flag(in, "in", ""); p != "" {
			paths = []string{p}
		}
	}
	if len(paths) == 0 {
		return registry.Output{}, fmt.Errorf("provide image paths as args")
	}
	delayMs, err := intFlag(in, "delay", 100)
	if err != nil {
		return registry.Output{}, err
	}
	delayCS := delayMs / 10
	if delayCS < 1 {
		delayCS = 1
	}
	g := &gif.GIF{LoopCount: 0}
	var maxW, maxH int
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return registry.Output{}, fmt.Errorf("read %s: %w", path, err)
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return registry.Output{}, fmt.Errorf("decode %s: %w", path, err)
		}
		b := img.Bounds()
		if b.Dx() > maxW {
			maxW = b.Dx()
		}
		if b.Dy() > maxH {
			maxH = b.Dy()
		}
		paletted := image.NewPaletted(image.Rect(0, 0, b.Dx(), b.Dy()), palette.Plan9)
		draw.FloydSteinberg.Draw(paletted, paletted.Bounds(), img, b.Min)
		g.Image = append(g.Image, paletted)
		g.Delay = append(g.Delay, delayCS)
	}
	g.Config = image.Config{Width: maxW, Height: maxH}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return registry.Output{}, fmt.Errorf("encode gif: %w", err)
	}
	return toolutil.EmitBytes(in, buf.Bytes(), "image/gif", map[string]any{
		"frames":   len(g.Image),
		"delay_ms": delayMs,
	})
}
