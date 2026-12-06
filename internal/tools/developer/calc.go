package developer

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func semverParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimPrefix(strings.TrimSpace(mustText(in)), "v")
	parts := strings.SplitN(s, "-", 2)
	core := strings.Split(parts[0], ".")
	if len(core) < 3 {
		return registry.Output{}, fmt.Errorf("need MAJOR.MINOR.PATCH")
	}
	meta := map[string]any{"major": core[0], "minor": core[1], "patch": core[2]}
	if len(parts) > 1 {
		meta["prerelease"] = parts[1]
	}
	b, _ := json.MarshalIndent(meta, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json", Meta: meta}, nil
}

func semverCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimPrefix(strings.TrimSpace(mustText(in)), "v")
	bump := strings.ToLower(toolutil.Flag(in, "bump", "patch"))
	parts := strings.Split(strings.Split(s, "-")[0], ".")
	if len(parts) < 3 {
		return registry.Output{}, fmt.Errorf("need MAJOR.MINOR.PATCH")
	}
	maj, _ := strconv.Atoi(parts[0])
	min, _ := strconv.Atoi(parts[1])
	pat, _ := strconv.Atoi(parts[2])
	switch bump {
	case "major":
		maj++
		min, pat = 0, 0
	case "minor":
		min++
		pat = 0
	default:
		pat++
	}
	out := fmt.Sprintf("%d.%d.%d\n", maj, min, pat)
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func cronHelper(ctx context.Context, in registry.Input) (registry.Output, error) {
	expr := strings.TrimSpace(mustText(in))
	if expr == "" {
		expr = toolutil.Flag(in, "expr", "*/5 * * * *")
	}
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return registry.Output{}, fmt.Errorf("need 5-field cron")
	}
	out := fmt.Sprintf("minute=%s hour=%s dom=%s month=%s dow=%s\n", parts[0], parts[1], parts[2], parts[3], parts[4])
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func goldenRatio(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimSpace(mustText(in))
	n := 1.0
	if s != "" {
		var err error
		n, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	phi := (1 + math.Sqrt(5)) / 2
	return registry.Output{
		Stdout:      fmt.Sprintf("phi=%g\nn*phi=%g\nn/phi=%g\n", phi, n*phi, n/phi),
		ContentType: "text/plain",
	}, nil
}

func gridCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	cols, _ := strconv.Atoi(toolutil.Flag(in, "columns", "12"))
	gutter, _ := strconv.Atoi(toolutil.Flag(in, "gutter", "16"))
	width, _ := strconv.Atoi(toolutil.Flag(in, "width", "1200"))
	totalGutter := gutter * (cols - 1)
	colW := float64(width-totalGutter) / float64(cols)
	return registry.Output{
		Stdout:      fmt.Sprintf("columns=%d\ncolumn_width=%g\ngutter=%d\nwidth=%d\n", cols, colW, gutter, width),
		ContentType: "text/plain",
	}, nil
}

func morseCode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	table := map[rune]string{
		'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".", 'F': "..-.", 'G': "--.", 'H': "....",
		'I': "..", 'J': ".---", 'K': "-.-", 'L': ".-..", 'M': "--", 'N': "-.", 'O': "---", 'P': ".--.",
		'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-", 'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-",
		'Y': "-.--", 'Z': "--..", '0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
		'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.", ' ': "/",
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "encode"))
	if mode == "decode" {
		rev := map[string]rune{}
		for k, v := range table {
			rev[v] = k
		}
		var b strings.Builder
		for _, part := range strings.Fields(s) {
			if r, ok := rev[part]; ok {
				b.WriteRune(r)
			}
		}
		return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
	}
	var parts []string
	for _, r := range strings.ToUpper(s) {
		if m, ok := table[r]; ok {
			parts = append(parts, m)
		}
	}
	return registry.Output{Stdout: strings.Join(parts, " ") + "\n", ContentType: "text/plain"}, nil
}
