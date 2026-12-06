package developer

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func secretGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "length", "32"))
	if n < 1 {
		n = 32
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	format := strings.ToLower(toolutil.Flag(in, "format", "hex"))
	var out string
	switch format {
	case "base64":
		out = base64.StdEncoding.EncodeToString(b)
	case "base64url":
		out = base64.RawURLEncoding.EncodeToString(b)
	case "hex", "":
		out = hex.EncodeToString(b)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --format %q (hex|base64|base64url)", format)
	}
	return registry.Output{
		Stdout:      out + "\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"bytes": n, "format": format},
	}, nil
}
