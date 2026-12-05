package toolutil

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/praneethravuri/agent-tools/internal/registry"
)

// ReadText returns stdin if present and non-empty, else joined args.
func ReadText(in registry.Input) (string, error) {
	var buf bytes.Buffer
	if in.Stdin != nil {
		if _, err := io.Copy(&buf, in.Stdin); err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
	}
	if buf.Len() > 0 {
		return buf.String(), nil
	}
	if len(in.Args) > 0 {
		return strings.Join(in.Args, " "), nil
	}
	return "", fmt.Errorf("no input: provide args or stdin")
}

// Flag returns a flag value or default.
func Flag(in registry.Input, key, def string) string {
	if in.Flags == nil {
		return def
	}
	if v, ok := in.Flags[key]; ok && v != "" {
		return v
	}
	return def
}
