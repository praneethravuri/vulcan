package images

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/webp"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func mapPixels(src image.Image, fn func(color.NRGBA) color.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			n := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, fn(n))
		}
	}
	return dst
}

func filterTool(fn func(image.Image) image.Image) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		img, format, err := loadImage(in)
		if err != nil {
			return registry.Output{}, err
		}
		return emitImage(in, fn(img), format, nil)
	}
}

func convertTool(format string) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		img, _, err := loadImage(in)
		if err != nil {
			return registry.Output{}, err
		}
		if format == "webp" {
			return registry.Output{}, fmt.Errorf("webp encoding is not available in pure Go; use png or jpeg")
		}
		if format == "avif" {
			return registry.Output{}, fmt.Errorf("avif encoding is not available")
		}
		return emitImage(in, img, format, map[string]any{"format": format})
	}
}

func loadMaybeWebP(in registry.Input) (image.Image, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return nil, err
	}
	if img, _, err := image.Decode(bytes.NewReader(raw)); err == nil {
		return img, nil
	}
	return webp.Decode(bytes.NewReader(raw))
}

func fromWebP(format string) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		img, err := loadMaybeWebP(in)
		if err != nil {
			return registry.Output{}, err
		}
		return emitImage(in, img, format, nil)
	}
}

func solidImage(w, h int, c color.Color) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, c)
		}
	}
	return dst
}

func blurImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				var r, g, bl, a, n uint32
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						xx, yy := x+dx, y+dy
						if xx < b.Min.X || yy < b.Min.Y || xx >= b.Max.X || yy >= b.Max.Y {
							continue
						}
						c := color.NRGBAModel.Convert(src.At(xx, yy)).(color.NRGBA)
						r += uint32(c.R)
						g += uint32(c.G)
						bl += uint32(c.B)
						a += uint32(c.A)
						n++
					}
				}
				dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(bl / n), A: uint8(a / n)})
			}
		}
		return dst
	})(ctx, in)
}

func sepiaFilter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			tr := uint32(c.R)*393 + uint32(c.G)*769 + uint32(c.B)*189
			tg := uint32(c.R)*349 + uint32(c.G)*686 + uint32(c.B)*168
			tb := uint32(c.R)*272 + uint32(c.G)*534 + uint32(c.B)*131
			return color.NRGBA{R: clamp8(tr / 1000), G: clamp8(tg / 1000), B: clamp8(tb / 1000), A: c.A}
		})
	})(ctx, in)
}

func thresholdImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	thr, _ := atoiFlag(in, "threshold", 128)
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			g := (uint32(c.R)*299 + uint32(c.G)*587 + uint32(c.B)*114) / 1000
			v := uint8(0)
			if int(g) >= thr {
				v = 255
			}
			return color.NRGBA{R: v, G: v, B: v, A: c.A}
		})
	})(ctx, in)
}

func solarizeImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			inv := func(v uint8) uint8 {
				if v > 128 {
					return 255 - v
				}
				return v
			}
			return color.NRGBA{R: inv(c.R), G: inv(c.G), B: inv(c.B), A: c.A}
		})
	})(ctx, in)
}

func posterizeImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	levels, _ := atoiFlag(in, "levels", 4)
	if levels < 2 {
		levels = 2
	}
	step := 255 / (levels - 1)
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			q := func(v uint8) uint8 { return uint8((int(v) / step) * step) }
			return color.NRGBA{R: q(c.R), G: q(c.G), B: q(c.B), A: c.A}
		})
	})(ctx, in)
}

func gammaCorrection(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw := toolutil.Flag(in, "gamma", "0.8")
	g, err := strconv.ParseFloat(raw, 64)
	if err != nil || g <= 0 || math.IsNaN(g) || math.IsInf(g, 0) {
		return registry.Output{}, fmt.Errorf("invalid --gamma %q", raw)
	}
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			fn := func(v uint8) uint8 { return uint8(math.Pow(float64(v)/255, g) * 255) }
			return color.NRGBA{R: fn(c.R), G: fn(c.G), B: fn(c.B), A: c.A}
		})
	})(ctx, in)
}

func sharpenImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		k := [][]int{{0, -1, 0}, {-1, 5, -1}, {0, -1, 0}}
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				var r, g, bl int
				for ky := -1; ky <= 1; ky++ {
					for kx := -1; kx <= 1; kx++ {
						xx, yy := x+kx, y+ky
						if xx < b.Min.X || yy < b.Min.Y || xx >= b.Max.X || yy >= b.Max.Y {
							xx, yy = x, y
						}
						c := color.NRGBAModel.Convert(src.At(xx, yy)).(color.NRGBA)
						f := k[ky+1][kx+1]
						r += int(c.R) * f
						g += int(c.G) * f
						bl += int(c.B) * f
					}
				}
				a := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA).A
				dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{R: clamp8i(r), G: clamp8i(g), B: clamp8i(bl), A: a})
			}
		}
		return dst
	})(ctx, in)
}

func embossImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				xx := x + 1
				if xx >= b.Max.X {
					xx = x
				}
				c1 := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
				c2 := color.NRGBAModel.Convert(src.At(xx, y)).(color.NRGBA)
				v := clamp8i(int(c1.R) - int(c2.R) + 128)
				dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{R: v, G: v, B: v, A: c1.A})
			}
		}
		return dst
	})(ctx, in)
}

func filmGrain(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			n := int((int(c.R) + int(c.G) + int(c.B)) % 17)
			return color.NRGBA{R: clamp8i(int(c.R) + n - 8), G: clamp8i(int(c.G) + n - 8), B: clamp8i(int(c.B) + n - 8), A: c.A}
		})
	})(ctx, in)
}

func vignetteEffect(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		cx, cy := float64(b.Dx())/2, float64(b.Dy())/2
		maxd := math.Hypot(cx, cy)
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				c := color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
				d := math.Hypot(float64(x)-cx, float64(y)-cy) / maxd
				f := 1 - d*d
				dst.SetNRGBA(x, y, color.NRGBA{R: uint8(float64(c.R) * f), G: uint8(float64(c.G) * f), B: uint8(float64(c.B) * f), A: c.A})
			}
		}
		return dst
	})(ctx, in)
}

func imagePixelate(ctx context.Context, in registry.Input) (registry.Output, error) {
	block, err := atoiFlag(in, "size", 8)
	if err != nil {
		return registry.Output{}, err
	}
	if block < 1 {
		return registry.Output{}, fmt.Errorf("invalid --size %d", block)
	}
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := 0; y < b.Dy(); y += block {
			for x := 0; x < b.Dx(); x += block {
				c := color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
				for dy := 0; dy < block && y+dy < b.Dy(); dy++ {
					for dx := 0; dx < block && x+dx < b.Dx(); dx++ {
						dst.SetNRGBA(x+dx, y+dy, c)
					}
				}
			}
		}
		return dst
	})(ctx, in)
}

func circleCrop(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		size := b.Dx()
		if b.Dy() < size {
			size = b.Dy()
		}
		dst := image.NewNRGBA(image.Rect(0, 0, size, size))
		r := float64(size) / 2
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if math.Hypot(float64(x)-r+0.5, float64(y)-r+0.5) <= r {
					dst.Set(x, y, src.At(b.Min.X+x, b.Min.Y+y))
				}
			}
		}
		return dst
	})(ctx, in)
}

func roundedCorners(ctx context.Context, in registry.Input) (registry.Output, error) {
	rad, _ := atoiFlag(in, "radius", 16)
	return filterTool(func(src image.Image) image.Image {
		b := src.Bounds()
		dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				inCorner := false
				corners := [][2]int{{rad, rad}, {b.Dx() - rad - 1, rad}, {rad, b.Dy() - rad - 1}, {b.Dx() - rad - 1, b.Dy() - rad - 1}}
				for _, c := range corners {
					if (x < rad || x >= b.Dx()-rad) && (y < rad || y >= b.Dy()-rad) {
						if math.Hypot(float64(x-c[0]), float64(y-c[1])) > float64(rad) {
							inCorner = true
						}
					}
				}
				if inCorner {
					dst.SetNRGBA(x, y, color.NRGBA{})
				}
			}
		}
		return dst
	})(ctx, in)
}

func imageBorder(ctx context.Context, in registry.Input) (registry.Output, error) {
	pad, _ := atoiFlag(in, "padding", 16)
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	dst := solidImage(b.Dx()+pad*2, b.Dy()+pad*2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	draw.Draw(dst, image.Rect(pad, pad, pad+b.Dx(), pad+b.Dy()), img, b.Min, draw.Over)
	return emitImage(in, dst, format, nil)
}

func imageToBase64(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: base64.StdEncoding.EncodeToString(b) + "\n", ContentType: "text/plain"}, nil
}

func imageToASCII(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	chars := " .:-=+*#%@"
	b := img.Bounds()
	w := 80
	h := b.Dy() * w / b.Dx()
	if h < 1 {
		h = 1
	}
	small := resizeNearest(img, w, h)
	var out strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(small.At(x, y)).(color.NRGBA)
			g := (int(c.R) + int(c.G) + int(c.B)) / 3
			out.WriteByte(chars[g*(len(chars)-1)/255])
		}
		out.WriteByte('\n')
	}
	return registry.Output{Stdout: out.String(), ContentType: "text/plain"}, nil
}

func imageMetadata(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	return registry.Output{Stdout: fmt.Sprintf("format=%s\nwidth=%d\nheight=%d\n", format, b.Dx(), b.Dy()), ContentType: "text/plain"}, nil
}

