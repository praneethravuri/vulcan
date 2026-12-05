package media_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/media"
)

func TestRegisterWave4MediaTools(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	media.Register(reg)
	ids := []string{
		"tone-generator",
		"noise-generator",
		"dtmf-generator",
		"gif-frames",
		"gif-maker",
		"gif-maker-media",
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

func TestCaptureToolsUnavailable(t *testing.T) {
	reg := newMediaReg(t)
	for _, tc := range []struct {
		id   string
		need string
	}{
		{"voice-recorder", "microphone"},
		{"screen-recorder", "screen"},
		{"webcam-recorder", "webcam"},
	} {
		tool, ok := reg.Get(tc.id)
		if !ok || tool.Status != registry.StatusUnavailable {
			t.Fatalf("%s status=%v ok=%v", tc.id, tool, ok)
		}
		_, err := tool.Run(context.Background(), registry.Input{})
		if err == nil || !strings.Contains(err.Error(), "unavailable") || !strings.Contains(strings.ToLower(err.Error()), tc.need) {
			t.Fatalf("%s err=%v", tc.id, err)
		}
	}
	for _, item := range reg.List(registry.ListOptions{}) {
		switch item.ID {
		case "voice-recorder", "screen-recorder", "webcam-recorder":
			t.Fatalf("%s visible in default list", item.ID)
		}
	}
}

func TestToneGeneratorWAVHeaderAndOut(t *testing.T) {
	reg := newMediaReg(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "tone.wav")
	tool, _ := reg.Get("tone-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"freq":    "440",
			"seconds": "0.05",
			"rate":    "8000",
			"out":     outPath,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	assertWAV(t, raw, 8000, 1, 16)
	wantSamples := 400
	if dataSize := int(binary.LittleEndian.Uint32(raw[40:44])); dataSize != wantSamples*2 {
		t.Fatalf("data size=%d want %d", dataSize, wantSamples*2)
	}
	if out.Meta["encoding"] == "base64" {
		t.Fatalf("file out should not base64: %v", out.Meta)
	}
	if out.ContentType != "audio/wav" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
}

func TestToneGeneratorBase64AndSinePeak(t *testing.T) {
	reg := newMediaReg(t)
	tool, _ := reg.Get("tone-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"freq":    "1000",
			"seconds": "0.01",
			"rate":    "10000",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v", out.Meta)
	}
	raw := decodeB64(t, out.Stdout)
	assertWAV(t, raw, 10000, 1, 16)
	pcm := raw[44:]
	var peak int16
	for i := 0; i+1 < len(pcm); i += 2 {
		s := int16(binary.LittleEndian.Uint16(pcm[i : i+2]))
		if s < 0 {
			s = -s
		}
		if s > peak {
			peak = s
		}
	}
	if peak < 1000 {
		t.Fatalf("expected audible sine peak, got %d", peak)
	}
}

func TestNoiseGeneratorWhiteWAV(t *testing.T) {
	reg := newMediaReg(t)
	tool, _ := reg.Get("noise-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"seconds": "0.02",
			"rate":    "16000",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := decodeB64(t, out.Stdout)
	assertWAV(t, raw, 16000, 1, 16)
	pcm := raw[44:]
	var sum float64
	var nonzero int
	for i := 0; i+1 < len(pcm); i += 2 {
		s := int16(binary.LittleEndian.Uint16(pcm[i : i+2]))
		sum += float64(s)
		if s != 0 {
			nonzero++
		}
	}
	n := len(pcm) / 2
	if nonzero < n/4 {
		t.Fatalf("expected white noise variation, nonzero=%d of %d", nonzero, n)
	}
	mean := sum / float64(n)
	if math.Abs(mean) > 5000 {
		t.Fatalf("noise mean too biased: %v", mean)
	}
}

func TestDTMFGeneratorDigits(t *testing.T) {
	reg := newMediaReg(t)
	tool, _ := reg.Get("dtmf-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"12#"},
		Flags: map[string]string{
			"seconds": "0.05",
			"rate":    "8000",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := decodeB64(t, out.Stdout)
	assertWAV(t, raw, 8000, 1, 16)
	if out.Meta["digits"] != "12#" {
		t.Fatalf("meta=%v", out.Meta)
	}
	samples := len(raw[44:]) / 2
	if samples < 800 {
		t.Fatalf("too few samples for 3 digits: %d", samples)
	}
}

func TestGIFFramesExtractPNG(t *testing.T) {
	reg := newMediaReg(t)
	gifBytes := tinyAnimGIF(t, 2)
	dir := t.TempDir()
	outDir := filepath.Join(dir, "frames")
	inPath := filepath.Join(dir, "in.gif")
	if err := os.WriteFile(inPath, gifBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("gif-frames")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"in":  inPath,
			"out": outDir,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("frames=%d meta=%v", len(entries), out.Meta)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".png") {
			t.Fatalf("expected png, got %s", e.Name())
		}
		raw, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
	}
	if out.Meta["frames"] != 2 {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestGIFMakerAndAlias(t *testing.T) {
	reg := newMediaReg(t)
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	p2 := filepath.Join(dir, "b.png")
	writePNG(t, p1, 4, 4, color.RGBA{R: 255, A: 255})
	writePNG(t, p2, 4, 4, color.RGBA{B: 255, A: 255})
	outPath := filepath.Join(dir, "out.gif")

	tool, _ := reg.Get("gif-maker")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{p1, p2},
		Flags: map[string]string{
			"delay": "100",
			"out":   outPath,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != 2 {
		t.Fatalf("frames=%d", len(g.Image))
	}
	if len(g.Delay) != 2 || g.Delay[0] != 10 {
		t.Fatalf("delay=%v (want 10 cs for 100ms)", g.Delay)
	}
	if out.ContentType != "image/gif" {
		t.Fatalf("content_type=%q", out.ContentType)
	}

	alias, _ := reg.Get("gif-maker-media")
	aliasOut, err := alias.Run(context.Background(), registry.Input{
		Args:  []string{p1, p2},
		Flags: map[string]string{"delay": "50"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if aliasOut.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v", aliasOut.Meta)
	}
	aliasRaw := decodeB64(t, aliasOut.Stdout)
	ag, err := gif.DecodeAll(bytes.NewReader(aliasRaw))
	if err != nil {
		t.Fatal(err)
	}
	if len(ag.Image) != 2 || ag.Delay[0] != 5 {
		t.Fatalf("alias frames=%d delay=%v", len(ag.Image), ag.Delay)
	}
}

func TestToneRejectsBadFlags(t *testing.T) {
	reg := newMediaReg(t)
	tool, _ := reg.Get("tone-generator")
	_, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"freq": "0", "seconds": "1"},
	})
	if err == nil || !strings.Contains(err.Error(), "freq") {
		t.Fatalf("err=%v", err)
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"freq":    "440",
			"seconds": "0.01",
			"rate":    "4294967296",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "rate") {
		t.Fatalf("huge rate err=%v", err)
	}
}

func newMediaReg(t *testing.T) *registry.Registry {
	t.Helper()
	reg := registry.New(mustCatalog(t))
	media.Register(reg)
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

func decodeB64(t *testing.T, s string) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assertWAV(t *testing.T, raw []byte, rate, channels, bits int) {
	t.Helper()
	if len(raw) < 44 {
		t.Fatalf("wav too short: %d", len(raw))
	}
	if string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		t.Fatalf("bad riff/wave magic")
	}
	if string(raw[12:16]) != "fmt " || string(raw[36:40]) != "data" {
		t.Fatalf("missing fmt/data chunks")
	}
	if binary.LittleEndian.Uint16(raw[22:24]) != uint16(channels) {
		t.Fatalf("channels=%d", binary.LittleEndian.Uint16(raw[22:24]))
	}
	if binary.LittleEndian.Uint32(raw[24:28]) != uint32(rate) {
		t.Fatalf("rate=%d", binary.LittleEndian.Uint32(raw[24:28]))
	}
	if binary.LittleEndian.Uint16(raw[34:36]) != uint16(bits) {
		t.Fatalf("bits=%d", binary.LittleEndian.Uint16(raw[34:36]))
	}
}

func tinyAnimGIF(t *testing.T, frames int) []byte {
	t.Helper()
	pal := color.Palette{
		color.RGBA{A: 255},
		color.RGBA{R: 255, A: 255},
		color.RGBA{B: 255, A: 255},
	}
	g := &gif.GIF{LoopCount: 0}
	for i := 0; i < frames; i++ {
		img := image.NewPaletted(image.Rect(0, 0, 3, 3), pal)
		img.SetColorIndex(1, 1, uint8(1+i%2))
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 5)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writePNG(t *testing.T, path string, w, h int, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
