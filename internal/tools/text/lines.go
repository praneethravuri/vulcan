package text

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func trimWhitespace(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: strings.TrimSpace(s), ContentType: "text/plain"}, nil
}

func removeEmptyLines(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var out []string
	for _, line := range splitKeep(s) {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return registry.Output{Stdout: joinLines(out, s), ContentType: "text/plain"}, nil
}

func removeExtraSpaces(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return registry.Output{Stdout: strings.TrimSpace(b.String()), ContentType: "text/plain"}, nil
}

func removeDuplicateLines(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	seen := map[string]struct{}{}
	var out []string
	for _, line := range splitKeep(s) {
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}
	return registry.Output{Stdout: joinLines(out, s), ContentType: "text/plain"}, nil
}

func sortLines(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := splitKeep(s)
	sort.Strings(lines)
	return registry.Output{Stdout: joinLines(lines, s), ContentType: "text/plain"}, nil
}

func reverseLines(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := splitKeep(s)
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	return registry.Output{Stdout: joinLines(lines, s), ContentType: "text/plain"}, nil
}

func shuffleLines(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := splitKeep(s)
	seed := int64(1)
	if v := toolutil.Flag(in, "seed", "1"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid --seed")
		}
		seed = n
	}
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
	return registry.Output{Stdout: joinLines(lines, s), ContentType: "text/plain", Meta: map[string]any{"seed": seed}}, nil
}

func lineNumbers(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var b strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&b, "%d\t%s\n", i+1, line)
	}
	return registry.Output{Stdout: strings.TrimSuffix(b.String(), "\n"), ContentType: "text/plain"}, nil
}

func splitKeep(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") && len(lines) > 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func joinLines(lines []string, original string) string {
	if len(lines) == 0 {
		return ""
	}
	out := strings.Join(lines, "\n")
	if strings.HasSuffix(original, "\n") {
		return out + "\n"
	}
	return out
}