func removeMetadata(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, format, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	return emitImage(in, img, format, map[string]any{"stripped": true})
}

func imageCombine(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need at least two image paths")
	}
	var imgs []image.Image
	totalW, maxH := 0, 0
	for _, p := range in.Args {
		raw, err := os.ReadFile(p)
		if err != nil {
			return registry.Output{}, err
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return registry.Output{}, err
		}
		imgs = append(imgs, img)
		b := img.Bounds()
		totalW += b.Dx()
		if b.Dy() > maxH {
			maxH = b.Dy()
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, totalW, maxH))
	x := 0
	for _, img := range imgs {
		b := img.Bounds()
		draw.Draw(dst, image.Rect(x, 0, x+b.Dx(), b.Dy()), img, b.Min, draw.Over)
		x += b.Dx()
	}
	return emitImage(in, dst, "png", nil)
}

func screenshotStitchVertical(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need at least two image paths")
	}
	var imgs []image.Image
	maxW, totalH := 0, 0
	for _, p := range in.Args {
		raw, err := os.ReadFile(p)
		if err != nil {
			return registry.Output{}, err
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return registry.Output{}, err
		}
		imgs = append(imgs, img)
		b := img.Bounds()
		totalH += b.Dy()
		if b.Dx() > maxW {
			maxW = b.Dx()
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, maxW, totalH))
	y := 0
	for _, img := range imgs {
		b := img.Bounds()
		draw.Draw(dst, image.Rect(0, y, b.Dx(), y+b.Dy()), img, b.Min, draw.Over)
		y += b.Dy()
	}
	return emitImage(in, dst, "png", nil)
}

func imageSplit(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	cols, err := atoiFlag(in, "cols", 2)
	if err != nil {
		return registry.Output{}, err
	}
	rows, err := atoiFlag(in, "rows", 2)
	if err != nil {
		return registry.Output{}, err
	}
	if cols < 1 || rows < 1 {
		return registry.Output{}, fmt.Errorf("cols and rows must be >= 1")
	}
	outDir := toolutil.Flag(in, "out", ".")
	b := img.Bounds()
	tw, th := b.Dx()/cols, b.Dy()/rows
	var paths []string
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			tile := image.NewNRGBA(image.Rect(0, 0, tw, th))
			draw.Draw(tile, tile.Bounds(), img, image.Pt(b.Min.X+c*tw, b.Min.Y+r*th), draw.Src)
			path := filepath.Join(outDir, fmt.Sprintf("tile-%d-%d.png", r, c))
			data, _, err := encodeImage(tile, "png", 90)
			if err != nil {
				return registry.Output{}, err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return registry.Output{}, err
			}
			paths = append(paths, path)
		}
	}
	return registry.Output{Stdout: strings.Join(paths, "\n") + "\n", ContentType: "text/plain"}, nil
}

func imageCompare(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need two paths")
	}
	a, err := os.ReadFile(in.Args[0])
	if err != nil {
		return registry.Output{}, err
	}
	b, err := os.ReadFile(in.Args[1])
	if err != nil {
		return registry.Output{}, err
	}
	same := bytes.Equal(a, b)
	return registry.Output{Stdout: fmt.Sprintf("identical=%v\n", same), ContentType: "text/plain", Meta: map[string]any{"identical": same}}, nil
}

func colorExtractor(ctx context.Context, in registry.Input) (registry.Output, error) {
	img, _, err := loadImage(in)
	if err != nil {
		return registry.Output{}, err
	}
	b := img.Bounds()
	c := color.NRGBAModel.Convert(img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2)).(color.NRGBA)
	return registry.Output{Stdout: fmt.Sprintf("#%02X%02X%02X\n", c.R, c.G, c.B), ContentType: "text/plain"}, nil
}

func imageColorBlindness(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			return color.NRGBA{R: c.R, G: c.R, B: c.B, A: c.A}
		})
	})(ctx, in)
}
func removeWhiteBackground(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			if c.R > 240 && c.G > 240 && c.B > 240 {
				c.A = 0
			}
			return c
		})
	})(ctx, in)
}
func greenScreenRemover(ctx context.Context, in registry.Input) (registry.Output, error) {
	return filterTool(func(src image.Image) image.Image {
		return mapPixels(src, func(c color.NRGBA) color.NRGBA {
			if c.G > 120 && c.G > c.R+30 && c.G > c.B+30 {
				c.A = 0
			}
			return c
		})
	})(ctx, in)
}
func gifToPNG(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertTool("png")(ctx, in)
}
func bmpToPNG(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertTool("png")(ctx, in)
}
func clamp8(v uint32) uint8 {
	if v > 255 {
		return 255
	}
	return uint8(v)
}
func clamp8i(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
