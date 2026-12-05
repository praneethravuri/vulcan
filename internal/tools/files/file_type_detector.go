package files

import (
	"bytes"
	"context"
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func fileTypeDetector(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	kind, mime := sniffType(raw)
	if kind == "" {
		return registry.Output{}, fmt.Errorf("unrecognized file type")
	}
	return registry.Output{
		Stdout:      fmt.Sprintf("type: %s\nmime: %s\n", kind, mime),
		ContentType: "text/plain",
		Meta: map[string]any{
			"type":  kind,
			"mime":  mime,
			"bytes": len(raw),
		},
	}, nil
}

func sniffType(b []byte) (kind, mime string) {
	switch {
	case bytes.HasPrefix(b, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "png", "image/png"
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return "jpeg", "image/jpeg"
	case bytes.HasPrefix(b, []byte("GIF87a")) || bytes.HasPrefix(b, []byte("GIF89a")):
		return "gif", "image/gif"
	case bytes.HasPrefix(b, []byte("%PDF-")):
		return "pdf", "application/pdf"
	case bytes.HasPrefix(b, []byte("PK\x03\x04")) || bytes.HasPrefix(b, []byte("PK\x05\x06")):
		return "zip", "application/zip"
	case bytes.HasPrefix(b, []byte{0x1f, 0x8b}):
		return "gzip", "application/gzip"
	case len(b) >= 12 && bytes.Equal(b[0:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "webp", "image/webp"
	case looksLikeJSON(b):
		return "json", "application/json"
	default:
		return "", ""
	}
}

func looksLikeJSON(b []byte) bool {
	i := 0
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r') {
		i++
	}
	if i >= len(b) {
		return false
	}
	return b[i] == '{' || b[i] == '['
}
