package text

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var (
	reHeading = regexp.MustCompile(`(?m)^(#{1,6})\s+(.+)$`)
	reMDLink  = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	reHTMLH   = regexp.MustCompile(`(?is)<h([1-6])[^>]*>(.*?)</h[1-6]>`)
	reHTMLP   = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	reHTMLBR  = regexp.MustCompile(`(?i)<br\s*/?>`)
	reHTMLAny = regexp.MustCompile(`(?is)<[^>]+>`)
)

func htmlToMarkdown(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out := s
	out = reHTMLH.ReplaceAllStringFunc(out, func(m string) string {
		parts := reHTMLH.FindStringSubmatch(m)
		if len(parts) < 3 {
			return m
		}
		level := parts[1]
		text := strings.TrimSpace(reHTMLAny.ReplaceAllString(parts[2], ""))
		n := 1
		fmt.Sscanf(level, "%d", &n)
		return strings.Repeat("#", n) + " " + text + "\n\n"
	})
	out = reHTMLP.ReplaceAllStringFunc(out, func(m string) string {
		parts := reHTMLP.FindStringSubmatch(m)
		if len(parts) < 2 {
			return m
		}
		text := strings.TrimSpace(reHTMLAny.ReplaceAllString(parts[1], ""))
		return text + "\n\n"
	})
	out = reHTMLBR.ReplaceAllString(out, "\n")
	out = reHTMLAny.ReplaceAllString(out, "")
	out = strings.TrimSpace(out) + "\n"
	return registry.Output{Stdout: out, ContentType: "text/markdown"}, nil
}

func markdownTOC(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var lines []string
	for _, m := range reHeading.FindAllStringSubmatch(s, -1) {
		level := len(m[1])
		title := strings.TrimSpace(m[2])
		anchor := slugify(title)
		lines = append(lines, strings.Repeat("  ", level-1)+fmt.Sprintf("- [%s](#%s)", title, anchor))
	}
	out := strings.Join(lines, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/markdown", Meta: map[string]any{"entries": len(lines)}}, nil
}

func markdownLinkExtractor(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var urls []string
	for _, m := range reMDLink.FindAllStringSubmatch(s, -1) {
		urls = append(urls, m[2])
	}
	out := strings.Join(urls, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"count": len(urls)}}, nil
}

func markdownFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := strings.Split(s, "\n")
	var out []string
	blank := false
	for _, line := range lines {
		trim := strings.TrimRight(line, " \t")
		if strings.TrimSpace(trim) == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
				blank = true
			}
			continue
		}
		blank = false
		out = append(out, trim)
	}
	res := strings.Join(out, "\n")
	if res != "" {
		res += "\n"
	}
	return registry.Output{Stdout: res, ContentType: "text/markdown"}, nil
}

func markdownPreview(ctx context.Context, in registry.Input) (registry.Output, error) {
	return markdownToHTML(ctx, in)
}

func markdownEditor(ctx context.Context, in registry.Input) (registry.Output, error) {
	return markdownFormatter(ctx, in)
}

func markdownDiff(ctx context.Context, in registry.Input) (registry.Output, error) {
	return textDiff(ctx, in)
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
