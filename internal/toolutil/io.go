package toolutil

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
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

func ReadBytes(in registry.Input) ([]byte, error) {
	if path := Flag(in, "in", ""); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read --in: %w", err)
		}
		if len(b) == 0 {
			return nil, fmt.Errorf("no input: --in file is empty")
		}
		return b, nil
	}
	var buf bytes.Buffer
	if in.Stdin != nil {
		if _, err := io.Copy(&buf, in.Stdin); err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
	}
	if buf.Len() == 0 {
		return nil, fmt.Errorf("no input: provide --in or stdin")
	}
	return buf.Bytes(), nil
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
