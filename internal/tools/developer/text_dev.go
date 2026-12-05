package developer

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
	"gopkg.in/yaml.v3"
)

func regexEscape(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: regexp.QuoteMeta(s), ContentType: "text/plain"}, nil
}

func regexMatchExtractor(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	pat := toolutil.Flag(in, "pattern", "")
	if pat == "" {
		return registry.Output{}, fmt.Errorf("--pattern is required")
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return registry.Output{}, err
	}
	matches := re.FindAllString(s, -1)
	out := strings.Join(matches, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"count": len(matches)}}, nil
}

func regexSplitter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	pat := toolutil.Flag(in, "pattern", `\s+`)
	re, err := regexp.Compile(pat)
	if err != nil {
		return registry.Output{}, err
	}
	parts := re.Split(s, -1)
	out := strings.Join(parts, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"parts": len(parts)}}, nil
}

func regexLibrary(ctx context.Context, in registry.Input) (registry.Output, error) {
	lib := map[string]string{
		"email":   `[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`,
		"url":     `https?://[^\s]+`,
		"ipv4":    `\b(?:\d{1,3}\.){3}\d{1,3}\b`,
		"uuid":    `[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`,
		"hexcolor": `#[0-9a-fA-F]{3,8}`,
		"slug":    `[a-z0-9]+(?:-[a-z0-9]+)*`,
	}
	name := strings.ToLower(toolutil.Flag(in, "name", ""))
	if name != "" {
		pat, ok := lib[name]
		if !ok {
			return registry.Output{}, fmt.Errorf("unknown pattern %q", name)
		}
		return registry.Output{Stdout: pat + "\n", ContentType: "text/plain"}, nil
	}
	var b strings.Builder
	for _, k := range []string{"email", "url", "ipv4", "uuid", "hexcolor", "slug"} {
		fmt.Fprintf(&b, "%s\t%s\n", k, lib[k])
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func htmlDecode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: html.UnescapeString(s), ContentType: "text/plain"}, nil
}

func htmlFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: simpleTagIndent(s), ContentType: "text/html"}, nil
}

func htmlMinifier(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	re := regexp.MustCompile(`>\s+<`)
	out := re.ReplaceAllString(s, "><")
	out = strings.TrimSpace(out)
	return registry.Output{Stdout: out, ContentType: "text/html"}, nil
}

func cssFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.ReplaceAll(s, "{", " {\n  ")
	s = strings.ReplaceAll(s, ";", ";\n  ")
	s = strings.ReplaceAll(s, "}", "\n}\n")
	return registry.Output{Stdout: s, ContentType: "text/css"}, nil
}

func cssMinifier(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = regexp.MustCompile(`/\*.*?\*/`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, " {", "{")
	s = strings.ReplaceAll(s, "{ ", "{")
	s = strings.ReplaceAll(s, "; ", ";")
	s = strings.ReplaceAll(s, " }", "}")
	return registry.Output{Stdout: strings.TrimSpace(s), ContentType: "text/css"}, nil
}

func yamlFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil {
		return registry.Output{}, fmt.Errorf("invalid yaml: %w", err)
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return registry.Output{}, err
	}
	_ = enc.Close()
	return registry.Output{Stdout: out.String(), ContentType: "text/yaml"}, nil
}

func xmlValidator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return registry.Output{}, fmt.Errorf("not valid XML: %w", err)
		}
	}
	return registry.Output{Stdout: "valid\n", ContentType: "text/plain", Meta: map[string]any{"valid": true}}, nil
}

func sqlFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	for _, kw := range []string{"SELECT", "FROM", "WHERE", "JOIN", "LEFT JOIN", "RIGHT JOIN", "INNER JOIN", "GROUP BY", "ORDER BY", "LIMIT", "INSERT INTO", "VALUES", "UPDATE", "DELETE FROM"} {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(kw) + `\b`)
		s = re.ReplaceAllString(s, "\n"+kw)
	}
	return registry.Output{Stdout: strings.TrimSpace(s) + "\n", ContentType: "text/plain"}, nil
}

func sqlMinifier(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return registry.Output{Stdout: strings.TrimSpace(s) + "\n", ContentType: "text/plain"}, nil
}

func sqlInClause(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	quote := toolutil.Flag(in, "quote", "true") != "false"
	var parts []string
	for _, line := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' }) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if quote {
			line = "'" + strings.ReplaceAll(line, "'", "''") + "'"
		}
		parts = append(parts, line)
	}
	return registry.Output{Stdout: "(" + strings.Join(parts, ", ") + ")\n", ContentType: "text/plain"}, nil
}

func sqlInsertGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	table := toolutil.Flag(in, "table", "table")
	cols := toolutil.Flag(in, "columns", "")
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	values := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		for i := range parts {
			parts[i] = "'" + strings.TrimSpace(parts[i]) + "'"
		}
		values = append(values, "("+strings.Join(parts, ", ")+")")
	}
	colPart := ""
	if cols != "" {
		colPart = " (" + cols + ")"
	}
	out := fmt.Sprintf("INSERT INTO %s%s VALUES\n%s;\n", table, colPart, strings.Join(values, ",\n"))
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func queryStringBuilder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	v := url.Values{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, val, ok := strings.Cut(line, "=")
		if !ok {
			k, val, ok = strings.Cut(line, "\t")
		}
		if !ok {
			continue
		}
		v.Add(strings.TrimSpace(k), strings.TrimSpace(val))
	}
	return registry.Output{Stdout: v.Encode() + "\n", ContentType: "text/plain"}, nil
}

func queryStringParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimPrefix(strings.TrimSpace(s), "?")
	v, err := url.ParseQuery(s)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	for k, vals := range v {
		for _, val := range vals {
			fmt.Fprintf(&b, "%s=%s\n", k, val)
		}
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func urlCleaner(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return registry.Output{}, err
	}
	u.Fragment = ""
	q := u.Query()
	for _, drop := range []string{"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content", "fbclid", "gclid"} {
		q.Del(drop)
	}
	u.RawQuery = q.Encode()
	return registry.Output{Stdout: u.String() + "\n", ContentType: "text/plain"}, nil
}

func utmBuilder(ctx context.Context, in registry.Input) (registry.Output, error) {
	base := toolutil.Flag(in, "url", "")
	if base == "" {
		s, err := toolutil.ReadText(in)
		if err != nil {
			return registry.Output{}, fmt.Errorf("--url is required")
		}
		base = strings.TrimSpace(s)
	}
	u, err := url.Parse(base)
	if err != nil {
		return registry.Output{}, err
	}
	q := u.Query()
	for _, k := range []string{"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content"} {
		if v := toolutil.Flag(in, strings.TrimPrefix(k, "utm_"), ""); v != "" {
			q.Set(k, v)
		}
		if v := toolutil.Flag(in, k, ""); v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return registry.Output{Stdout: u.String() + "\n", ContentType: "text/plain"}, nil
}

func utmCleaner(ctx context.Context, in registry.Input) (registry.Output, error) {
	return urlCleaner(ctx, in)
}

func whitespaceVisualizer(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	replacer := strings.NewReplacer(" ", "·", "\t", "→", "\n", "↵\n")
	return registry.Output{Stdout: replacer.Replace(s), ContentType: "text/plain"}, nil
}

func diffChecker(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need two inputs")
	}
	a, b := in.Args[0], in.Args[1]
	if a == b {
		return registry.Output{Stdout: "identical\n", ContentType: "text/plain", Meta: map[string]any{"identical": true}}, nil
	}
	var out strings.Builder
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	max := len(al)
	if len(bl) > max {
		max = len(bl)
	}
	for i := 0; i < max; i++ {
		avar, bvar := "", ""
		if i < len(al) {
			avar = al[i]
		}
		if i < len(bl) {
			bvar = bl[i]
		}
		if avar == bvar {
			fmt.Fprintf(&out, "  %s\n", avar)
			continue
		}
		if avar != "" {
			fmt.Fprintf(&out, "- %s\n", avar)
		}
		if bvar != "" {
			fmt.Fprintf(&out, "+ %s\n", bvar)
		}
	}
	return registry.Output{Stdout: out.String(), ContentType: "text/plain", Meta: map[string]any{"identical": false}}, nil
}

func simpleTagIndent(s string) string {
	s = strings.ReplaceAll(s, "><", ">\n<")
	lines := strings.Split(s, "\n")
	depth := 0
	var b strings.Builder
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "</") {
			depth--
			if depth < 0 {
				depth = 0
			}
		}
		b.WriteString(strings.Repeat("  ", depth))
		b.WriteString(trim)
		b.WriteByte('\n')
		if strings.HasPrefix(trim, "<") && !strings.HasPrefix(trim, "</") && !strings.HasSuffix(trim, "/>") && !strings.HasPrefix(trim, "<?") && !strings.HasPrefix(trim, "<!") {
			name := trim
			if i := strings.IndexAny(name, " >"); i > 1 {
				name = name[1:i]
			}
			if !strings.HasPrefix(trim, "</") {
				depth++
			}
			_ = name
		}
	}
	return b.String()
}

func pxToRem(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	base, _ := strconv.ParseFloat(toolutil.Flag(in, "base", "16"), 64)
	px, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "px")), 64)
	if err != nil {
		return registry.Output{}, err
	}
	rem := px / base
	return registry.Output{Stdout: fmt.Sprintf("%grem\n", rem), ContentType: "text/plain", Meta: map[string]any{"rem": rem, "px": px, "base": base}}, nil
}

func clampGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	min := toolutil.Flag(in, "min", "1rem")
	pref := toolutil.Flag(in, "preferred", "2vw")
	max := toolutil.Flag(in, "max", "2rem")
	return registry.Output{Stdout: fmt.Sprintf("clamp(%s, %s, %s)\n", min, pref, max), ContentType: "text/plain"}, nil
}

func viewportCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	w, _ := strconv.Atoi(toolutil.Flag(in, "width", "1440"))
	px, err := strconv.ParseFloat(strings.TrimSpace(toolutil.Flag(in, "px", "")), 64)
	if err != nil {
		s, err2 := toolutil.ReadText(in)
		if err2 != nil {
			return registry.Output{}, fmt.Errorf("need --px or input")
		}
		px, err = strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	vw := px / float64(w) * 100
	return registry.Output{Stdout: fmt.Sprintf("%gvw\n", vw), ContentType: "text/plain", Meta: map[string]any{"vw": vw, "width": w, "px": px}}, nil
}
