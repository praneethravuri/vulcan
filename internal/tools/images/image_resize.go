package images

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageResize(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dw, dh := sw, sh
	if p := toolutil.Flag(in, "percent", ""); p != "" {
		pct, err := strconv.ParseFloat(p, 64)
		if err != nil || pct <= 0 || math.IsNaN(pct) || math.IsInf(pct, 0) {
			return registry.Output{}, fmt.Errorf("invalid --percent %q", p)
		}
		dw = int(float64(sw)*pct/100 + 0.5)
		dh = int(float64(sh)*pct/100 + 0.5)
	} else {
		wf := toolutil.Flag(in, "width", "")
		hf := toolutil.Flag(in, "height", "")
		if wf == "" && hf == "" {
			return registry.Output{}, fmt.Errorf("provide --percent or --width/--height")
		}
		var w, h int
		if wf != "" {
			w, err = strconv.Atoi(wf)
			if err != nil || w < 1 {
				return registry.Output{}, fmt.Errorf("invalid --width %q", wf)
			}
		}
		if hf != "" {
			h, err = strconv.Atoi(hf)
			if err != nil || h < 1 {
				return registry.Output{}, fmt.Errorf("invalid --height %q", hf)
			}
		}
		switch {
		case w > 0 && h > 0:
			dw, dh = w, h
		case w > 0:
			dw = w
			dh = int(float64(sh)*float64(w)/float64(sw) + 0.5)
		case h > 0:
			dh = h
			dw = int(float64(sw)*float64(h)/float64(sh) + 0.5)
		}
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := resizeNearest(img, dw, dh)
	return emitImage(in, dst, format, map[string]any{"width": dw, "height": dh})
}
