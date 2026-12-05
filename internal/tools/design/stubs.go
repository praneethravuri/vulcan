package design

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func aspectRatio(ctx context.Context, in registry.Input) (registry.Output, error) {
	w, _ := strconv.Atoi(toolutil.Flag(in, "width", "1920"))
	h, _ := strconv.Atoi(toolutil.Flag(in, "height", "1080"))
	g := gcd(w, h)
	return registry.Output{Stdout: fmt.Sprintf("%d:%d\n", w/g, h/g), ContentType: "text/plain"}, nil
}

func borderRadius(ctx context.Context, in registry.Input) (registry.Output, error) {
	r := toolutil.Flag(in, "radius", "8px")
	return registry.Output{Stdout: fmt.Sprintf("border-radius: %s;\n", r), ContentType: "text/css"}, nil
}

func cssShadow(ctx context.Context, in registry.Input) (registry.Output, error) {
	x := toolutil.Flag(in, "x", "0")
	y := toolutil.Flag(in, "y", "4px")
	blur := toolutil.Flag(in, "blur", "12px")
	color := toolutil.Flag(in, "color", "rgba(0,0,0,.2)")
	return registry.Output{Stdout: fmt.Sprintf("box-shadow: %s %s %s %s;\n", x, y, blur, color), ContentType: "text/css"}, nil
}

func textShadowGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	x := toolutil.Flag(in, "x", "1px")
	y := toolutil.Flag(in, "y", "1px")
	blur := toolutil.Flag(in, "blur", "2px")
	color := toolutil.Flag(in, "color", "#000")
	return registry.Output{Stdout: fmt.Sprintf("text-shadow: %s %s %s %s;\n", x, y, blur, color), ContentType: "text/css"}, nil
}

func gradientGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	from := toolutil.Flag(in, "from", "#111")
	to := toolutil.Flag(in, "to", "#666")
	angle := toolutil.Flag(in, "angle", "135deg")
	return registry.Output{Stdout: fmt.Sprintf("background: linear-gradient(%s, %s, %s);\n", angle, from, to), ContentType: "text/css"}, nil
}

func glassmorphismGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `background: rgba(255,255,255,.15);
backdrop-filter: blur(12px);
border: 1px solid rgba(255,255,255,.3);
`
	return registry.Output{Stdout: out, ContentType: "text/css"}, nil
}

func neumorphismGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `background: #e0e0e0;
box-shadow: 8px 8px 16px #bebebe, -8px -8px 16px #ffffff;
border-radius: 16px;
`
	return registry.Output{Stdout: out, ContentType: "text/css"}, nil
}

func neoBrutalismGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `background: #ffeb3b;
border: 3px solid #000;
box-shadow: 6px 6px 0 #000;
`
	return registry.Output{Stdout: out, ContentType: "text/css"}, nil
}

func cssBlobGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: "border-radius: 30% 70% 70% 30% / 30% 30% 70% 70%;\n", ContentType: "text/css"}, nil
}

func cssButtonGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `.btn {
  display: inline-flex;
  padding: 0.75rem 1.25rem;
  border-radius: 999px;
  background: #111;
  color: #fff;
  text-decoration: none;
}
`
	return registry.Output{Stdout: out, ContentType: "text/css"}, nil
}

func cssNoiseGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: "filter: contrast(150%) brightness(100%); background-image: url(\"data:image/svg+xml,...\");\n", ContentType: "text/css"}, nil
}

func dpiCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	px, _ := strconv.ParseFloat(toolutil.Flag(in, "px", "300"), 64)
	inches, _ := strconv.ParseFloat(toolutil.Flag(in, "inches", "1"), 64)
	if inches == 0 {
		return registry.Output{}, fmt.Errorf("inches must be > 0")
	}
	dpi := px / inches
	return registry.Output{Stdout: fmt.Sprintf("dpi=%g\n", dpi), ContentType: "text/plain"}, nil
}

func spacingCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	base, _ := strconv.ParseFloat(toolutil.Flag(in, "base", "8"), 64)
	n, _ := strconv.Atoi(toolutil.Flag(in, "steps", "6"))
	var lines []string
	for i := 1; i <= n; i++ {
		lines = append(lines, fmt.Sprintf("space-%d: %gpx", i, base*float64(i)))
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func typeScale(ctx context.Context, in registry.Input) (registry.Output, error) {
	base, _ := strconv.ParseFloat(toolutil.Flag(in, "base", "16"), 64)
	ratio, _ := strconv.ParseFloat(toolutil.Flag(in, "ratio", "1.25"), 64)
	n, _ := strconv.Atoi(toolutil.Flag(in, "steps", "6"))
	var lines []string
	size := base
	for i := 0; i < n; i++ {
		lines = append(lines, fmt.Sprintf("step-%d: %gpx", i, math.Round(size*100)/100))
		size *= ratio
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func responsiveFontCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	min := toolutil.Flag(in, "min", "1rem")
	pref := toolutil.Flag(in, "preferred", "2vw")
	max := toolutil.Flag(in, "max", "2rem")
	return registry.Output{Stdout: fmt.Sprintf("font-size: clamp(%s, %s, %s);\n", min, pref, max), ContentType: "text/css"}, nil
}

func paletteGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	base := strings.TrimPrefix(toolutil.Flag(in, "base", "#336699"), "#")
	n, _ := strconv.ParseUint(base, 16, 32)
	r, g, b := int(n>>16), int((n>>8)&0xff), int(n&0xff)
	var lines []string
	for i := 0; i < 5; i++ {
		factor := 0.6 + float64(i)*0.15
		lines = append(lines, fmt.Sprintf("#%02X%02X%02X", clamp255(float64(r)*factor), clamp255(float64(g)*factor), clamp255(float64(b)*factor)))
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func fontPairing(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := "heading: Fraunces\nbody: Source Sans 3\nmono: IBM Plex Mono\n"
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func fontInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: fmt.Sprintf("bytes=%d\n", len(s)), ContentType: "text/plain"}, nil
}

func svgInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	meta := map[string]any{"bytes": len(s), "has_svg": strings.Contains(s, "<svg")}
	return registry.Output{Stdout: fmt.Sprintf("bytes=%d\nhas_svg=%v\n", len(s), meta["has_svg"]), ContentType: "text/plain", Meta: meta}, nil
}

func svgOptimizer(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	re := regexp.MustCompile(`>\s+<`)
	out := re.ReplaceAllString(s, "><")
	out = strings.TrimSpace(out)
	return registry.Output{Stdout: out, ContentType: "image/svg+xml"}, nil
}

func svgTools(ctx context.Context, in registry.Input) (registry.Output, error) {
	return svgOptimizer(ctx, in)
}

func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func clamp255(v float64) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v)
}
