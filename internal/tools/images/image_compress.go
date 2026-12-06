package images

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageCompress(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	q := 75
	if v := toolutil.Flag(in, "quality", "75"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return registry.Output{}, fmt.Errorf("invalid --quality %q (1-100)", v)
		}
		q = n
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}); err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, buf.Bytes(), "image/jpeg", map[string]any{"quality": q, "format": "jpeg"})
}
