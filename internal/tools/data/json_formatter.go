package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func jsonFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	if toolutil.Flag(in, "minify", "false") == "true" {
		return minifyJSON(s)
	}
	indentN, err := strconv.Atoi(toolutil.Flag(in, "indent", "2"))
	if err != nil || indentN < 0 || indentN > 8 {
		return registry.Output{}, fmt.Errorf("invalid --indent")
	}
	v, err := decodeJSONStrict(s)
	if err != nil {
		return registry.Output{}, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", strings.Repeat(" ", indentN))
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return registry.Output{}, err
	}
	out := strings.TrimSuffix(buf.String(), "\n")
	return registry.Output{Stdout: out + "\n", ContentType: "application/json"}, nil
}
