package text

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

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
