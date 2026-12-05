package developer

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func base64Decode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		b, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return registry.Output{}, fmt.Errorf("base64 decode: %w", err)
		}
	}
	if !utf8.Valid(b) {
		return registry.Output{
			Stdout:      base64.StdEncoding.EncodeToString(b),
			ContentType: "application/octet-stream",
			Meta:        map[string]any{"encoding": "base64", "bytes": len(b)},
		}, nil
	}
	return registry.Output{Stdout: string(b), ContentType: "text/plain"}, nil
}
