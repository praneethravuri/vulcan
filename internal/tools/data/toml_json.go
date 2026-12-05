package data

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func tomlJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	switch strings.ToLower(toolutil.Flag(in, "to", "json")) {
	case "json":
		out, err := tomlToJSON(s)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: out, ContentType: "application/json"}, nil
	case "toml":
		out, err := jsonToTOML(s)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: out, ContentType: "application/toml"}, nil
	default:
		return registry.Output{}, fmt.Errorf("--to must be json or toml")
	}
}

func tomlToJSON(s string) (string, error) {
	var v any
	if err := toml.Unmarshal([]byte(s), &v); err != nil {
		return "", fmt.Errorf("invalid toml: %w", err)
	}
	b, err := marshalJSON(tomlValueToJSON(v))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func jsonToTOML(s string) (string, error) {
	v, err := decodeJSONStrict(s)
	if err != nil {
		return "", err
	}
	converted, err := jsonValueToTOML(v, "")
	if err != nil {
		return "", err
	}
	table, ok := converted.(map[string]any)
	if !ok {
		return "", fmt.Errorf("toml document must be a table")
	}
	b, err := toml.Marshal(table)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func tomlValueToJSON(v any) any {
	if t, ok := v.(time.Time); ok {
		return formatTOMLTime(t)
	}
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return nil
	}
	switch rv.Kind() {
	case reflect.Map:
		out := make(map[string]any, rv.Len())
		for _, key := range rv.MapKeys() {
			out[fmt.Sprint(key.Interface())] = tomlValueToJSON(rv.MapIndex(key).Interface())
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = tomlValueToJSON(rv.Index(i).Interface())
		}
		return out
	default:
		return v
	}
}

func formatTOMLTime(t time.Time) string {
	switch t.Location().String() {
	case "date-local":
		return t.Format("2006-01-02")
	case "time-local":
		return t.Format("15:04:05.999999999")
	case "datetime-local":
		return t.Format("2006-01-02T15:04:05.999999999")
	default:
		return t.Format(time.RFC3339Nano)
	}
}

func jsonValueToTOML(v any, path string) (any, error) {
	switch x := v.(type) {
	case nil:
		return nil, fmt.Errorf("json null has no toml value at %s", jsonPointer(path))
	case json.Number:
		return jsonNumberToTOML(x, jsonPointer(path))
	case string, bool:
		return x, nil
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(keys))
		for _, k := range keys {
			val, err := jsonValueToTOML(x[k], path+"/"+escapeJSONPointer(k))
			if err != nil {
				return nil, err
			}
			out[k] = val
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i := range x {
			val, err := jsonValueToTOML(x[i], fmt.Sprintf("%s/%d", path, i))
			if err != nil {
				return nil, err
			}
			out[i] = val
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported json value at %s", jsonPointer(path))
	}
}

func jsonNumberToTOML(n json.Number, path string) (any, error) {
	s := string(n)
	if !strings.ContainsAny(s, ".eE") {
		i, err := n.Int64()
		if err != nil {
			return nil, fmt.Errorf("json integer exceeds int64 at %s", path)
		}
		return i, nil
	}
	f, ok := exactFloat64(s)
	if !ok {
		return nil, fmt.Errorf("json number exceeds float64 at %s", path)
	}
	return f, nil
}

func exactFloat64(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, false
	}
	want, ok := new(big.Float).SetPrec(512).SetString(s)
	if !ok {
		return 0, false
	}
	got := new(big.Float).SetPrec(512).SetFloat64(f)
	return f, got.Cmp(want) == 0
}

func jsonPointer(path string) string {
	if path == "" {
		return "/"
	}
	return path
}

func escapeJSONPointer(token string) string {
	token = strings.ReplaceAll(token, "~", "~0")
	return strings.ReplaceAll(token, "/", "~1")
}
