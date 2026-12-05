package text

import (
	"context"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func wordCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n := len(strings.Fields(s))
	return registry.Output{
		Stdout:      fmt.Sprintf("words: %d\n", n),
		ContentType: "text/plain",
		Meta:        map[string]any{"words": n},
	}, nil
}

func lineCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n := countLines(s)
	return registry.Output{
		Stdout:      fmt.Sprintf("lines: %d\n", n),
		ContentType: "text/plain",
		Meta:        map[string]any{"lines": n},
	}, nil
}

func sentenceCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n := countSentences(s)
	return registry.Output{
		Stdout:      fmt.Sprintf("sentences: %d\n", n),
		ContentType: "text/plain",
		Meta:        map[string]any{"sentences": n},
	}, nil
}

func paragraphCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n := countParagraphs(s)
	return registry.Output{
		Stdout:      fmt.Sprintf("paragraphs: %d\n", n),
		ContentType: "text/plain",
		Meta:        map[string]any{"paragraphs": n},
	}, nil
}

func readingTime(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	wpm := 200
	if v := toolutil.Flag(in, "wpm", ""); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n < 1 {
			return registry.Output{}, fmt.Errorf("invalid --wpm")
		}
		wpm = n
	}
	words := len(strings.Fields(s))
	minutes := int(math.Ceil(float64(words) / float64(wpm)))
	if words == 0 {
		minutes = 0
	}
	return registry.Output{
		Stdout:      fmt.Sprintf("minutes: %d\nwords: %d\nwpm: %d\n", minutes, words, wpm),
		ContentType: "text/plain",
		Meta:        map[string]any{"minutes": minutes, "words": words, "wpm": wpm},
	}, nil
}

func textAnalyzer(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	chars := utf8.RuneCountInString(s)
	bytes := len(s)
	words := len(strings.Fields(s))
	lines := countLines(s)
	sentences := countSentences(s)
	paragraphs := countParagraphs(s)
	out := fmt.Sprintf("characters: %d\nbytes: %d\nwords: %d\nlines: %d\nsentences: %d\nparagraphs: %d\n", chars, bytes, words, lines, sentences, paragraphs)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"characters": chars,
			"bytes":      bytes,
			"words":      words,
			"lines":      lines,
			"sentences":  sentences,
			"paragraphs": paragraphs,
		},
	}, nil
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n") + 1
	if strings.HasSuffix(s, "\n") {
		n--
	}
	return n
}

func countSentences(s string) int {
	n := 0
	in := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			in = true
			continue
		}
		if in && (r == '.' || r == '!' || r == '?') {
			n++
			in = false
		}
	}
	if in {
		n++
	}
	return n
}

func countParagraphs(s string) int {
	parts := strings.Split(s, "\n\n")
	n := 0
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
}
