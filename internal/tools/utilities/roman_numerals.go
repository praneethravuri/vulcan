package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var romanTable = []struct {
	value int
	glyph string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

func romanNumerals(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	to := strings.ToLower(toolutil.Flag(in, "to", "roman"))
	switch to {
	case "roman":
		n, err := strconv.Atoi(s)
		if err != nil {
			return registry.Output{}, fmt.Errorf("parse int: %w", err)
		}
		if n <= 0 || n > 3999 {
			return registry.Output{}, fmt.Errorf("roman numerals support 1..3999")
		}
		out := intToRoman(n)
		return registry.Output{
			Stdout:      out + "\n",
			ContentType: "text/plain",
			Meta:        map[string]any{"value": n, "roman": out},
		}, nil
	case "int", "integer", "arabic":
		n, err := romanToInt(s)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{
			Stdout:      strconv.Itoa(n) + "\n",
			ContentType: "text/plain",
			Meta:        map[string]any{"value": n, "roman": strings.ToUpper(s)},
		}, nil
	default:
		return registry.Output{}, fmt.Errorf("--to must be roman or int")
	}
}

func intToRoman(n int) string {
	var b strings.Builder
	for _, e := range romanTable {
		for n >= e.value {
			b.WriteString(e.glyph)
			n -= e.value
		}
	}
	return b.String()
}

func romanToInt(s string) (int, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return 0, fmt.Errorf("empty roman numeral")
	}
	values := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	total := 0
	for i := 0; i < len(s); i++ {
		cur, ok := values[s[i]]
		if !ok {
			return 0, fmt.Errorf("invalid roman numeral %q", s)
		}
		if i+1 < len(s) {
			next, ok := values[s[i+1]]
			if !ok {
				return 0, fmt.Errorf("invalid roman numeral %q", s)
			}
			if cur < next {
				total += next - cur
				i++
				continue
			}
		}
		total += cur
	}
	if total <= 0 || total > 3999 {
		return 0, fmt.Errorf("roman numerals support 1..3999")
	}
	return total, nil
}
