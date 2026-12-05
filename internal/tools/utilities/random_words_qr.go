package utilities

import (
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/big"
	mrand "math/rand"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func randomNumber(ctx context.Context, in registry.Input) (registry.Output, error) {
	minV, _ := strconv.ParseInt(toolutil.Flag(in, "min", "0"), 10, 64)
	maxV, _ := strconv.ParseInt(toolutil.Flag(in, "max", "100"), 10, 64)
	if maxV < minV {
		return registry.Output{}, fmt.Errorf("max < min")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(maxV-minV+1))
	if err != nil {
		return registry.Output{}, err
	}
	v := n.Int64() + minV
	return registry.Output{Stdout: fmt.Sprintf("%d\n", v), ContentType: "text/plain", Meta: map[string]any{"value": v}}, nil
}

func randomPicker(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	items := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' })
	if len(items) == 0 {
		return registry.Output{}, fmt.Errorf("no items")
	}
	for i := range items {
		items[i] = strings.TrimSpace(items[i])
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(items))))
	if err != nil {
		return registry.Output{}, err
	}
	pick := items[n.Int64()]
	return registry.Output{Stdout: pick + "\n", ContentType: "text/plain"}, nil
}

func randomColor(ctx context.Context, in registry.Input) (registry.Output, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	out := fmt.Sprintf("#%02X%02X%02X\n", b[0], b[1], b[2])
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func randomName(ctx context.Context, in registry.Input) (registry.Output, error) {
	first := []string{"Ada", "Grace", "Alan", "Lin", "Nikola", "Ada", "Edsger", "Barbara"}
	last := []string{"Lovelace", "Hopper", "Turing", "Torvalds", "Tesla", "Lamport", "Dijkstra", "Liskov"}
	seed := int64(1)
	if v := toolutil.Flag(in, "seed", ""); v != "" {
		fmt.Sscanf(v, "%d", &seed)
	}
	r := mrand.New(mrand.NewSource(seed))
	name := first[r.Intn(len(first))] + " " + last[r.Intn(len(last))]
	return registry.Output{Stdout: name + "\n", ContentType: "text/plain"}, nil
}

func diceRoller(ctx context.Context, in registry.Input) (registry.Output, error) {
	expr := toolutil.Flag(in, "dice", "1d6")
	if v, err := toolutil.ReadText(in); err == nil && strings.TrimSpace(v) != "" {
		expr = strings.TrimSpace(v)
	}
	parts := strings.Split(strings.ToLower(expr), "d")
	if len(parts) != 2 {
		return registry.Output{}, fmt.Errorf("need NdM")
	}
	n, _ := strconv.Atoi(parts[0])
	sides, _ := strconv.Atoi(parts[1])
	if n < 1 || sides < 2 {
		return registry.Output{}, fmt.Errorf("invalid dice")
	}
	var rolls []string
	sum := 0
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(int64(sides)))
		if err != nil {
			return registry.Output{}, err
		}
		x := int(v.Int64()) + 1
		sum += x
		rolls = append(rolls, strconv.Itoa(x))
	}
	return registry.Output{Stdout: fmt.Sprintf("rolls=%s\nsum=%d\n", strings.Join(rolls, ","), sum), ContentType: "text/plain", Meta: map[string]any{"sum": sum}}, nil
}

func numberToWords(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: intToWords(n) + "\n", ContentType: "text/plain"}, nil
}

func amountInWords(ctx context.Context, in registry.Input) (registry.Output, error) {
	return numberToWords(ctx, in)
}

func intToWords(n int64) string {
	if n == 0 {
		return "zero"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	ones := []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	under100 := func(x int64) string {
		if x < 20 {
			return ones[x]
		}
		return strings.TrimSpace(tens[x/10] + " " + ones[x%10])
	}
	under1000 := func(x int64) string {
		if x < 100 {
			return under100(x)
		}
		return strings.TrimSpace(ones[x/100] + " hundred " + under100(x%100))
	}
	scales := []string{"", "thousand", "million", "billion", "trillion"}
	parts := []string{}
	i := 0
	for n > 0 && i < len(scales) {
		chunk := n % 1000
		if chunk > 0 {
			p := under1000(chunk)
			if scales[i] != "" {
				p += " " + scales[i]
			}
			parts = append([]string{p}, parts...)
		}
		n /= 1000
		i++
	}
	out := strings.Join(parts, " ")
	if neg {
		out = "minus " + out
	}
	return strings.Join(strings.Fields(out), " ")
}

func barcodeGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return renderMatrixPNG(in, code39Matrix(strings.ToUpper(strings.TrimSpace(s))), 3)
}

func code39Matrix(s string) [][]bool {
	patterns := map[rune]string{
		'0': "nnnwwnwnn", '1': "wnnwnnnnw", '2': "nnwwnnnnw", '3': "wnwwnnnnn", '4': "nnnwwnnnw",
		'5': "wnnwwnnnn", '6': "nnwwwnnnn", '7': "nnnwnnwnw", '8': "wnnwnnwnn", '9': "nnwwnnwnn",
		'A': "wnnnnwnnw", 'B': "nnwnnwnnw", 'C': "wnwnnwnnn", 'D': "nnnnwwnnw", 'E': "wnnnwwnnn",
		'F': "nnwnwwnnn", 'G': "nnnnnwwnw", 'H': "wnnnnwwnn", 'I': "nnwnnwwnn", 'J': "nnnnwwwnn",
		'K': "wnnnnnnww", 'L': "nnwnnnnww", 'M': "wnwnnnnwn", 'N': "nnnnwnnww", 'O': "wnnnwnnwn",
		'P': "nnwnwnnwn", 'Q': "nnnnnnwww", 'R': "wnnnnnwwn", 'S': "nnwnnnwwn", 'T': "nnnnwnwwn",
		'U': "wwnnnnnnw", 'V': "nwwnnnnnw", 'W': "wwwnnnnnn", 'X': "nwnnwnnnw", 'Y': "wwnnwnnnn",
		'Z': "nwwnwnnnn", '*': "nwnnwnwnn", ' ': "nwwnnnwnn",
	}
	s = "*" + s + "*"
	var bits []bool
	for _, r := range s {
		p, ok := patterns[r]
		if !ok {
			p = patterns['0']
		}
		for i, c := range p {
			width := 1
			if c == 'w' {
				width = 3
			}
			for w := 0; w < width; w++ {
				bits = append(bits, i%2 == 0)
			}
		}
		bits = append(bits, false)
	}
	h := 40
	m := make([][]bool, h)
	for y := 0; y < h; y++ {
		m[y] = append([]bool(nil), bits...)
	}
	return m
}

func renderMatrixPNG(in registry.Input, m [][]bool, scale int) (registry.Output, error) {
	if len(m) == 0 {
		return registry.Output{}, fmt.Errorf("empty matrix")
	}
	h := len(m) * scale
	w := len(m[0]) * scale
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < len(m); y++ {
		for x := 0; x < len(m[y]); x++ {
			c := color.White
			if m[y][x] {
				c = color.Black
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.Set(x*scale+dx, y*scale+dy, c)
				}
			}
		}
	}
	buf := &byteBuf{}
	if err := png.Encode(buf, img); err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, buf.b, "image/png", map[string]any{"width": w, "height": h})
}

type byteBuf struct{ b []byte }

func (b *byteBuf) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}
