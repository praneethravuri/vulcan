package images_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/images"
)

func TestRegisterWave2ImageTools(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	images.Register(reg)
	ids := []string{
		"image-dimensions",
		"image-resize",
		"image-rotate",
		"image-flip",
		"image-crop",
		"grayscale-image",
		"invert-image",
		"image-convert",
		"image-compress",
	}
	for _, id := range ids {
		tool, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing catalog id %s", id)
		}
		if tool.Status != registry.StatusImplemented || tool.Run == nil {
			t.Fatalf("%s status=%s run_nil=%v", id, tool.Status, tool.Run == nil)
		}
	}
}

func TestImageDimensions(t *testing.T) {
	reg := newImagesReg(t)
	pngBytes := tinyPNG(t, 8, 4)
	tool, _ := reg.Get("image-dimensions")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(pngBytes),
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType != "text/plain" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
	if out.Meta["width"] != 8 || out.Meta["height"] != 4 {
		t.Fatalf("meta=%v", out.Meta)
	}
	if !strings.Contains(out.Stdout, "width: 8") || !strings.Contains(out.Stdout, "height: 4") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	if _, has := out.Meta["encoding"]; has {
		t.Fatalf("dimensions must not emit image encoding meta: %v", out.Meta)
	}
}

func TestImageResizePercentAndOutFile(t *testing.T) {
	reg := newImagesReg(t)
	pngBytes := tinyPNG(t, 10, 10)
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.png")
	outPath := filepath.Join(dir, "out.png")
	if err := os.WriteFile(inPath, pngBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("image-resize")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"in":      inPath,
			"out":     outPath,
			"percent": "50",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(got))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 5 || cfg.Height != 5 {
		t.Fatalf("got %dx%d", cfg.Width, cfg.Height)
	}
	if out.Meta["encoding"] == "base64" {
		t.Fatalf("file out should not base64: %v", out.Meta)
	}
}

func TestImageResizeWidthHeightBase64(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-resize")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 8, 4)),
		Flags: map[string]string{"width": "4", "height": "2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType != "image/png" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
	if out.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v", out.Meta)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 4 || cfg.Height != 2 {
		t.Fatalf("got %dx%d", cfg.Width, cfg.Height)
	}
}

func TestImageRotate(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-rotate")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 8, 4)),
		Flags: map[string]string{"angle": "90"},
	})
	if err != nil {
		t.Fatal(err)
	}
	img := decodePNGOut(t, out)
	b := img.Bounds()
	if b.Dx() != 4 || b.Dy() != 8 {
		t.Fatalf("got %dx%d", b.Dx(), b.Dy())
	}
}

func TestImageFlip(t *testing.T) {
	reg := newImagesReg(t)
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 0, color.RGBA{B: 255, A: 255})
	tool, _ := reg.Get("image-flip")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(encodePNG(t, src)),
		Flags: map[string]string{"direction": "h"},
	})
	if err != nil {
		t.Fatal(err)
	}
	img := decodePNGOut(t, out)
	if !sameRGB(img.At(0, 0), color.RGBA{B: 255, A: 255}) || !sameRGB(img.At(1, 0), color.RGBA{R: 255, A: 255}) {
		t.Fatalf("flip failed: %#v %#v", img.At(0, 0), img.At(1, 0))
	}
}

func TestImageCrop(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-crop")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 10, 10)),
		Flags: map[string]string{"x": "2", "y": "3", "width": "4", "height": "5"},
	})
	if err != nil {
		t.Fatal(err)
	}
	img := decodePNGOut(t, out)
	if img.Bounds().Dx() != 4 || img.Bounds().Dy() != 5 {
		t.Fatalf("got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func TestGrayscaleAndInvert(t *testing.T) {
	reg := newImagesReg(t)
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	raw := encodePNG(t, src)

	grayTool, _ := reg.Get("grayscale-image")
	grayOut, err := grayTool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(raw)})
	if err != nil {
		t.Fatal(err)
	}
	grayImg := decodePNGOut(t, grayOut)
	gn := color.NRGBAModel.Convert(grayImg.At(0, 0)).(color.NRGBA)
	if gn.R != gn.G || gn.G != gn.B {
		t.Fatalf("not gray: %+v", gn)
	}
	if gn.A != 128 {
		t.Fatalf("grayscale alpha=%d", gn.A)
	}

	invTool, _ := reg.Get("invert-image")
	invOut, err := invTool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(raw)})
	if err != nil {
		t.Fatal(err)
	}
	invImg := decodePNGOut(t, invOut)
	in := color.NRGBAModel.Convert(invImg.At(0, 0)).(color.NRGBA)
	if in.R != 55 || in.G != 155 || in.B != 205 || in.A != 128 {
		t.Fatalf("invert got %+v", in)
	}
}

