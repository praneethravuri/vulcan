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
			j := strings.IndexByte(p[i:], ']')
			if j < 0 {
				return nil, fmt.Errorf("unclosed [ in path")
			}
			inner := strings.TrimSpace(p[i : i+j])
			if inner == "" {
				return nil, fmt.Errorf("empty array index")
			}
			if len(inner) >= 2 && ((inner[0] == '"' && inner[len(inner)-1] == '"') || (inner[0] == '\'' && inner[len(inner)-1] == '\'')) {
				inner = inner[1 : len(inner)-1]
			}
			segs = append(segs, inner)
			i = i + j + 1
		default:
			return nil, fmt.Errorf("invalid path syntax near %q", p[i:])
		}
	}
	return segs, nil
}
