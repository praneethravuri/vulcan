package text

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/toolutil"
)

// Register wave-1 text tools.
func Register(reg *registry.Registry) {
	reg.MustRegister("character-counter", characterCounter)
	reg.MustRegister("case-converter", caseConverter)
	reg.MustRegister("lowercase", lowerCase)
	reg.MustRegister("uppercase", upperCase)
	reg.MustRegister("lorem-ipsum", loremIpsum)
	reg.MustRegister("find-replace", findReplace)
}

func characterCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	chars := utf8.RuneCountInString(s)
	bytes := len(s)
	words := len(strings.Fields(s))
	lines := 0
	if s != "" {
		lines = strings.Count(s, "\n") + 1
		if strings.HasSuffix(s, "\n") {
			lines--
		}
	}
	out := fmt.Sprintf("characters: %d\nbytes: %d\nwords: %d\nlines: %d\n", chars, bytes, words, lines)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"characters": chars,
			"bytes":      bytes,
			"words":      words,
			"lines":      lines,
		},
	}, nil
}

func lowerCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: strings.ToLower(s), ContentType: "text/plain"}, nil
}

func upperCase(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: strings.ToUpper(s), ContentType: "text/plain"}, nil
}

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

func findReplace(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	find := toolutil.Flag(in, "find", "")
	if find == "" {
		return registry.Output{}, fmt.Errorf("--find is required")
	}
	repl := toolutil.Flag(in, "replace", "")
	out := strings.ReplaceAll(s, find, repl)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta:        map[string]any{"replacements": strings.Count(s, find)},
	}, nil
}

var loremWords = []string{
	"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit",
	"sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore",
	"magna", "aliqua", "ut", "enim", "ad", "minim", "veniam", "quis", "nostrud",
	"exercitation", "ullamco", "laboris", "nisi", "ut", "aliquip", "ex", "ea",
	"commodo", "consequat", "duis", "aute", "irure", "dolor", "in", "reprehenderit",
	"in", "voluptate", "velit", "esse", "cillum", "dolore", "eu", "fugiat", "nulla",
	"pariatur", "excepteur", "sint", "occaecat", "cupidatat", "non", "proident",
	"sunt", "in", "culpa", "qui", "officia", "deserunt", "mollit", "anim", "id", "est", "laborum",
}

func loremIpsum(ctx context.Context, in registry.Input) (registry.Output, error) {
	count := 5
	if v := toolutil.Flag(in, "count", "5"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return registry.Output{}, fmt.Errorf("invalid --count %q", v)
		}
		count = n
	}
	var paras []string
	idx := 0
	for p := 0; p < count; p++ {
		nWords := 40 + (p % 20)
		words := make([]string, nWords)
		for i := 0; i < nWords; i++ {
			words[i] = loremWords[idx%len(loremWords)]
			idx++
		}
		words[0] = strings.ToUpper(words[0][:1]) + words[0][1:]
		paras = append(paras, strings.Join(words, " ")+".")
	}
	out := strings.Join(paras, "\n\n")
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"paragraphs": count}}, nil
}
