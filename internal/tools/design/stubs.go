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
	w, err := strconv.Atoi(toolutil.Flag(in, "width", "1920"))
	if err != nil || w <= 0 {
		return registry.Output{}, fmt.Errorf("width must be > 0")
	}
	h, err := strconv.Atoi(toolutil.Flag(in, "height", "1080"))
	if err != nil || h <= 0 {
		return registry.Output{}, fmt.Errorf("height must be > 0")
	}
	g := gcd(w, h)
	return registry.Output{Stdout: fmt.Sprintf("%d:%d\n", w/g, h/g), ContentType: "text/plain"}, nil
}

func borderRadius(ctx context.Context, in registry.Input) (registry.Output, error) {
	r := toolutil.Flag(in, "radius", "8px")
	return registry.Output{Stdout: fmt.Sprintf("border-radius: %s;\n", r), ContentType: "text/css"}, nil
}

func shadowCSS(property, defX, defY, defBlur, defColor string) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		x := toolutil.Flag(in, "x", defX)
		y := toolutil.Flag(in, "y", defY)
		blur := toolutil.Flag(in, "blur", defBlur)
		color := toolutil.Flag(in, "color", defColor)
		return registry.Output{Stdout: fmt.Sprintf("%s: %s %s %s %s;\n", property, x, y, blur, color), ContentType: "text/css"}, nil
	}
}

func staticCSS(out string) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		return registry.Output{Stdout: out, ContentType: "text/css"}, nil
	}
}

func staticText(out string) func(context.Context, registry.Input) (registry.Output, error) {
	return func(ctx context.Context, in registry.Input) (registry.Output, error) {
		return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
	}
}

func gradientGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	from := toolutil.Flag(in, "from", "#111")
	to := toolutil.Flag(in, "to", "#666")
	angle := strings.TrimSpace(toolutil.Flag(in, "angle", "135deg"))
	if angle == "" {
		angle = "135deg"
	} else if matched, _ := regexp.MatchString(`^-?\d+(\.\d+)?$`, angle); matched {
		angle += "deg"
	}
	return registry.Output{Stdout: fmt.Sprintf("background: linear-gradient(%s, %s, %s);\n", angle, from, to), ContentType: "text/css"}, nil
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

func svgInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	hasSVG := strings.Contains(s, "<svg")
	meta := map[string]any{"bytes": len(s), "has_svg": hasSVG}
	return registry.Output{Stdout: fmt.Sprintf("bytes=%d\nhas_svg=%v\n", len(s), hasSVG), ContentType: "text/plain", Meta: meta}, nil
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
