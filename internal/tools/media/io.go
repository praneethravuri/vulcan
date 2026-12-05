package media

import (
	"encoding/base64"
	"fmt"
	"os"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func emitBytes(in registry.Input, data []byte, contentType string, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	if outPath := toolutil.Flag(in, "out", ""); outPath != "" {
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
