package text

import (
	"context"
	"regexp"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var (
	reEmail   = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reURL     = regexp.MustCompile(`https?://[^\s<>"']+`)
	reHash    = regexp.MustCompile(`#[\p{L}\p{N}_]+`)
	reMention = regexp.MustCompile(`@[\p{L}\p{N}_]+`)
	reNumber  = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
	rePhone   = regexp.MustCompile(`(?:\+?\d{1,3}[\s\-.]?)?(?:\(?\d{3}\)?[\s\-.]?)?\d{3}[\s\-.]\d{4}`)
)

func extractEmails(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, reEmail)
}

func extractURLs(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, reURL)
}

func extractHashtags(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, reHash)
}

func extractMentions(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, reMention)
}

func extractNumbers(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, reNumber)
}

func extractPhoneNumbers(ctx context.Context, in registry.Input) (registry.Output, error) {
	return extractMatches(in, rePhone)
}

func extractMatches(in registry.Input, re *regexp.Regexp) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	matches := re.FindAllString(s, -1)
	out := strings.Join(matches, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta:        map[string]any{"count": len(matches)},
	}, nil
}
