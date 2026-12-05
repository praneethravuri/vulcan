package text

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var reHTMLTag = regexp.MustCompile(`(?is)<[^>]+>`)

func stripHTMLTags(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out := reHTMLTag.ReplaceAllString(s, "")
	out = strings.ReplaceAll(out, "&nbsp;", " ")
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func smartQuotes(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	doubleOpen := true
	singleOpen := true
	for _, r := range s {
		switch r {
		case '"':
			if doubleOpen {
				b.WriteRune('“')
			} else {
				b.WriteRune('”')
			}
			doubleOpen = !doubleOpen
		case '\'':
			if singleOpen {
				b.WriteRune('‘')
			} else {
				b.WriteRune('’')
			}
			singleOpen = !singleOpen
		default:
			b.WriteRune(r)
		}
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func textCleaner(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\t') {
			continue
		}
		if unicode.IsSpace(r) && r != '\n' {
			if prevSpace {
				continue
			}
			b.WriteByte(' ')
			prevSpace = true
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return registry.Output{Stdout: strings.TrimSpace(b.String()), ContentType: "text/plain"}, nil
}

func duplicateWordFinder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	counts := map[string]int{}
	order := []string{}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		w = strings.Trim(w, ".,!?;:\"'()[]{}")
		if w == "" {
			continue
		}
		if counts[w] == 0 {
			order = append(order, w)
		}
		counts[w]++
	}
	var dups []string
	for _, w := range order {
		if counts[w] > 1 {
			dups = append(dups, fmt.Sprintf("%s\t%d", w, counts[w]))
		}
	}
	out := strings.Join(dups, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"duplicates": len(dups)}}, nil
}

func repeatedPhraseFinder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	words := strings.Fields(strings.ToLower(s))
	n := 2
	if v := toolutil.Flag(in, "n", "2"); v != "" {
		if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n < 2 {
			return registry.Output{}, fmt.Errorf("invalid --n")
		}
	}
	counts := map[string]int{}
	order := []string{}
	for i := 0; i+n <= len(words); i++ {
		phrase := strings.Join(words[i:i+n], " ")
		if counts[phrase] == 0 {
			order = append(order, phrase)
		}
		counts[phrase]++
	}
	var dups []string
	for _, p := range order {
		if counts[p] > 1 {
			dups = append(dups, fmt.Sprintf("%s\t%d", p, counts[p]))
		}
	}
	out := strings.Join(dups, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"n": n, "duplicates": len(dups)}}, nil
}

func textRedactor(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	pat := toolutil.Flag(in, "pattern", `\d{3}-\d{2}-\d{4}`)
	re, err := regexp.Compile(pat)
	if err != nil {
		return registry.Output{}, fmt.Errorf("invalid --pattern: %w", err)
	}
	replacement := toolutil.Flag(in, "replace", "***")
	out := re.ReplaceAllString(s, replacement)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta:        map[string]any{"replacements": len(re.FindAllStringIndex(s, -1))},
	}, nil
}
