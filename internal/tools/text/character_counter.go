package text

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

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