func TestImageResizeRejectsNonfinitePercent(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-resize")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 2, 2)),
		Flags: map[string]string{"percent": "NaN"},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid --percent") {
		t.Fatalf("err=%v", err)
	}
}

func TestImageConvertRejectsWebP(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-convert")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 2, 2)),
		Flags: map[string]string{"format": "webp"},
	})
	if err == nil {
		t.Fatal("expected error for webp")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "webp") {
		t.Fatalf("error=%v", err)
	}
}

func TestImageConvertJPEG(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-convert")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tinyPNG(t, 3, 3)),
		Flags: map[string]string{"format": "jpeg"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType != "image/jpeg" || out.Meta["encoding"] != "base64" {
		t.Fatalf("out=%+v", out)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 2 || raw[0] != 0xff || raw[1] != 0xd8 {
		t.Fatalf("not jpeg magic")
	}
}

func TestImageCompressQuality(t *testing.T) {
	reg := newImagesReg(t)
	tool, _ := reg.Get("image-compress")
	src := tinyPNG(t, 20, 20)
	hi, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(src),
		Flags: map[string]string{"quality": "95"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lo, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(src),
		Flags: map[string]string{"quality": "10"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if hi.ContentType != "image/jpeg" || lo.ContentType != "image/jpeg" {
		t.Fatalf("hi=%s lo=%s", hi.ContentType, lo.ContentType)
	}
	hiRaw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(hi.Stdout))
	loRaw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(lo.Stdout))
	if len(loRaw) >= len(hiRaw) {
		t.Fatalf("expected lower quality smaller: lo=%d hi=%d", len(loRaw), len(hiRaw))
	}
	q, ok := lo.Meta["quality"]
	if !ok {
		t.Fatalf("missing quality meta: %v", lo.Meta)
	}
	switch v := q.(type) {
	case int:
		if v != 10 {
			t.Fatalf("quality=%v", q)
		}
	case float64:
		if int(v) != 10 {
			t.Fatalf("quality=%v", q)
		}
	default:
		if s, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(q))); err != nil || s != 10 {
			t.Fatalf("quality=%v", q)
		}
	}
}


func TestBMPToPNG(t *testing.T) {
	reg := newImagesReg(t)
	dir := t.TempDir()
	bmpPath := filepath.Join(dir, "in.bmp")
	outPath := filepath.Join(dir, "out.png")
	bmp := []byte{
		0x42, 0x4D, 0x46, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x36, 0x00, 0x00, 0x00,
		0x28, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00, 0x01, 0x00, 0x18, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x13, 0x0B, 0x00, 0x00, 0x13, 0x0B, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0xFF, 0x00, 0xFF, 0x00, 0x00, 0x00,
		0xFF, 0x00, 0x00, 0x00, 0xFF, 0x00, 0x00, 0x00,
	}
	if err := os.WriteFile(bmpPath, bmp, 0o644); err != nil {
		t.Fatal(err)
	}
	tool, ok := reg.Get("bmp-to-png")
	if !ok || tool.Run == nil {
		t.Fatal("missing bmp-to-png")
	}
	if _, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": bmpPath, "out": outPath},
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 8 || raw[0] != 0x89 || string(raw[1:4]) != "PNG" {
		t.Fatalf("not png: %v", raw[:8])
	}
}

func TestGammaCorrectionUsesFlag(t *testing.T) {
	reg := newImagesReg(t)
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.png")
	if err := os.WriteFile(inPath, tinyPNG(t, 4, 4), 0o644); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("gamma-correction")
	if _, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": inPath, "gamma": "1.2", "out": filepath.Join(dir, "out.png")},
	}); err != nil {
		t.Fatal(err)
	}
}

func newImagesReg(t *testing.T) *registry.Registry {
	t.Helper()
	reg := registry.New(mustCatalog(t))
	images.Register(reg)
	return reg
}

func mustCatalog(t *testing.T) catalog.File {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func tinyPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 20), G: uint8(y * 20), B: 100, A: 255})
		}
	}
	return encodePNG(t, img)
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodePNGOut(t *testing.T, out registry.Output) image.Image {
	t.Helper()
	if out.Meta["encoding"] != "base64" {
		t.Fatalf("expected base64 encoding, meta=%v", out.Meta)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func sameRGB(c color.Color, want color.RGBA) bool {
	r, g, b, a := c.RGBA()
	return uint8(r>>8) == want.R && uint8(g>>8) == want.G && uint8(b>>8) == want.B && uint8(a>>8) == want.A
}
