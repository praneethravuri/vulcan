package developer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func regexTester(ctx context.Context, in registry.Input) (registry.Output, error) {
	pattern := toolutil.Flag(in, "pattern", "")
	if pattern == "" {
		return registry.Output{}, fmt.Errorf("--pattern is required")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return registry.Output{}, fmt.Errorf("invalid --pattern: %w", err)
	}
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}

	all := re.FindAllStringSubmatchIndex(s, -1)
	var b strings.Builder
	matchCount := 0
	groupRows := []map[string]any{}
	for _, loc := range all {
		matchCount++
		full := s[loc[0]:loc[1]]
		fmt.Fprintf(&b, "match %d: %q [%d:%d]\n", matchCount, full, loc[0], loc[1])
		groups := map[string]any{"match": full, "start": loc[0], "end": loc[1]}
		subs := []string{}
		for i := 1; i < len(loc)/2; i++ {
			start, end := loc[2*i], loc[2*i+1]
			if start < 0 || end < 0 {
				subs = append(subs, "")
				fmt.Fprintf(&b, "  group %d: <no match>\n", i)
				continue
			}
			g := s[start:end]
			subs = append(subs, g)
			fmt.Fprintf(&b, "  group %d: %q [%d:%d]\n", i, g, start, end)
		}
		groups["groups"] = subs
		groupRows = append(groupRows, groups)
	}
	if matchCount == 0 {
		b.WriteString("no matches\n")
	}
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/plain",
		Meta: map[string]any{
			"matches": matchCount,
			"pattern": pattern,
			"results": groupRows,
		},
	}, nil
}
