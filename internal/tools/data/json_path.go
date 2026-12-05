package data

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jsonPath(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	path := toolutil.Flag(in, "path", "")
	if path == "" {
		return registry.Output{}, fmt.Errorf("--path required")
	}
	root, err := decodeJSONStrict(s)
	if err != nil {
		return registry.Output{}, err
	}
	cur, err := lookupJSONPath(root, path)
	if err != nil {
		return registry.Output{}, err
	}
	b, err := marshalJSON(cur)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b), ContentType: "application/json"}, nil
}

func lookupJSONPath(root any, path string) (any, error) {
	segs, err := splitJSONPath(path)
	if err != nil {
		return nil, err
	}
	cur := root
	for _, seg := range segs {
		switch node := cur.(type) {
		case map[string]any:
			next, ok := node[seg]
			if !ok {
				return nil, fmt.Errorf("missing key %s", seg)
			}
			cur = next
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil {
				return nil, fmt.Errorf("array index required at %s", seg)
			}
			if idx < 0 || idx >= len(node) {
				return nil, fmt.Errorf("index out of range %d", idx)
			}
			cur = node[idx]
		default:
			return nil, fmt.Errorf("path miss at %s", seg)
		}
	}
	return cur, nil
}

func splitJSONPath(path string) ([]string, error) {
	p := strings.TrimSpace(path)
	p = strings.TrimPrefix(p, "$")
	if p == "" || p == "." {
		return nil, nil
	}
	var segs []string
	i := 0
	for i < len(p) {
		switch p[i] {
		case '.':
			i++
			if i >= len(p) {
				return nil, fmt.Errorf("trailing dot in path")
			}
			if p[i] == '[' {
				continue
			}
			j := i
			for j < len(p) && p[j] != '.' && p[j] != '[' {
				j++
			}
			key := p[i:j]
			if key == "" {
				return nil, fmt.Errorf("empty path segment")
			}
			segs = append(segs, key)
			i = j
		case '[':
			i++
			if i >= len(p) {
				return nil, fmt.Errorf("unclosed [ in path")
			}
			var inner string
			if p[i] == '"' || p[i] == '\'' {
				quote := p[i]
				i++
				start := i
				for i < len(p) && p[i] != quote {
					if p[i] == '\\' && i+1 < len(p) {
						i += 2
						continue
					}
					i++
				}
				if i >= len(p) {
					return nil, fmt.Errorf("unclosed quote in path")
				}
				inner = unescapeJSONPathKey(p[start:i], quote)
				i++
				for i < len(p) && (p[i] == ' ' || p[i] == '\t') {
					i++
				}
				if i >= len(p) || p[i] != ']' {
					return nil, fmt.Errorf("expected ] after quoted key")
				}
				i++
			} else {
				j := strings.IndexByte(p[i:], ']')
				if j < 0 {
					return nil, fmt.Errorf("unclosed [ in path")
				}
				inner = strings.TrimSpace(p[i : i+j])
				if inner == "" {
					return nil, fmt.Errorf("empty array index")
				}
				i = i + j + 1
			}
			segs = append(segs, inner)
		default:
			return nil, fmt.Errorf("invalid path syntax near %q", p[i:])
		}
	}
	return segs, nil
}

func unescapeJSONPathKey(s string, quote byte) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			next := s[i+1]
			if next == quote || next == '\\' {
				b.WriteByte(next)
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
