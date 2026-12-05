package text

import (
	"context"
	"html"
	"regexp"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var (
	mdHeading = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	mdBold    = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	mdItalic  = regexp.MustCompile(`\*([^*]+)\*|_([^_]+)_`)
	mdCode    = regexp.MustCompile("`([^`]+)`")
	mdLink    = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
)

func markdownToHTML(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var b strings.Builder
	var para []string
	flush := func() {
		if len(para) == 0 {
			return
		}
		b.WriteString("<p>")
		b.WriteString(inlineMD(strings.Join(para, " ")))
		b.WriteString("</p>\n")
		para = nil
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if m := mdHeading.FindStringSubmatch(line); m != nil {
			flush()
			level := len(m[1])
			b.WriteString("<h")
			b.WriteByte(byte('0' + level))
			b.WriteString(">")
			b.WriteString(inlineMD(m[2]))
			b.WriteString("</h")
			b.WriteByte(byte('0' + level))
			b.WriteString(">\n")
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			flush()
			item := strings.TrimSpace(line)[2:]
			b.WriteString("<ul>\n<li>")
			b.WriteString(inlineMD(item))
			b.WriteString("</li>\n</ul>\n")
			continue
		}
		para = append(para, line)
	}
	flush()
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/html",
	}, nil
}

func inlineMD(s string) string {
	s = html.EscapeString(s)
	s = mdLink.ReplaceAllString(s, `<a href="$2">$1</a>`)
	s = mdBold.ReplaceAllStringFunc(s, func(m string) string {
		parts := mdBold.FindStringSubmatch(m)
		inner := parts[1]
		if inner == "" {
			inner = parts[2]
		}
		return "<strong>" + inner + "</strong>"
	})
	s = mdItalic.ReplaceAllStringFunc(s, func(m string) string {
		parts := mdItalic.FindStringSubmatch(m)
		inner := parts[1]
		if inner == "" {
			inner = parts[2]
		}
		return "<em>" + inner + "</em>"
	})
	s = mdCode.ReplaceAllString(s, `<code>$1</code>`)
	return s
}
