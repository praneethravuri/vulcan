package images_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestImageRedactStaysUnavailable(t *testing.T) {
	reg := newImagesReg(t)
	tool, ok := reg.Get("image-redact")
	if !ok || tool.Status != registry.StatusUnavailable {
		t.Fatalf("status=%v ok=%v", tool, ok)
	}
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("err=%v", err)
	}
}

func TestWebcamPhotoUnavailable(t *testing.T) {
	reg := newImagesReg(t)
	tool, ok := reg.Get("webcam-photo")
	if !ok || tool.Status != registry.StatusUnavailable {
		t.Fatalf("status=%v ok=%v", tool, ok)
	}
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "unavailable") || !strings.Contains(strings.ToLower(err.Error()), "webcam") {
		t.Fatalf("err=%v", err)
	}
}

func TestImageOrientPixels(t *testing.T) {
	reg := newImagesReg(t)
	tool := mustOrient(t, reg)
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	pix := []color.NRGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
		{R: 255, G: 255, B: 255, A: 255},
	}
	src.SetNRGBA(0, 0, pix[0])
	src.SetNRGBA(1, 0, pix[1])
	src.SetNRGBA(0, 1, pix[2])
	src.SetNRGBA(1, 1, pix[3])

	want := map[int][4]color.NRGBA{
		1: {pix[0], pix[1], pix[2], pix[3]},
		2: {pix[1], pix[0], pix[3], pix[2]},
		3: {pix[3], pix[2], pix[1], pix[0]},
		4: {pix[2], pix[3], pix[0], pix[1]},
		5: {pix[0], pix[2], pix[1], pix[3]},
		6: {pix[2], pix[0], pix[3], pix[1]},
		7: {pix[3], pix[1], pix[2], pix[0]},
		8: {pix[1], pix[3], pix[0], pix[2]},
	}
	for orient, colors := range want {
		pngBytes := pngWithEXIF(t, src, orient)
		out, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(pngBytes)})
		if err != nil {
			t.Fatalf("orient %d: %v", orient, err)
		}
		got := decodePNGOut(t, out)
		if got.Bounds().Dx() != 2 || got.Bounds().Dy() != 2 {
			t.Fatalf("orient %d size %v", orient, got.Bounds())
		}
		points := []image.Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
		for i, pt := range points {
			if !sameRGB(got.At(pt.X, pt.Y), color.RGBA(colors[i])) {
				t.Fatalf("orient %d pixel %v got %v want %v", orient, pt, got.At(pt.X, pt.Y), colors[i])
			}
		}
		raw := decodeB64(t, out.Stdout)
		if exifOrient(t, raw) != 1 {
			t.Fatalf("orient %d metadata tag=%d", orient, exifOrient(t, raw))
		}
		if !bytes.Contains(raw, []byte("Vu")) {
			t.Fatalf("orient %d dropped EXIF payload", orient)
		}
		if out.Meta["orientation_in"] != orient || out.Meta["orientation_out"] != 1 {
			t.Fatalf("orient %d meta=%v", orient, out.Meta)
		}
	}
}

func TestImageOrientSwapsSides(t *testing.T) {
	reg := newImagesReg(t)
	tool := mustOrient(t, reg)
	src := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	src.SetNRGBA(2, 0, color.NRGBA{B: 255, A: 255})
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(pngWithEXIF(t, src, 6)),
	})
	if err != nil {
		t.Fatal(err)
	}
	img := decodePNGOut(t, out)
	if img.Bounds().Dx() != 1 || img.Bounds().Dy() != 3 {
		t.Fatalf("size %v", img.Bounds())
	}
	if !sameRGB(img.At(0, 2), color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel=%v", img.At(0, 2))
	}
}

func TestImageOrientIdentityAndJPEG(t *testing.T) {
	reg := newImagesReg(t)
	tool := mustOrient(t, reg)
	plain := tinyPNG(t, 4, 2)
	out, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(plain)})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decodeB64(t, out.Stdout), plain) {
		t.Fatal("png without exif was rewritten")
	}
	if out.Meta["orientation_in"] != 1 || out.Meta["exif"] != false {
		t.Fatalf("meta=%v", out.Meta)
	}

	jpg := jpegWithEXIF(t, 4, 2, 6)
	turned, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(jpg)})
	if err != nil {
		t.Fatal(err)
	}
	raw := decodeB64(t, turned.Stdout)
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 2 || cfg.Height != 4 {
		t.Fatalf("jpeg size %dx%d", cfg.Width, cfg.Height)
	}
	if exifOrient(t, raw) != 1 || !bytes.Contains(raw, []byte("Vu")) {
		t.Fatalf("jpeg exif orient=%d", exifOrient(t, raw))
	}
	if bytes.Equal(raw, jpg) {
		t.Fatal("oriented jpeg matches the unrotated input")
	}

	upright := jpegWithEXIF(t, 4, 2, 1)
	same, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(upright)})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decodeB64(t, same.Stdout), upright) {
		t.Fatal("orientation 1 jpeg was rewritten")
	}
}

