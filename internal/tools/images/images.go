package images

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func Register(reg *registry.Registry) {
	reg.MustRegister("image-dimensions", imageDimensions)
	reg.MustRegister("image-resize", imageResize)
	reg.MustRegister("image-rotate", imageRotate)
	reg.MustRegister("image-flip", imageFlip)
	reg.MustRegister("image-crop", imageCrop)
	reg.MustRegister("grayscale-image", grayscaleImage)
	reg.MustRegister("invert-image", invertImage)
	reg.MustRegister("image-convert", imageConvert)
	reg.MustRegister("image-compress", imageCompress)
}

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
		if err != nil || pct <= 0 {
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

func imageRotate(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	angle := toolutil.Flag(in, "angle", "90")
	var dst image.Image
	switch angle {
	case "90":
		dst = rotate90(img)
	case "180":
		dst = rotate180(img)
	case "270":
		dst = rotate270(img)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --angle %q (90|180|270)", angle)
	}
	b := dst.Bounds()
	return emitImage(in, dst, format, map[string]any{"angle": angle, "width": b.Dx(), "height": b.Dy()})
}

func imageFlip(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	dir := strings.ToLower(toolutil.Flag(in, "direction", "h"))
	var dst image.Image
	switch dir {
	case "h", "horizontal":
		dst = flipHorizontal(img)
	case "v", "vertical":
		dst = flipVertical(img)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --direction %q (h|v|horizontal|vertical)", dir)
	}
	return emitImage(in, dst, format, map[string]any{"direction": dir})
}

func imageCrop(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	x, err := atoiFlag(in, "x", 0)
	if err != nil {
		return registry.Output{}, err
	}
	y, err := atoiFlag(in, "y", 0)
	if err != nil {
		return registry.Output{}, err
	}
	w, err := atoiRequired(in, "width")
	if err != nil {
		return registry.Output{}, err
	}
	h, err := atoiRequired(in, "height")
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	r := image.Rect(b.Min.X+x, b.Min.Y+y, b.Min.X+x+w, b.Min.Y+y+h).Intersect(b)
	if r.Empty() {
		return registry.Output{}, fmt.Errorf("crop rectangle is empty or outside image bounds")
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), img, r.Min, draw.Src)
	return emitImage(in, dst, format, map[string]any{"x": x, "y": y, "width": r.Dx(), "height": r.Dy()})
}

func grayscaleImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	dst := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.Set(x-b.Min.X, y-b.Min.Y, color.GrayModel.Convert(img.At(x, y)))
		}
	}
	return emitImage(in, dst, format, nil)
}

func invertImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			dst.SetRGBA(x-b.Min.X, y-b.Min.Y, color.RGBA{
				R: uint8(255 - (r >> 8)),
				G: uint8(255 - (g >> 8)),
				B: uint8(255 - (bl >> 8)),
				A: uint8(a >> 8),
			})
		}
	}
	return emitImage(in, dst, format, nil)
}

func imageConvert(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	format := strings.ToLower(toolutil.Flag(in, "format", ""))
	if format == "" {
		return registry.Output{}, fmt.Errorf("--format is required (png|jpeg|jpg|gif)")
	}
	switch format {
	case "png", "jpeg", "jpg", "gif":
	case "webp", "avif":
		return registry.Output{}, fmt.Errorf("unsupported format %q (stdlib supports png|jpeg|gif only; webp/avif not available)", format)
	default:
		return registry.Output{}, fmt.Errorf("unsupported format %q (png|jpeg|jpg|gif)", format)
	}
	if format == "jpg" {
		format = "jpeg"
	}
	return emitImage(in, img, format, map[string]any{"format": format})
}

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
	return emitBytes(in, buf.Bytes(), "image/jpeg", map[string]any{"quality": q, "format": "jpeg"})
}

func loadImage(in registry.Input) (image.Image, string, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return nil, "", err
	}
	img, format, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", fmt.Errorf("decode image: %w", err)
	}
	return img, format, nil
}

func emitImage(in registry.Input, img image.Image, format string, meta map[string]any) (registry.Output, error) {
	format = normalizeFormat(format)
	data, ct, err := encodeImage(img, format, 90)
	if err != nil {
		return registry.Output{}, err
	}
	return emitBytes(in, data, ct, meta)
}

func emitBytes(in registry.Input, data []byte, contentType string, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	if outPath := toolutil.Flag(in, "out", ""); outPath != "" {
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return registry.Output{}, fmt.Errorf("write --out: %w", err)
		}
		meta["path"] = outPath
		meta["bytes"] = len(data)
		return registry.Output{ContentType: contentType, Meta: meta}, nil
	}
	meta["encoding"] = "base64"
	meta["bytes"] = len(data)
	return registry.Output{
		Stdout:      base64.StdEncoding.EncodeToString(data) + "\n",
		ContentType: contentType,
		Meta:        meta,
	}, nil
}

func encodeImage(img image.Image, format string, quality int) ([]byte, string, error) {
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/jpeg", nil
	case "gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/gif", nil
	default:
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/png", nil
	}
}

func normalizeFormat(format string) string {
	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		return "jpeg"
	case "gif":
		return "gif"
	default:
		return "png"
	}
}

func resizeNearest(src image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sw/w
			sy := sb.Min.Y + y*sh/h
			if sx >= sb.Max.X {
				sx = sb.Max.X - 1
			}
			if sy >= sb.Max.Y {
				sy = sb.Max.Y - 1
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func rotate90(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(h-1-y, x, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate180(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate270(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(y, w-1-x, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipHorizontal(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipVertical(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func atoiFlag(in registry.Input, key string, def int) (int, error) {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return n, nil
}

func atoiRequired(in registry.Input, key string) (int, error) {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return 0, fmt.Errorf("--%s is required", key)
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return n, nil
}
