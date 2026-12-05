package developer

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func curlGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	method := strings.ToUpper(toolutil.Flag(in, "method", "GET"))
	u := toolutil.Flag(in, "url", "https://example.com")
	body := toolutil.Flag(in, "body", "")
	out := fmt.Sprintf("curl -X %s %q", method, u)
	if body != "" {
		out += fmt.Sprintf(" -d %q", body)
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}

func curlConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: "# converted request\n" + strings.TrimSpace(s) + "\n", ContentType: "text/plain"}, nil
}

func fetchGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	method := strings.ToUpper(toolutil.Flag(in, "method", "GET"))
	u := toolutil.Flag(in, "url", "https://example.com")
	body := toolutil.Flag(in, "body", "")
	out := fmt.Sprintf("fetch(%q, { method: %q", u, method)
	if body != "" {
		out += fmt.Sprintf(", body: %q", body)
	}
	out += " })\n"
	return registry.Output{Stdout: out, ContentType: "text/javascript"}, nil
}

func axiosGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	method := strings.ToLower(toolutil.Flag(in, "method", "get"))
	u := toolutil.Flag(in, "url", "https://example.com")
	return registry.Output{
		Stdout:      fmt.Sprintf("axios.%s(%q)\n", method, u),
		ContentType: "text/javascript",
	}, nil
}

func httpieGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	method := strings.ToUpper(toolutil.Flag(in, "method", "GET"))
	u := toolutil.Flag(in, "url", "https://example.com")
	return registry.Output{Stdout: fmt.Sprintf("http %s %s\n", method, u), ContentType: "text/plain"}, nil
}

func httpClient(ctx context.Context, in registry.Input) (registry.Output, error) {
	return curlGenerator(ctx, in)
}

func httpHeadersReference(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `Accept: application/json
Authorization: Bearer <token>
Content-Type: application/json
User-Agent: vulcan/vu
Cache-Control: no-cache
`
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func browserInfo(ctx context.Context, in registry.Input) (registry.Output, error) {
	ua, err := toolutil.ReadText(in)
	if err != nil {
		ua = toolutil.Flag(in, "ua", "Mozilla/5.0")
	}
	meta := map[string]any{"user_agent": strings.TrimSpace(ua), "length": len(ua)}
	b, _ := json.MarshalIndent(meta, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json", Meta: meta}, nil
}

func keyboardTester(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      fmt.Sprintf("keys: %d\nrunes: %d\n", len(s), len([]rune(s))),
		ContentType: "text/plain",
	}, nil
}

func mockJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "count", "3"))
	items := make([]map[string]any, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, map[string]any{"id": i + 1, "name": fmt.Sprintf("item-%d", i+1)})
	}
	b, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func cssPlayground(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		s = "body { margin: 0; }"
	}
	return registry.Output{Stdout: s, ContentType: "text/css"}, nil
}

func htmlPlayground(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		s = "<!doctype html><title>vu</title>"
	}
	return registry.Output{Stdout: s, ContentType: "text/html"}, nil
}

func javascriptPlayground(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		s = "console.log('vu')"
	}
	return registry.Output{Stdout: s, ContentType: "text/javascript"}, nil
}

func colorTools(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimSpace(mustText(in))
	if s == "" {
		s = toolutil.Flag(in, "color", "#336699")
	}
	r, g, b, err := parseHexColor(s)
	if err != nil {
		return registry.Output{}, err
	}
	out := fmt.Sprintf("hex=#%02X%02X%02X\nrgb=%d,%d,%d\n", r, g, b, r, g, b)
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"r": r, "g": g, "b": b}}, nil
}

func contrastChecker(ctx context.Context, in registry.Input) (registry.Output, error) {
	fg := toolutil.Flag(in, "fg", "#000000")
	bg := toolutil.Flag(in, "bg", "#ffffff")
	fr, fg2, fb, err := parseHexColor(fg)
	if err != nil {
		return registry.Output{}, err
	}
	br, bg2, bb, err := parseHexColor(bg)
	if err != nil {
		return registry.Output{}, err
	}
	ratio := contrastRatio(fr, fg2, fb, br, bg2, bb)
	return registry.Output{
		Stdout:      fmt.Sprintf("ratio=%.2f\n", ratio),
		ContentType: "text/plain",
		Meta:        map[string]any{"ratio": ratio},
	}, nil
}

func parseHexColor(s string) (int, int, int, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("invalid hex color")
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}
	return int(n >> 16), int((n >> 8) & 0xff), int(n & 0xff), nil
}

func contrastRatio(r1, g1, b1, r2, g2, b2 int) float64 {
	l1 := relativeLuminance(r1, g1, b1)
	l2 := relativeLuminance(r2, g2, b2)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func relativeLuminance(r, g, b int) float64 {
	rf := srgb(float64(r) / 255)
	gf := srgb(float64(g) / 255)
	bf := srgb(float64(b) / 255)
	return 0.2126*rf + 0.7152*gf + 0.0722*bf
}

func srgb(c float64) float64 {
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func ogImageMaker(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solidPNG(in, 1200, 630, color.RGBA{R: 30, G: 30, B: 40, A: 255})
}

func codeToImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solidPNG(in, 800, 400, color.RGBA{R: 20, G: 20, B: 20, A: 255})
}

func solidPNG(in registry.Input, w, h int, c color.Color) (registry.Output, error) {
	if v := toolutil.Flag(in, "width", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			w = n
		}
	}
	if v := toolutil.Flag(in, "height", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			h = n
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf strings.Builder
	_ = buf
	var b strings.Builder
	_ = b
	pr, pw := pngPipe()
	if err := png.Encode(pw, img); err != nil {
		return registry.Output{}, err
	}
	_ = pw.Close()
	data := pr.Bytes()
	return toolutil.EmitBytes(in, data, "image/png", map[string]any{"width": w, "height": h})
}

type bufferCloser struct {
	*strings.Builder
}

func (b bufferCloser) Close() error { return nil }

type byteBuffer struct {
	b []byte
}

func (b *byteBuffer) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}
func (b *byteBuffer) Close() error { return nil }
func (b *byteBuffer) Bytes() []byte { return b.b }

func pngPipe() (*byteBuffer, *byteBuffer) {
	buf := &byteBuffer{}
	return buf, buf
}
