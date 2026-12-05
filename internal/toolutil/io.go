package toolutil

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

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

func Flag(in registry.Input, key, def string) string {
	if in.Flags == nil {
		return def
	}
	if v, ok := in.Flags[key]; ok && v != "" {
		return v
	}
	return def
}

func EmitBytes(in registry.Input, data []byte, contentType string, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	if outPath := Flag(in, "out", ""); outPath != "" {
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return registry.Output{}, fmt.Errorf("write --out: %w", err)
		}
		meta["path"] = outPath
		meta["bytes"] = len(data)
		return registry.Output{ContentType: contentType, Meta: meta}, nil
	}
	meta["encoding"] = "base64"
	meta["bytes"] = len(data)
	return registry.Output{
		Stdout:      base64.StdEncoding.EncodeToString(data) + "\n",
		ContentType: contentType,
		Meta:        meta,
	}, nil
}
