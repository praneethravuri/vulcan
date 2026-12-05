package data

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func jsonDiff(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) != 2 {
		return registry.Output{}, fmt.Errorf("json-diff requires exactly two JSON arguments")
	}
	left, err := decodeJSONStrict(in.Args[0])
	if err != nil {
		return registry.Output{}, fmt.Errorf("left json: %w", err)
	}
	right, err := decodeJSONStrict(in.Args[1])
	if err != nil {
		return registry.Output{}, fmt.Errorf("right json: %w", err)
	}
	var diffs []string
	diffJSON("", left, right, &diffs)
	sort.Strings(diffs)
	var b strings.Builder
	if len(diffs) == 0 {
		b.WriteString("no differences\n")
	} else {
		for _, d := range diffs {
			b.WriteString(d)
			b.WriteByte('\n')
		}
	}
	return registry.Output{
		Stdout:      b.String(),
		ContentType: "text/plain",
		Meta:        map[string]any{"changes": len(diffs)},
	}, nil
}

func diffJSON(path string, left, right any, out *[]string) {
	if reflect.DeepEqual(left, right) {
		return
	}
	lm, lok := left.(map[string]any)
	rm, rok := right.(map[string]any)
	if lok && rok {
		keys := map[string]struct{}{}
		for k := range lm {
			keys[k] = struct{}{}
		}
		for k := range rm {
			keys[k] = struct{}{}
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			p := path + "." + k
			lv, lOK := lm[k]
			rv, rOK := rm[k]
			switch {
			case !lOK:
				*out = append(*out, fmt.Sprintf("+ %s = %v", p, rv))
			case !rOK:
				*out = append(*out, fmt.Sprintf("- %s = %v", p, lv))
			default:
				diffJSON(p, lv, rv, out)
			}
		}
		return
	}
	ls, lok := left.([]any)
	rs, rok := right.([]any)
	if lok && rok {
		n := len(ls)
		if len(rs) > n {
			n = len(rs)
		}
		for i := 0; i < n; i++ {
			p := fmt.Sprintf("%s[%d]", path, i)
			switch {
			case i >= len(ls):
				*out = append(*out, fmt.Sprintf("+ %s = %v", p, rs[i]))
			case i >= len(rs):
				*out = append(*out, fmt.Sprintf("- %s = %v", p, ls[i]))
			default:
				diffJSON(p, ls[i], rs[i], out)
			}
		}
		return
	}
	if path == "" {
		path = "$"
	}
	*out = append(*out, fmt.Sprintf("~ %s: %v -> %v", path, left, right))
}
