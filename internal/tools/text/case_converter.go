package text

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func caseConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	target := strings.ToLower(toolutil.Flag(in, "case", "snake"))
	out, err := convertCase(s, target)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"case": target}}, nil
}

func convertCase(s, target string) (string, error) {
	words := splitWords(s)
	switch target {
	case "snake", "snake_case":
		return strings.ToLower(strings.Join(words, "_")), nil
	case "kebab", "kebab-case":
		return strings.ToLower(strings.Join(words, "-")), nil
	case "camel", "camelcase":
		return joinCamel(words, false), nil
	case "pascal", "pascalcase":
		return joinCamel(words, true), nil
	case "constant", "constant_case", "screaming_snake":
		return strings.ToUpper(strings.Join(words, "_")), nil
	case "lower", "lowercase":
		return strings.ToLower(s), nil
	case "upper", "uppercase":
		return strings.ToUpper(s), nil
	case "title", "titlecase":
		for i, w := range words {
			if w == "" {
				continue
			}
			r := []rune(strings.ToLower(w))
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
		return strings.Join(words, " "), nil
	default:
		return "", fmt.Errorf("unsupported case %q (snake|kebab|camel|pascal|constant|lower|upper|title)", target)
	}
}

func splitWords(s string) []string {
	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}
	runes := []rune(s)
	for i, r := range runes {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r):
			if i > 0 && unicode.IsUpper(r) && b.Len() > 0 {
				prev := runes[i-1]
				nextUpper := i+1 < len(runes) && unicode.IsUpper(runes[i+1])
				if unicode.IsLower(prev) || (unicode.IsUpper(prev) && !nextUpper && i+1 < len(runes) && unicode.IsLetter(runes[i+1])) {
					flush()
				}
			}
			b.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return words
}

func joinCamel(words []string, pascal bool) string {
	var b strings.Builder
	for i, w := range words {
		if w == "" {
			continue
		}
		r := []rune(strings.ToLower(w))
		if pascal || i > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		b.WriteString(string(r))
	}
	return b.String()
}