func TestImageOrientRejectsBadTag(t *testing.T) {
	reg := newImagesReg(t)
	tool := mustOrient(t, reg)
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	src.SetNRGBA(0, 0, color.NRGBA{A: 255})
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(pngWithEXIF(t, src, 9)),
	})
	if err == nil || !strings.Contains(err.Error(), "orientation") {
		t.Fatalf("err=%v", err)
	}
}

func mustOrient(t *testing.T, reg *registry.Registry) *registry.Tool {
	t.Helper()
	tool, ok := reg.Get("image-orient")
	if !ok || tool.Run == nil || tool.Status != registry.StatusImplemented {
		t.Fatal("image-orient is not implemented")
	}
	return tool
}

func pngWithEXIF(t *testing.T, img image.Image, orient int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return insertPNGEXIF(t, buf.Bytes(), testTIFF(orient))
}

func jpegWithEXIF(t *testing.T, w, h, orient int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	img.SetNRGBA(w-1, h-1, color.NRGBA{B: 255, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	payload := append([]byte("Exif\x00\x00"), testTIFF(orient)...)
	seg := make([]byte, 4+len(payload))
	seg[0], seg[1] = 0xff, 0xe1
	binary.BigEndian.PutUint16(seg[2:4], uint16(len(payload)+2))
	copy(seg[4:], payload)
	raw := buf.Bytes()
	out := make([]byte, 0, len(raw)+len(seg))
	out = append(out, raw[:2]...)
	out = append(out, seg...)
	out = append(out, raw[2:]...)
	return out
}

func testTIFF(orient int) []byte {
	body := []byte{
		'I', 'I', 0x2a, 0x00, 0x08, 0x00, 0x00, 0x00,
		0x02, 0x00,
		0x0f, 0x01, 0x02, 0x00, 0x03, 0x00, 0x00, 0x00, 'V', 'u', 0x00, 0x00,
		0x12, 0x01, 0x03, 0x00, 0x01, 0x00, 0x00, 0x00, byte(orient), 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
	}
	return body
}

func insertPNGEXIF(t *testing.T, pngBytes, tiff []byte) []byte {
	t.Helper()
	chunk := make([]byte, 12+len(tiff))
	binary.BigEndian.PutUint32(chunk[0:4], uint32(len(tiff)))
	copy(chunk[4:8], "eXIf")
	copy(chunk[8:], tiff)
	sum := crc32.ChecksumIEEE(chunk[4 : 8+len(tiff)])
	binary.BigEndian.PutUint32(chunk[8+len(tiff):], sum)
	iend := bytes.LastIndex(pngBytes, []byte("IEND"))
	if iend < 4 {
		t.Fatal("missing IEND")
	}
	start := iend - 4
	out := append([]byte{}, pngBytes[:start]...)
	out = append(out, chunk...)
	out = append(out, pngBytes[start:]...)
	return out
}

func exifOrient(t *testing.T, raw []byte) int {
	t.Helper()
	var tiff []byte
	if bytes.HasPrefix(raw, []byte{0x89, 'P', 'N', 'G'}) {
		i := 8
		for i+12 <= len(raw) {
			n := int(binary.BigEndian.Uint32(raw[i : i+4]))
			typ := string(raw[i+4 : i+8])
			if i+12+n > len(raw) {
				break
			}
			if typ == "eXIf" {
				tiff = raw[i+8 : i+8+n]
				break
			}
			i += 12 + n
		}
	} else {
		idx := bytes.Index(raw, []byte("Exif\x00\x00"))
		if idx < 0 || idx+6 > len(raw) {
			t.Fatal("missing jpeg exif")
		}
		tiff = raw[idx+6:]
	}
	if len(tiff) < 38 || string(tiff[0:2]) != "II" {
		t.Fatalf("tiff %d", len(tiff))
	}
	return int(tiff[30])
}

func decodeB64(t *testing.T, stdout string) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(stdout))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
