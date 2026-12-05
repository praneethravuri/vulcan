package developer

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func snakeCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "snake")
}
func kebabCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "kebab")
}
func camelCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "camel")
}
func pascalCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "pascal")
}
func constantCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "constant")
}
func dotCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "dot")
}
func pathCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "path")
}
func sentenceCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "sentence")
}
func titleCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	return convertCaseTool(in, "title")
}

func convertCaseTool(in registry.Input, target string) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := convertCase(s, target)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"case": target}}, nil
}

func convertCase(s, target string) (string, error) {
	words := splitWords(s)
	switch target {
	case "snake":
		return strings.ToLower(strings.Join(words, "_")), nil
	case "kebab":
		return strings.ToLower(strings.Join(words, "-")), nil
	case "camel":
		return joinCamel(words, false), nil
	case "pascal":
		return joinCamel(words, true), nil
	case "constant":
		return strings.ToUpper(strings.Join(words, "_")), nil
	case "dot":
		return strings.ToLower(strings.Join(words, ".")), nil
	case "path":
		return strings.ToLower(strings.Join(words, "/")), nil
	case "title":
		for i, w := range words {
			if w == "" {
				continue
			}
			r := []rune(strings.ToLower(w))
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
		return strings.Join(words, " "), nil
	case "sentence":
		joined := strings.ToLower(strings.Join(words, " "))
		if joined == "" {
			return "", nil
		}
		r := []rune(joined)
		r[0] = unicode.ToUpper(r[0])
		return string(r), nil
	default:
		return "", fmt.Errorf("unsupported case %q", target)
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
		case unicode.IsLetter(r) || unicode.IsDigit(r):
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

func slugGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := convertCase(s, "kebab")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}
